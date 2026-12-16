package report

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"html/template"
	"strings"

	"github.com/ochamu/ponchimap/internal/assets"
	"github.com/ochamu/ponchimap/internal/render"
	"github.com/ochamu/ponchimap/internal/view"
)

// HTMLHeader distinguishes a saved report from an unrelated HTML file.
const HTMLHeader = "<!doctype html>\n<!-- ponchimap render wrote this HTML report -->\n"

//go:embed viewer.html
var viewer string

//go:embed viewer.css
var stylesheet string

//go:embed viewer.js
var script string

// Only the renderer and the bundled icons supply image bytes. Keeping SVG
// out of the page's markup isolates its styles, IDs and user-provided text.
func imageURL(svg []byte) template.URL {
	return template.URL("data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(svg))
}

type entry struct {
	Anchor                 string
	ID, Kind, Name, Detail string
	At, Label, Icon        string
	Marks                  []view.MarkKind
}

type panel struct {
	ID, Title, Lead, At             string
	Item                            *entry
	State, Evidence, Lines, Display []line
	Entries                         []entry
}

type hotspot struct {
	render.Area
	Title, Target string
}

type page struct {
	Title, Environment, Preamble string
	SVG                          template.URL
	ViewBox                      string
	Areas                        []hotspot
	Nodes, Edges, Groups         []entry
	Panels                       []panel
	Mismatches, Unconfirmed      int
}

// HTML uses the same lines and internal references as Markdown. In particular,
// there is no second copy of the model in the HTML or its search index.
func (r *Report) HTML(result *render.Result) ([]byte, error) {
	p := page{
		Title: cmp.Or(r.title, reportTitle), Environment: r.environment, Preamble: r.doc.preamble,
		SVG: imageURL(result.SVG), ViewBox: result.Map.ViewBox,
	}
	at := map[string][]entry{}
	for _, sec := range r.doc.sections {
		switch sec.key {
		case "mismatches":
			p.Mismatches = len(sec.lines)
		case "unconfirmed":
			p.Unconfirmed = len(sec.lines)
		}
		if sec.key != "nodes" && sec.key != "edges" {
			p.Panels = append(p.Panels, panel{ID: "s_" + sec.key, Title: sec.heading, Lead: sec.lead, Lines: sec.lines})
		}
		for _, it := range sec.items {
			e := it.entry
			e.Anchor = it.anchor
			e.ID = cmp.Or(e.ID, it.anchor)
			switch e.Kind {
			case "node":
				p.Nodes = append(p.Nodes, e)
			case "edge":
				p.Edges = append(p.Edges, e)
			case "group":
				p.Groups = append(p.Groups, e)
			}
			if e.At != "" {
				at[e.At] = append(at[e.At], e)
			}
			p.Panels = append(p.Panels, panel{
				ID: "r_" + it.anchor, Title: e.Name, At: e.At, Item: &e,
				State: it.state, Evidence: it.evidence, Lines: it.lines, Display: it.display,
			})
		}
	}
	for _, area := range result.Map.Areas {
		entries := at[area.ID]
		if len(entries) == 0 {
			continue
		}
		first := entries[0]
		h := hotspot{Area: area, Title: first.Label, Target: "r_" + first.Anchor}
		// An aggregate, a shared line and a card with a self-relation all
		// have more than one source. No one source represents the others.
		if len(entries) > 1 {
			h.Target = "map_" + area.ID
			p.Panels = append(p.Panels, panel{ID: h.Target, Title: h.Title, Lead: "図のこの位置にまとめた構成要素と関係", At: area.ID, Entries: entries})
		}
		p.Areas = append(p.Areas, h)
	}

	set := assets.Bundled()
	// The browser normalizes CRLF before verifying a script hash.
	js := strings.ReplaceAll(script, "\r\n", "\n")
	hash := sha256.Sum256([]byte(js))
	t, err := template.New("report").Funcs(template.FuncMap{
		"css":      func() template.CSS { return template.CSS(stylesheet) },
		"js":       func() template.JS { return template.JS(js) },
		"digest":   func() string { return base64.StdEncoding.EncodeToString(hash[:]) },
		"icon":     func(name string) template.URL { return imageURL(set.Icon(name)) },
		"anchor":   func(l line) string { return l.anchor },
		"body":     func(l line) inline { return l.body },
		"children": func(l line) []line { return l.sub },
		"ref":      func(s span) string { return s.ref },
		"isCode":   func(s span) bool { return s.code },
		"label":    func(s span) string { return cmp.Or(s.text, s.ref) },
	}).Parse(viewer)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	out.WriteString(HTMLHeader)
	if err := t.Execute(&out, p); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
