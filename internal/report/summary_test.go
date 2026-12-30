package report

import (
	"bytes"
	"github.com/CristianFPS101/RuntimeTriage/internal/rules"
	"strings"
	"testing"
)

func TestSummaryShowsUnresolvedAndCounts(t *testing.T) {
	r := sampleReport()
	r.Projects = 1
	r.Scopes = []rules.Scope{{Source: "root", Types: []string{"Python", "TypeScript"}}}
	for _, state := range []rules.State{rules.Warning, rules.Unknown, rules.Skipped} {
		r.Findings = append(r.Findings, rules.Finding{Definition: rules.Definition{ID: "D" + string(state)}, State: state, Source: "file", Evidence: "observed"})
	}
	var b bytes.Buffer
	if err := Write(&b, r, Summary, false); err != nil {
		t.Fatal(err)
	}
	got := b.String()
	if !strings.Contains(got, "Projects 1 (Python, TypeScript)") || !strings.Contains(got, "ERROR 1  |  WARNING 1  |  UNKNOWN 1  |  PASS 1  |  SKIPPED 1") || !strings.Contains(got, "DUNKNOWN") || strings.Contains(got, "DSKIPPED") || strings.Contains(got, "TEST.001") || strings.Count(got, "\n") != 4 {
		t.Fatal(got)
	}
	for _, format := range []Format{Summary, Text, Markdown} {
		b.Reset()
		if err := Write(&b, r, format, true); err != nil {
			t.Fatal(err)
		}
		if format != Summary && !strings.Contains(b.String(), "root (Python, TypeScript)") {
			t.Fatal("scope missing")
		}
		if strings.Contains(b.String(), "\x1b[") != (format != Markdown) {
			t.Fatal("unexpected color behavior")
		}
	}
}
