package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSummaryAndFormats(t *testing.T) {
	d := t.TempDir()
	t.Setenv("PATH", d)
	if err := os.WriteFile(filepath.Join(d, "package.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	rc := run([]string{"scan", "--path", d, "--summary", "--no-color"}, &out, &stderr)
	if rc != 1 || !strings.Contains(out.String(), "JS001") || !strings.Contains(out.String(), "ERROR") || strings.Contains(out.String(), "Severity:") || !strings.Contains(out.String(), "JavaScript") || strings.Count(out.String(), "\n") > 8 {
		t.Fatalf("exit %d, output %q errors %q", rc, out.String(), stderr.String())
	}
	for _, f := range []string{"--json", "--markdown"} {
		if run([]string{"scan", "--summary", f}, &out, &stderr) != 2 {
			t.Error("format conflict")
		}
	}
}
