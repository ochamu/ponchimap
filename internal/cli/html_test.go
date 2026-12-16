package cli

import (
	"context"
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ochamu/ponchimap/internal/render"
	"github.com/ochamu/ponchimap/internal/report"
)

func TestHTMLIsOptInAndOnlyReplacesAPonchimapReport(t *testing.T) {
	model, config := sample("small-order-app")
	g := newTarget(t)
	path := filepath.Join(g.dir, "private", "report.html")
	if a := g.render(model, config); a.code != 0 {
		t.Fatal(a.stderr)
	}
	defaults := snapshot(t, g.dir)
	for range 2 {
		a := g.render(model, config, "--html", path, "--json")
		out := machine(t, a.stdout)
		if a.code != 0 || out.Status != "ok" || len(out.Artifacts) != 4 || out.Artifacts[3].Kind != "html" || out.Artifacts[3].Path != path {
			t.Fatalf("expected the HTML as a fourth artifact: %s%s", a.stderr, a.stdout)
		}
		page := readFile(t, path)
		if !strings.HasPrefix(page, report.HTMLHeader) || !strings.Contains(page, "小規模な注文アプリ") {
			t.Fatal("report lacks its ownership marker or title")
		}
		if first, ok := defaults["private/report.html"]; ok && first != page {
			t.Error("the same render changed the HTML")
		}
		defaults["private/report.html"] = page
		if !maps.Equal(defaults, snapshot(t, g.dir)) {
			t.Fatal("--html changed the other files")
		}
	}
	for _, content := range []string{"<!doctype html><title>Our own notes</title>", "<pre>" + report.HTMLHeader + "</pre>"} {
		writeFile(t, path, content)
		before := snapshot(t, g.dir)
		a := g.render(model, config, "--html", path, "--seed", "3", "--json")
		out := machine(t, a.stdout)
		if d := only(t, out.Diagnostics, "output.not_ours"); d.Location.Path != path || a.code != 2 || len(out.Artifacts) != 0 || !maps.Equal(before, snapshot(t, g.dir)) {
			t.Fatalf("expected to keep all existing files: %s", a.stderr)
		}
	}
}

func TestHTMLCannotOverwriteAnInputOrAnotherOutput(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFile(t, "model.json", generatedModel(1))
	writeFile(t, "view.yaml", "schema_version: \"0.1\"\n")
	before := snapshot(t, ".")
	for _, path := range []string{"model.json", "view.yaml", "out/overview.png", "out/.overview.svg.tmp", "notes.md", ".notes.md.tmp", "--json"} {
		a := run("render", "--model", "model.json", "--view", "view.yaml", "--output", "out", "--report", "notes.md", "--html", path, "--json")
		checkPathRefusal(t, a, before)
	}
}

func TestHTMLCannotShareANormalizedFilenameWithMarkdown(t *testing.T) {
	t.Chdir(t.TempDir())
	drawWith(t, quickFigure)
	writeFile(t, defaultModel, generatedModel(1))
	before := snapshot(t, ".")
	a := run("render", "--report", "が.md", "--html", "か\u3099.md", "--json")
	checkPathRefusal(t, a, before)
}

func TestHTMLIsStillAvailableWithoutAPNG(t *testing.T) {
	drawWith(t, func(ctx context.Context, opts render.Options) (*render.Result, error) {
		res, err := quickFigure(ctx, opts)
		res.PNG, res.PNGScale = nil, 0
		return res, err
	})
	g := newTarget(t)
	path := filepath.Join(g.dir, "report.html")
	model, _ := lintCase("no-view")
	a := g.render(model, "", "--html", path, "--json")
	out := machine(t, a.stdout)
	if a.code != 0 || out.Status != "partial" || exists(g.png()) || !strings.Contains(readFile(t, path), "data:image/svg") {
		t.Fatalf("expected a usable SVG report without PNG: %s%s", a.stderr, a.stdout)
	}
}

func TestRenderRejectsOptionsAsOutputPaths(t *testing.T) {
	for _, args := range [][]string{
		{"--html", "--report=.ponchimap/evidence.md"},
		{"--report", "--html=.ponchimap/private.html"},
		{"--output", "--html=.ponchimap/private.html"},
	} {
		t.Run(args[0], func(t *testing.T) {
			t.Chdir(t.TempDir())
			writeFile(t, defaultModel, generatedModel(1))
			before := snapshot(t, ".")
			checkPathRefusal(t, run("render", args[0], args[1], "--json"), before)
		})
	}
}
