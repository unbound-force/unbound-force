// Command spec-files maintains the customized Speckit and OpenSpec files
// that uf ships (internal/scaffold/shipped). "generate" rebuilds them
// from the installed tools with a model; "check" compares them with what
// the supported tool versions generate, without a model. Run it from the
// repo root.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/unbound-force/unbound-force/internal/scaffold"
)

func main() {
	os.Exit(run(os.Args[1:], scaffold.CustomizationOptions{TargetDir: ".", Stdout: os.Stdout}, os.Stderr))
}

// run executes one subcommand and returns the exit code. opts and stderr
// are injected for testability.
func run(args []string, opts scaffold.CustomizationOptions, stderr io.Writer) int {
	command := ""
	if len(args) == 1 {
		command = args[0]
	}
	var err error
	switch command {
	case "generate":
		err = generate(opts)
	case "check":
		err = check(opts, stderr)
	default:
		_, _ = fmt.Fprintln(stderr, "usage: spec-files generate|check")
		return 2
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "spec-files: %v\n", err)
		return 1
	}
	return 0
}

func generate(opts scaffold.CustomizationOptions) error {
	v, changed, err := scaffold.GenerateShippedFiles(opts)
	if err != nil {
		return err
	}
	outcome := "unchanged"
	if changed {
		outcome = "written; review the diff"
	}
	_, _ = fmt.Fprintf(opts.Stdout, "revision %d for Speckit %s and OpenSpec %s: %s\n", v.Revision, v.Speckit, v.OpenSpec, outcome)
	return nil
}

func check(opts scaffold.CustomizationOptions, stderr io.Writer) error {
	problems, err := scaffold.CheckShippedFiles(opts)
	if err != nil {
		return err
	}
	for _, p := range problems {
		_, _ = fmt.Fprintf(stderr, "  %s\n", p)
	}
	if len(problems) > 0 {
		return fmt.Errorf("%d shipped file(s) differ from the stock files; run make ship-spec-files", len(problems))
	}
	_, _ = fmt.Fprintln(opts.Stdout, "shipped files match the stock files")
	return nil
}
