package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/CristianFPS101/RuntimeTriage/internal/rules"
)

func sampleReport() rules.Report {
	return rules.Report{
		Version: "0.1.0-beta.1", Projects: 2,
		Findings: []rules.Finding{
			{Definition: rules.Definition{ID: "TEST.001", Title: "Matching version", Description: "The versions agree.", Expected: "18", Remediation: "Check the runtime.", Limitations: "Stable releases."}, State: rules.Pass, Severity: "info", Evidence: "18", Source: ".node-version", Verification: "verified"},
			{Definition: rules.Definition{ID: "TEST.002", Title: "Runtime conflict", Description: "The versions disagree.", Expected: "22", Remediation: "Use a supported version.", Limitations: "Stable releases."}, State: rules.Error, Severity: "error", Evidence: "18", Source: "Project 2 · package.json", Verification: "verified"},
		},
	}
}

func TestJSONContract(t *testing.T) {
	var out bytes.Buffer
	if err := Write(&out, sampleReport(), JSON, false); err != nil {
		t.Fatal(err)
	}
	var got rules.Report
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := sampleReport()
	if got.Version != want.Version || got.Projects != want.Projects || len(got.Findings) != 2 || got.Findings[1] != want.Findings[1] {
		t.Fatalf("report mismatch: %+v", got)
	}
	out.Reset()
	if err := Write(&out, rules.Report{}, JSON, false); err != nil || !strings.Contains(out.String(), "\"findings\": []") {
		t.Fatalf("empty findings must be a JSON array: %s (%v)", &out, err)
	}
}

func TestReadableFormats(t *testing.T) {
	for _, format := range []Format{Text, Markdown} {
		var out bytes.Buffer
		if err := Write(&out, sampleReport(), format, false); err != nil {
			t.Fatal(err)
		}
		body := out.String()
		for _, want := range []string{"0.1.0-beta.1", "TEST.002", "Runtime conflict", "The versions disagree.", "18", "22", "Project 2", "package.json", "Use a supported version.", "verified", "ERROR", "PASS"} {
			if !strings.Contains(body, want) {
				t.Errorf("%v missing %q", format, want)
			}
		}
		if strings.Index(body, "TEST.002") > strings.Index(body, "TEST.001") {
			t.Error("expected errors before passes")
		}
		if strings.Contains(body, "\x1b") {
			t.Error("unexpected ANSI")
		}
	}
}

func TestMarkdownEscapesContent(t *testing.T) {
	var out bytes.Buffer
	r := sampleReport()
	r.Findings[0].Evidence = "<script> *Injected* [label](https://example.invalid)"
	if err := Write(&out, r, Markdown, true); err != nil {
		t.Fatal(err)
	}
	if body := out.String(); strings.Contains(body, "<script>") || strings.Contains(body, "*Injected*") || strings.Contains(body, "[label](") || strings.Contains(body, "\x1b") {
		t.Fatal(body)
	}
}

func TestTerminalColorsStateOnly(t *testing.T) {
	var out bytes.Buffer
	if err := Write(&out, sampleReport(), Text, true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "\x1b[31mERROR\x1b[0m") || !strings.Contains(out.String(), "\x1b[32mPASS\x1b[0m") {
		t.Fatal(out.String())
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }

func TestWriteFailure(t *testing.T) {
	for _, format := range []Format{Text, JSON, Markdown, Format(42)} {
		if Write(brokenWriter{}, sampleReport(), format, false) == nil {
			t.Errorf("%v accepted an unavailable output or unknown format", format)
		}
	}
}
