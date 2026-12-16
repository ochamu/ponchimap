package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRenderRejectsOutputFilesThatWouldAlsoBeDirectories(t *testing.T) {
	for _, tc := range []struct{ name, report, html string }{
		{"HTML is the figure directory", "report.md", "out"},
		{"HTML is a parent of the report", "docs/sub/report.md", "docs"},
		{"report is a parent of the HTML", "docs", "docs/sub/report.html"},
		{"temporary file is a parent of the HTML", "report.md", ".report.md.tmp/page.html"},
		{"HTML has a trailing separator", "report.md", "page" + string(filepath.Separator)},
		{"HTML ends in a dot component", "report.md", "page/."},
		{"HTML crosses a missing directory", "report.md", "page/../report.html"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			drawWith(t, quickFigure)
			writeFile(t, "model.json", generatedModel(1))
			writeFile(t, "report.md", "previous report")
			before := snapshot(t, ".")
			a := run("render", "--model", "model.json", "--output", "out", "--report", tc.report, "--html", tc.html, "--json")
			checkPathRefusal(t, a, before)
			for _, dir := range []string{"out", "docs", "page", ".report.md.tmp"} {
				if exists(dir) {
					t.Errorf("render created %q before rejecting the paths", dir)
				}
			}
		})
	}
}

func TestRenderDoesNotReplaceATemporaryLinkUsedAsAnOutputDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	drawWith(t, quickFigure)
	writeFile(t, "model.json", generatedModel(1))
	dir := t.TempDir()
	link := filepath.Join(t.TempDir(), ".report.html.tmp")
	symlink(t, dir, link)
	before := snapshot(t, ".")
	a := run("render", "--model", "model.json", "--report", filepath.Join(link, "report.md"), "--html", filepath.Join(filepath.Dir(link), "report.html"), "--json")
	checkPathRefusal(t, a, before)
	if to, err := os.Readlink(link); err != nil || to != dir || len(snapshot(t, dir)) > 0 {
		t.Error("render changed the link or wrote to its destination")
	}
}

func TestRenderRejectsAParentConflictThroughADirectoryLink(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	drawWith(t, quickFigure)
	writeFile(t, "model.json", generatedModel(1))
	if err := os.Mkdir("docs", 0o755); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(t.TempDir(), "alias")
	symlink(t, filepath.Join(dir, "docs"), alias)
	before := snapshot(t, ".")
	a := run("render", "--model", "model.json", "--output", "docs/out", "--html", filepath.Join(alias, "out"), "--json")
	checkPathRefusal(t, a, before)
}

func TestRenderRejectsAnOutputParentThatChangesWhenCleaned(t *testing.T) {
	t.Chdir(t.TempDir())
	drawWith(t, quickFigure)
	writeFile(t, "model.json", generatedModel(1))
	child := filepath.Join(t.TempDir(), "child")
	if err := os.Mkdir(child, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	symlink(t, child, link)
	parent := link + "/.."
	got, err := os.Stat(parent)
	if err != nil {
		t.Fatal(err)
	}
	clean, err := os.Stat(filepath.Clean(parent))
	if err != nil {
		t.Fatal(err)
	}
	if os.SameFile(got, clean) {
		t.Skip("this system resolves .. before the link")
	}
	before := snapshot(t, ".")
	for _, tc := range []struct{ flag, suffix string }{
		{"--output", "/new"},
		{"--html", "/new/report.html"},
		{"--report", "/new/report.md"},
	} {
		t.Run(tc.flag, func(t *testing.T) {
			a := run("render", "--model", "model.json", tc.flag, parent+tc.suffix, "--json")
			checkPathRefusal(t, a, before)
			if exists(filepath.Join(parent, "new")) || exists(parent+"/new") {
				t.Error("render created a directory despite the ambiguous output path")
			}
		})
	}
}

func TestRenderPreservesATemporaryLinkUsedAsAnInputDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	drawWith(t, quickFigure)
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "model.json"), generatedModel(1))
	link := filepath.Join(t.TempDir(), ".page.html.tmp")
	symlink(t, dir, link)
	before := snapshot(t, ".")
	a := run("render", "--model", filepath.Join(link, "model.json"), "--html", filepath.Join(filepath.Dir(link), "page.html"), "--json")
	checkPathRefusal(t, a, before)
	if to, err := os.Readlink(link); err != nil || to != dir {
		t.Error("render changed the input directory link")
	}
}

func TestRenderPreservesIntermediateTemporaryLinks(t *testing.T) {
	for _, tc := range []struct{ name, target, model, report string }{
		{"input directory", ".", "alias/model.json", "report.md"},
		{"input file", "model.json", "alias", "report.md"},
		{"output directory", ".", "model.json", "alias/report.md"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			drawWith(t, quickFigure)
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "model.json"), generatedModel(1))
			link := filepath.Join(dir, ".page.html.tmp")
			symlink(t, tc.target, link)
			symlink(t, filepath.Base(link), filepath.Join(dir, "alias"))
			before := snapshot(t, ".")
			a := run("render", "--model", filepath.Join(dir, tc.model), "--report", filepath.Join(dir, tc.report), "--html", filepath.Join(dir, "page.html"), "--json")
			checkPathRefusal(t, a, before)
			if to, err := os.Readlink(link); err != nil || to != tc.target {
				t.Error("render changed an intermediate link")
			}
		})
	}
}
