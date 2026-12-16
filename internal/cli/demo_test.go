package cli

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ochamu/ponchimap/internal/render"
)

func TestDemoRunsOfflineBesideAnUnrelatedProject(t *testing.T) {
	sample := snapshot(t, "../../examples/first-run/findings")
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	for _, file := range []string{".ponchimap/supplements.yaml", defaultModel, "architecture.view.yaml", "docs/architecture/overview.svg", "report.html"} {
		writeFile(t, file, "unrelated project")
	}
	before := snapshot(t, ".")
	a := run("demo", "--json")
	out := machine(t, a.stdout)
	if a.code != 0 || out.Status != "ok" || len(out.Diagnostics) != 0 {
		t.Fatalf("demo: exit %d, status %s\n%s", a.code, out.Status, a.stderr)
	}
	after := snapshot(t, ".")
	maps.DeleteFunc(after, func(path, data string) bool { return strings.HasPrefix(path, "ponchimap-demo/") })
	if !maps.Equal(before, after) {
		t.Error("demo changed files outside its directory")
	}
	if !maps.Equal(sample, snapshot(t, "ponchimap-demo/.ponchimap/findings")) {
		t.Error("the demo does not use the published findings")
	}
	created := map[string]string{}
	for _, item := range out.Artifacts {
		path := filepath.ToSlash(item.Path)
		if !exists(item.Path) || (path != "ponchimap-demo" && !strings.HasPrefix(path, "ponchimap-demo/")) {
			t.Errorf("unexpected artifact %q", path)
		}
		created[path] = item.Kind
	}
	for path, kind := range map[string]string{
		"architecture.view.yaml":         "view_config",
		defaultModel:                     "model",
		".ponchimap/acquisitions.json":   "acquisitions",
		".ponchimap/report.md":           "report",
		"docs/architecture/overview.svg": "svg",
		"docs/architecture/overview.png": "png",
		"report.html":                    "html",
	} {
		file := "ponchimap-demo/" + path
		if created[file] != kind || readFile(t, file) == "" {
			t.Errorf("expected a nonempty %s at %s in the demo output", kind, file)
		}
	}
	if !strings.Contains(a.stderr, filepath.Join("ponchimap-demo", "report.html")) || !strings.Contains(a.lastLine(), "ponchimap render --html report.html") {
		t.Errorf("the demo does not say where to find the HTML and how to draw it again:\n%s", a.stderr)
	}
	t.Chdir("ponchimap-demo")
	if a := run("lint"); a.code != 0 || a.lastLine() != "0 errors, 0 warnings" {
		t.Errorf("the demo cannot be linted on its own: exit %d\n%s", a.code, a.stderr)
	}
}

func TestDemoRequiresANewDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFile(t, "ponchimap-demo/report.html", "previous demo")
	writeFile(t, "file", "user file")
	if err := os.Mkdir("empty", 0o755); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, ".")
	checkPathRefusal(t, run("demo", "--json"), before)
	for _, name := range []string{"", ".", "empty", "file", "--json"} {
		checkPathRefusal(t, run("demo", "--root", name, "--json"), before)
	}
	a := run("demo", "--root", "missing/parent", "--json")
	out := machine(t, a.stdout)
	only(t, out.Diagnostics, "output.unwritable")
	if a.code != 4 || len(out.Artifacts) > 0 || exists("missing") {
		t.Errorf("demo with missing parent: exit %d, artifacts %+v", a.code, out.Artifacts)
	}
}

func TestDemoLeavesExistingLinksAlone(t *testing.T) {
	t.Chdir(t.TempDir())
	missing := filepath.Join(t.TempDir(), "missing")
	for _, target := range []string{t.TempDir(), missing} {
		link := filepath.Join(t.TempDir(), "demo")
		symlink(t, target, link)
		a := run("demo", "--root", link)
		assertRefused(t, "symbolic link", a)
		if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Errorf("demo removed the symbolic link: %v", err)
		}
		if exists(filepath.Join(target, ".ponchimap")) || exists(missing) {
			t.Errorf("demo wrote through the symbolic link to %s", target)
		}
	}
}

func TestDemoRefusesARootThatChangesWhenCleaned(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	child := filepath.Join(t.TempDir(), "child")
	if err := os.Mkdir(child, 0o755); err != nil {
		t.Fatal(err)
	}
	symlink(t, child, "link")
	got, err := os.Stat("link/..")
	if err != nil {
		t.Fatal(err)
	}
	parent, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if os.SameFile(got, parent) {
		t.Skip("this system resolves .. before the link")
	}
	assertRefused(t, "ambiguous path", run("demo", "--root", "link/../demo"))
	if exists("demo") || exists("link/../demo") {
		t.Error("demo wrote a directory despite the ambiguous root")
	}
}

func TestACanceledDemoMakesNothing(t *testing.T) {
	t.Chdir(t.TempDir())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	a := runWith(ctx, "demo", "--json")
	out := machine(t, a.stdout)
	only(t, out.Diagnostics, "run.canceled")
	if a.code != 4 || len(out.Artifacts) != 0 || exists("ponchimap-demo") {
		t.Errorf("canceled demo: exit %d, artifacts %+v", a.code, out.Artifacts)
	}
}

func TestDemoKeepsTheSampleModelIfRenderingStops(t *testing.T) {
	t.Chdir(t.TempDir())
	dir := filepath.Join(t.TempDir(), "demo files")
	drawWith(t, func(context.Context, render.Options) (*render.Result, error) {
		return nil, context.Canceled
	})
	a := run("demo", "--root", dir, "--json")
	out := machine(t, a.stdout)
	if d := only(t, out.Diagnostics, "run.canceled"); !strings.Contains(d.Hint, "ponchimap render --html report.html") {
		t.Errorf("demo did not explain how to resume from the model: %s", d.Hint)
	}
	if a.code != 4 || out.Status != "error" || !exists(filepath.Join(dir, defaultModel)) || exists(filepath.Join(dir, "report.html")) {
		t.Errorf("demo stopped while drawing: exit %d, status %s\n%s", a.code, out.Status, a.stderr)
	}
	for _, item := range out.Artifacts {
		if !exists(item.Path) {
			t.Errorf("demo listed a file that was not saved: %s", item.Path)
		}
	}
}

func TestDemoAcceptsExplicitDashPrefixedDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	if a := run("demo", "--root", "./-demo"); a.code != 0 || !exists("-demo/report.html") {
		t.Fatalf("demo: exit %d, %s", a.code, a.stderr)
	}
}
