package cli

import (
	"context"
	"errors"
	"io"
	"strings"

	"github.com/ochamu/ponchimap/internal/diag"
	"github.com/ochamu/ponchimap/internal/lint"
)

func runLint(_ context.Context, args []string, stdout, _ io.Writer) outcome {
	flags := newFlagSet("lint")
	in := addInputFlags(flags)
	failOn := "error"
	flags.Func("fail-on", "set the failure `condition` (default error). Use mismatch to exit 1 on mismatches or warning to exit 1 on any warning. Errors always exit 2.", func(value string) error {
		switch value {
		case "error", "mismatch", "warning":
			failOn = value
			return nil
		}
		return errors.New("choose error, mismatch, or warning")
	})
	if o, stop := parseFlags(flags, args, stdout); stop {
		return o
	}
	if o, stop := unnamed(in.modelPath()); stop {
		return o
	}
	model, config := in.read()
	_, list := lint.Check(lint.Input{Model: model, View: config})

	failures := 0
	matched := false
	for _, d := range list {
		if d.Severity == diag.Error {
			failures++
		} else if failOn == "warning" || (failOn == "mismatch" && strings.HasPrefix(d.Code, "mismatch.")) {
			matched = true
		}
	}
	o := outcome{diagnostics: list, lines: []string{lint.Count(failures, "error") + ", " + lint.Count(len(list)-failures, "warning")}}
	if failures > 0 {
		o.result = inputError
	} else if matched {
		o.result = lintFailed
		o.lines = append(o.lines, "lint failed (--fail-on "+failOn+")")
	}
	return o
}
