// Package report formats findings whose evidence has already been redacted.
package report

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/CristianFPS101/RuntimeTriage/internal/rules"
)

type Format int

const (
	Text Format = iota
	JSON
	Markdown
	Summary
)

var markdownEscaper = strings.NewReplacer(
	"&", "&amp;", "<", "&lt;", ">", "&gt;",
	"\\", "\\\\", "`", "\\`", "*", "\\*", "_", "\\_",
	"[", "\\[", "]", "\\]", "~", "\\~", "|", "\\|",
)

var displayOrder = []rules.State{rules.Error, rules.Warning, rules.Unknown, rules.Pass, rules.Skipped}

func Write(w io.Writer, r rules.Report, format Format, color bool) error {
	if format == JSON {
		if r.Findings == nil {
			r.Findings = []rules.Finding{}
		}
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		return encoder.Encode(r)
	}
	if format != Text && format != Markdown && format != Summary {
		return errors.New("unknown report format")
	}

	var out strings.Builder
	escape := func(s string) string { return s }
	if format == Markdown {
		out.WriteString("# ")
		escape = markdownEscaper.Replace
	}
	if format == Summary {
		fmt.Fprintf(&out, "RuntimeTriage %s  |  Projects %d", r.Version, r.Projects)
		if len(r.Scopes) == 1 {
			fmt.Fprintf(&out, " (%s)", strings.Join(r.Scopes[0].Types, ", "))
		}
		counts := map[rules.State]int{}
		for _, f := range r.Findings {
			counts[f.State]++
		}
		for _, state := range displayOrder {
			fmt.Fprintf(&out, "  |  %s %d", state, counts[state])
		}
		out.WriteByte('\n')
	} else {
		fmt.Fprintf(&out, "RuntimeTriage %s diagnostic report\n\nProjects detected: %d\n", escape(r.Version), r.Projects)
		for _, scope := range r.Scopes {
			fmt.Fprintf(&out, "\n- %s (%s)\n", escape(scope.Source), strings.Join(scope.Types, ", "))
		}
	}
	for _, state := range displayOrder {
		if format == Summary {
			if state == rules.Pass || state == rules.Skipped {
				continue
			}
			label := string(state)
			if color {
				label = coloredState(state)
			}
			for _, f := range r.Findings {
				if f.State == state {
					fmt.Fprintf(&out, "%s  %s  %s  |  %s  |  %s\n", label, f.ID, f.Title, f.Source, f.Evidence)
				}
			}
			continue
		}
		count := 0
		for _, finding := range r.Findings {
			if finding.State == state {
				count++
			}
		}
		if count == 0 {
			continue
		}
		if format == Markdown {
			fmt.Fprintf(&out, "\n## %s (%d)\n", state, count)
		} else {
			label := string(state)
			if color {
				label = coloredState(state)
			}
			fmt.Fprintf(&out, "\n%s (%d)\n", label, count)
		}
		for _, f := range r.Findings {
			if f.State != state {
				continue
			}
			if format == Markdown {
				fmt.Fprintf(&out, "\n### %s · %s\n\n", escape(f.ID), escape(f.Title))
				fmt.Fprintf(&out, "%s\n\n", escape(f.Description))
			} else {
				fmt.Fprintf(&out, "\n  %s · %s\n    %s\n", f.ID, f.Title, f.Description)
			}
			fields := []struct {
				label string
				value string
			}{
				{"Severity", f.Severity},
				{"Observed", f.Evidence},
				{"Expected", f.Expected},
				{"Source", f.Source},
				{"Remediation", f.Remediation},
				{"Verification", f.Verification},
			}
			for _, field := range fields {
				if format == Markdown {
					fmt.Fprintf(&out, "- **%s** — %s\n", field.label, escape(field.value))
				} else {
					fmt.Fprintf(&out, "    %s: %s\n", field.label, field.value)
				}
			}
		}
	}
	_, err := io.WriteString(w, out.String())
	return err
}

func coloredState(state rules.State) string {
	code := "90"
	switch state {
	case rules.Error:
		code = "31"
	case rules.Warning:
		code = "33"
	case rules.Unknown:
		code = "36"
	case rules.Pass:
		code = "32"
	}
	return "\x1b[" + code + "m" + string(state) + "\x1b[0m"
}
