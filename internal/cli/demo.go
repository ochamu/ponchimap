package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/ochamu/ponchimap/examples/first-run"
	"github.com/ochamu/ponchimap/internal/diag"
	"github.com/ochamu/ponchimap/internal/workspace"
)

func runDemo(ctx context.Context, args []string, stdout, stderr io.Writer) outcome {
	flags := newFlagSet("demo")
	root := "ponchimap-demo"
	addOutputPath(flags, &root, "root", "a new `directory` under an existing parent (default ponchimap-demo)")
	addJSONFlag(flags)
	if o, stop := parseFlags(flags, args, stdout); stop {
		return o
	}
	if ctx.Err() != nil {
		return outcome{result: runError, diagnostics: diag.List{canceled("the run was canceled before anything was made")}}
	}

	if err := workspace.CheckOutputDir(root); err != nil {
		return refused("--root: %s", err)
	}
	dir := filepath.Clean(root)
	if err := os.Mkdir(dir, 0o755); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return refused("%q already exists. Choose a new directory with --root", dir)
		}
		return outcome{result: runError, diagnostics: diag.List{{
			Severity: diag.Error, Code: "output.unwritable", Location: diag.Location{Path: dir},
			Message: "the demo directory cannot be created",
			Hint:    "Choose a new directory with --root under an existing directory you can write to.",
		}}}
	}
	o := outcome{artifacts: []artifact{{Kind: "demo", Path: dir}}, lines: []string{"created " + dir + " for the sample memo app"}}
	steps, err := workspace.Init(dir)
	for _, s := range steps {
		if s.Action == workspace.Made {
			o.artifacts = append(o.artifacts, artifact{Kind: string(s.Kind), Path: s.Path})
		}
	}
	if err != nil {
		o.result = runError
		o.diagnostics = diag.List{notMade(dir, err)}
		return o
	}

	findings := filepath.Join(dir, workspace.DefaultFindings)
	files := demoFindings(findings)
	if err := workspace.Save(files); err != nil {
		o.result = runError
		o.diagnostics = diag.List{unwritable(err)}
		return o
	}
	for _, file := range files {
		o.artifacts = append(o.artifacts, artifact{Kind: "finding", Path: file.Path})
	}

	// Every path is explicit, including no supplements. The directory the
	// demo was launched from may contain a real project's workspace.
	model := filepath.Join(dir, workspace.DefaultModel)
	view := filepath.Join(dir, workspace.DefaultView)
	// Join removes the explicit ./ that distinguishes a path from a flag.
	outputPath := func(name string) string {
		path := filepath.Join(dir, name)
		if strings.HasPrefix(path, "-") {
			return "." + string(filepath.Separator) + path
		}
		return path
	}
	html := outputPath("report.html")
	o.addStep(runImport(ctx, []string{
		"--input", findings, "--model", model, "--supplements=",
	}, stdout, stderr))
	if o.diagnostics.HasErrors() {
		return o
	}
	rendered := runRender(ctx, []string{
		"--model", model, "--view", view, "--output", outputPath(workspace.DefaultFigureDir),
		"--report", outputPath(workspace.DefaultReport), "--html", html,
	}, stdout, stderr)
	const redraw = tool + " render --html report.html"
	for i, d := range rendered.diagnostics {
		if d.Code == "run.canceled" {
			rendered.diagnostics[i].Message = "rendering was canceled after the sample model was saved"
			rendered.diagnostics[i].Hint = fmt.Sprintf("Run %q from %q.", redraw, dir)
		}
	}
	o.addStep(rendered)
	if !o.diagnostics.HasErrors() {
		o.lines = append(o.lines,
			"open "+html+" in a browser to explore the diagram and its evidence",
			fmt.Sprintf("next: edit %s and run %q from %s", view, redraw, dir))
	}
	return o
}

func demoFindings(dir string) []workspace.File {
	entries, err := firstrun.Files.ReadDir("findings")
	if err != nil {
		panic(err)
	}
	var files []workspace.File
	for _, entry := range entries {
		data, err := firstrun.Files.ReadFile("findings/" + entry.Name())
		if err != nil {
			panic(err)
		}
		files = append(files, workspace.File{Path: filepath.Join(dir, entry.Name()), Data: data})
	}
	return files
}

func (o *outcome) addStep(step outcome) {
	if step.result != ok {
		o.result = step.result
	}
	o.diagnostics = append(o.diagnostics, step.diagnostics...)
	o.artifacts = append(o.artifacts, step.artifacts...)
	// A failed render's "nothing is saved" only applies to its own files.
	if !step.diagnostics.HasErrors() {
		o.lines = append(o.lines, step.lines...)
	}
}
