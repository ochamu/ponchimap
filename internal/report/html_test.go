package report_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/ochamu/ponchimap/internal/model"
	"github.com/ochamu/ponchimap/internal/render"
	"github.com/ochamu/ponchimap/internal/report"
	"github.com/ochamu/ponchimap/internal/view"
)

func attr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}

func targets(n *html.Node) []string {
	var ids []string
	for el := range n.Descendants() {
		if el.Type == html.ElementNode && el.Data == "a" {
			ids = append(ids, attr(el, "href"))
		}
	}
	return ids
}

func readPage(t *testing.T, f fixture) (map[string]*html.Node, string) {
	t.Helper()
	r := report.Build(f.model, f.scene, report.Drawing{})
	figure := &render.Result{SVG: []byte("<svg/>"), Map: render.ImageMap{ViewBox: "0 0 10 20"}}
	add := func(id string) {
		figure.Map.Areas = append(figure.Map.Areas, render.Area{ID: id, Rect: &render.Rectangle{Width: 5, Height: 5}})
	}
	for _, g := range f.scene.Groups {
		add(g.ID)
	}
	for _, n := range f.scene.Nodes {
		add(n.ID)
	}
	for _, e := range f.scene.Edges {
		add(e.ID)
	}
	page, err := r.HTML(figure)
	if err != nil {
		t.Fatal(err)
	}
	root, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]*html.Node{}
	var hash, policy string
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if id := attr(n, "id"); id != "" {
			if ids[id] != nil {
				t.Errorf("ambiguous target %q", id)
			}
			ids[id] = n
		}
		switch n.Data {
		case "img":
			if !strings.HasPrefix(attr(n, "src"), "data:image/svg+xml;base64,") {
				t.Error("an image needs an external file")
			}
		case "script":
			if hash != "" || attr(n, "src") != "" {
				t.Fatal("expected a single bundled script")
			}
			sum := sha256.Sum256([]byte(n.FirstChild.Data))
			hash = base64.StdEncoding.EncodeToString(sum[:])
		case "meta":
			if attr(n, "http-equiv") == "Content-Security-Policy" {
				policy = attr(n, "content")
			}
		}
	}
	if hash == "" || !strings.Contains(policy, "default-src 'none'") || !strings.Contains(policy, "script-src 'sha256-"+hash+"'") {
		t.Error("the page does not restrict scripts to its own bundled code")
	}
	for _, href := range targets(root) {
		if !strings.HasPrefix(href, "#") || ids[href[1:]] == nil {
			t.Errorf("link %q does not lead to a local target", href)
		}
	}
	for _, a := range figure.Map.Areas {
		if ids["area_"+a.ID] == nil {
			t.Errorf("figure has no link for %s", a.ID)
		}
	}
	return ids, string(page)
}

func TestHTMLLinksToAllSourcesOfEachShape(t *testing.T) {
	ids, _ := readPage(t, mixed(t))
	for _, tc := range []struct {
		shape, target string
		sources       []string
	}{
		{"agg-store", "map_agg-store", []string{"#r_na", "#r_nb", "#r_e1"}},
		{"e2", "map_e2", []string{"#r_e2", "#r_e3"}},
		{"nc", "r_nc", nil},
	} {
		if got := attr(ids["area_"+tc.shape], "href"); got != "#"+tc.target {
			t.Errorf("clicking %s leads to %s", tc.shape, got)
		}
		if tc.sources != nil {
			if got := targets(ids[tc.target]); !slices.Equal(got, append([]string{"#home"}, tc.sources...)) {
				t.Errorf("the choices for %s are %v, want %v", tc.shape, got, tc.sources)
			}
		}
	}
	for _, id := range []string{"nd", "e4", "e5"} {
		if ids["area_"+id] != nil || ids["r_"+id] == nil || attr(ids["r_"+id], "data-at") != "" {
			t.Errorf("hidden element %s must be readable without a shape", id)
		}
	}
	m := loadModel(t, "../../testdata/marks/relation-to-itself.json")
	ids, _ = readPage(t, fixture{model: m, scene: buildScene(t, m, &view.Config{})})
	if got := targets(ids["map_w"]); !slices.Equal(got, []string{"#home", "#r_w", "#r_self"}) {
		t.Errorf("card should link to the node and its self-relation, got %v", got)
	}
}

func TestHTMLPreservesEvidenceAndKeepsModelTextOutOfMarkup(t *testing.T) {
	m, diags := model.Parse("model.json", []byte(openModel(t)))
	if diags.HasErrors() {
		t.Fatal(diags)
	}
	const text = `</title><script>oops()</script><a href="https://example.invalid/">link</a>&`
	m.Target.Environment = text
	m.Nodes[0].Attributes["service_name"] = text
	m.Nodes[0].Evidence[0].Ref.Path = text
	_, page := readPage(t, fixture{model: m, scene: buildScene(t, m, &view.Config{Title: text})})
	for _, excluded := range []string{"<script>oops()", "raw-extension-333", "raw-nested-888", "raw-seed-4f9a2c71", "raw-attr-222", "raw-edge-attr-444", "raw-zone-123", "raw-filter-666", "#ZgotmplZ"} {
		if strings.Contains(page, excluded) {
			t.Errorf("HTML contains %q", excluded)
		}
	}
	for _, included := range []string{"&lt;script&gt;oops()", "raw-account-777", "識別子", "共有", "wrangler.toml", "x.vendor.tag"} {
		if !strings.Contains(page, included) {
			t.Errorf("HTML lacks %q", included)
		}
	}
}

func TestGroupsNeverShadowEvidenceCoverageOrFindings(t *testing.T) {
	f := loadSample(t, "long-labels-and-mismatches")
	cfg := &view.Config{Groups: []view.GroupConfig{
		{ID: "ev315", Label: "グループA", Members: []string{"n302"}},
		{ID: "cv303", Label: "グループB", Members: []string{"n303"}},
		{ID: "finding", Label: "グループC", Members: []string{"n301", "n305"}},
	}}
	f.scene = buildScene(t, f.model, cfg)
	ids, _ := readPage(t, f)
	md := f.markdown()
	for _, id := range []string{"ev315", "cv303", "finding_2"} {
		if strings.Count(md, anchorTag(id)) != 1 || ids["r_"+id] == nil || ids["r_"+id].Data != "li" {
			t.Errorf("%s should still link to the record", id)
		}
		if !strings.Contains(md, "](#group__"+id+")") || attr(ids["area_"+id], "href") != "#r_group__"+id {
			t.Errorf("group %s lacks a distinct link target", id)
		}
	}
}

func TestHiddenHintIsStillIdentifiedAsAWeakSource(t *testing.T) {
	f := loadSample(t, "long-labels-and-mismatches")
	f.scene = buildScene(t, f.model, &view.Config{Hidden: []string{"n307", "n301"}})
	if !strings.Contains(sectionText(t, f.markdown(), "図に載せなかったもの"), "手がかりや説明だけ") {
		t.Error("hiding a hint should retain its qualification in the omitted section")
	}
	ids, _ := readPage(t, f)
	if !slices.Contains(targets(ids["s_mismatches"]), "#r_n301") || !slices.Contains(targets(ids["s_unconfirmed"]), "#r_n307") {
		t.Error("hiding nodes removed their mismatch or weak evidence from the report")
	}
}
