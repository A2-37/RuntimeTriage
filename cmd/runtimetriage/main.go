package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"

	"github.com/CristianFPS101/RuntimeTriage/internal/engine"
	"github.com/CristianFPS101/RuntimeTriage/internal/report"
	"github.com/CristianFPS101/RuntimeTriage/internal/rules"
)

var version = "0.1.0-beta.2"

const usage = `Usage
  runtimetriage scan [--path DIR] [--json | --markdown | --summary] [--no-color]
  runtimetriage explain RULE_ID
  runtimetriage rules
  runtimetriage version

Exit codes
  0  No confirmed diagnostic errors, or the command succeeded
  1  Scan found at least one confirmed diagnostic error
  2  Invalid arguments or the command could not complete
`

const scanUsage = `Usage
  runtimetriage scan [--path DIR] [--json | --markdown | --summary] [--no-color]

  --path DIR    Scan DIR. Default is the current directory.
  --json        Write structured JSON.
  --markdown    Write a shareable Markdown report.
  --summary     Show totals and one line per error, warning or unknown.
  --no-color    Disable terminal colors. NO_COLOR also disables them.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, out, errOut io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(errOut, usage)
		return 2
	}
	var err error
	switch args[0] {
	case "help", "--help", "-h":
		err = printUsage(out, args[1:])
		if errors.Is(err, errHelpTopic) {
			return fail(errOut, "unknown help topic. Run runtimetriage --help.")
		}
	case "scan":
		return scan(args[1:], out, errOut)
	case "explain":
		switch {
		case len(args) == 2 && helpFlag(args[1]):
			_, err = fmt.Fprintln(out, "Usage\n  runtimetriage explain RULE_ID")
		case len(args) != 2:
			return fail(errOut, "usage is runtimetriage explain RULE_ID.")
		default:
			for _, definition := range rules.All() {
				if definition.ID == args[1] {
					_, err = fmt.Fprintf(out, "%s · %s\n\n%s\n\nExpected: %s\nLimitations: %s\nRemediation: %s\n",
						definition.ID, definition.Title, definition.Description, definition.Expected, definition.Limitations, definition.Remediation)
					if err != nil {
						return fail(errOut, "could not write command output.")
					}
					return 0
				}
			}
			return fail(errOut, "unknown rule. Run runtimetriage rules for available IDs.")
		}
	case "rules", "version":
		if len(args) == 2 && helpFlag(args[1]) {
			_, err = fmt.Fprintf(out, "Usage\n  runtimetriage %s\n", args[0])
		} else if len(args) != 1 {
			return fail(errOut, "this command takes no arguments.")
		} else if args[0] == "rules" {
			err = listRules(out)
		} else {
			_, err = fmt.Fprintf(out, "runtimetriage %s (%s/%s, %s)\n", version, runtime.GOOS, runtime.GOARCH, runtime.Version())
		}
	default:
		return fail(errOut, "unknown command. Run runtimetriage --help.")
	}
	if err != nil {
		return fail(errOut, "could not write command output.")
	}
	return 0
}

var errHelpTopic = errors.New("unknown help topic")

func helpFlag(s string) bool { return s == "--help" || s == "-h" }

func printUsage(w io.Writer, args []string) error {
	if len(args) == 0 {
		_, err := fmt.Fprint(w, usage)
		return err
	}
	if len(args) != 1 {
		return errHelpTopic
	}
	switch args[0] {
	case "scan":
		_, err := fmt.Fprint(w, scanUsage)
		return err
	case "explain":
		_, err := fmt.Fprintln(w, "Usage\n  runtimetriage explain RULE_ID")
		return err
	case "rules", "version":
		_, err := fmt.Fprintf(w, "Usage\n  runtimetriage %s\n", args[0])
		return err
	default:
		return errHelpTopic
	}
}

func listRules(w io.Writer) error {
	if _, err := fmt.Fprintln(w, "Available rules"); err != nil {
		return err
	}
	for _, rule := range rules.All() {
		if _, err := fmt.Fprintf(w, "  %-8s %s\n", rule.ID, rule.Title); err != nil {
			return err
		}
	}
	return nil
}

func scan(args []string, out, errOut io.Writer) int {
	flags := flag.NewFlagSet("scan", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	path := flags.String("path", ".", "project directory")
	jsonOutput := flags.Bool("json", false, "JSON report")
	markdown := flags.Bool("markdown", false, "Markdown report")
	summary := flags.Bool("summary", false, "brief terminal report")
	noColor := flags.Bool("no-color", false, "disable terminal colors")
	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		if _, err := fmt.Fprint(out, scanUsage); err != nil {
			return fail(errOut, "could not write command output.")
		}
		return 0
	} else if err != nil || flags.NArg() != 0 || *path == "" {
		return fail(errOut, "invalid scan arguments. Run runtimetriage scan --help.")
	}
	if *jsonOutput && *markdown || *summary && (*jsonOutput || *markdown) {
		return fail(errOut, "choose one of --json, --markdown or --summary.")
	}
	format := report.Text
	if *jsonOutput {
		format = report.JSON
	} else if *markdown {
		format = report.Markdown
	} else if *summary {
		format = report.Summary
	}

	result, err := engine.Scan(*path)
	if err != nil {
		return fail(errOut, "could not open the scan directory. Check that it exists and can be read.")
	}
	result.Version = version
	color := false
	if (format == report.Text || format == report.Summary) && !*noColor && os.Getenv("NO_COLOR") == "" {
		if file, ok := out.(*os.File); ok {
			var restore func()
			color, restore = terminalColor(file)
			defer restore()
		}
	}
	if err := report.Write(out, result, format, color); err != nil {
		return fail(errOut, "could not write diagnostic report.")
	}
	return result.ExitCode()
}

func fail(w io.Writer, message string) int {
	fmt.Fprintf(w, "runtimetriage: %s\n", message)
	return 2
}
