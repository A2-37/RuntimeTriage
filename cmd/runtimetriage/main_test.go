package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CristianFPS101/RuntimeTriage/internal/rules"
)

func TestCommandDispatch(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"no args", nil, 2, "Usage"},
		{"help", []string{"--help"}, 0, "Usage"},
		{"help command", []string{"help"}, 0, "Usage"},
		{"help topic", []string{"help", "scan"}, 0, "--path"},
		{"invalid help topic", []string{"help", "private-arg"}, 2, "unknown help topic"},
		{"explain help", []string{"explain", "-h"}, 0, "RULE_ID"},
		{"scan help", []string{"scan", "--help"}, 0, "--path"},
		{"rules help", []string{"rules", "--help"}, 0, "runtimetriage rules"},
		{"version help", []string{"version", "-h"}, 0, "runtimetriage version"},
		{"version", []string{"version"}, 0, "0.1.0-beta.2"},
		{"rules", []string{"rules"}, 0, "Available rules"},
		{"unknown command", []string{"private-arg"}, 2, "unknown command"},
		{"unknown flag", []string{"scan", "--private-arg"}, 2, "invalid scan arguments"},
		{"empty path", []string{"scan", "--path", ""}, 2, "invalid scan arguments"},
		{"extra positional", []string{"scan", "private-arg"}, 2, "invalid scan arguments"},
		{"flag conflict", []string{"scan", "--json", "--markdown"}, 2, "choose one"},
		{"explain missing", []string{"explain"}, 2, "RULE_ID"},
		{"explain unknown", []string{"explain", "private-arg"}, 2, "unknown rule"},
		{"extra version args", []string{"version", "private-arg"}, 2, "takes no arguments"},
		{"extra rules args", []string{"rules", "private-arg"}, 2, "takes no arguments"},
		{"bad path", []string{"scan", "--path", filepath.Join(t.TempDir(), "private-arg")}, 2, "open"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := run(tc.args, &out, &errOut)
			combined := out.String() + errOut.String()
			if code != tc.code || !strings.Contains(combined, tc.want) || strings.Contains(combined, "private-arg") {
				t.Fatalf("exit %d, want %d, output %q", code, tc.code, combined)
			}
			if code == 2 && out.Len() > 0 || code == 0 && errOut.Len() > 0 {
				t.Fatalf("unexpected stream: stdout %q, stderr %q", &out, &errOut)
			}
		})
	}
}

type unavailableWriter struct{}

func (unavailableWriter) Write([]byte) (int, error) {
	return 0, errors.New("private write error")
}

func TestUnavailableOutput(t *testing.T) {
	t.Setenv("PATH", "")
	for _, args := range [][]string{
		{"--help"}, {"rules"}, {"version"}, {"explain", "JS003"}, {"scan", "--help"},
		{"scan", "--path", t.TempDir()},
	} {
		var errOut bytes.Buffer
		code := run(args, unavailableWriter{}, &errOut)
		if code != 2 || !strings.Contains(errOut.String(), "could not write") || strings.Contains(errOut.String(), "private") {
			t.Fatalf("%v exit %d, stderr %q", args, code, &errOut)
		}
	}
}

func TestScanRedirectToFile(t *testing.T) {
	t.Setenv("PATH", "")
	t.Setenv("TERM", "xterm")
	t.Setenv("NO_COLOR", "")
	path := filepath.Join(t.TempDir(), "terminal.txt")
	out, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	var errOut bytes.Buffer
	if code := run([]string{"scan", "--path", t.TempDir()}, out, &errOut); code != 0 {
		t.Fatalf("scan exit %d, stderr %q", code, &errOut)
	}
	data, err := os.ReadFile(path)
	if err != nil || !bytes.HasPrefix(data, []byte("RuntimeTriage")) || bytes.Contains(data, []byte("\x1b")) {
		t.Fatalf("redirected output %q, error %v", data, err)
	}
}

func TestExplainIncludesRuleDefinition(t *testing.T) {
	for _, rule := range rules.All() {
		var out, errOut bytes.Buffer
		if code := run([]string{"explain", rule.ID}, &out, &errOut); code != 0 {
			t.Fatalf("%s exit %d: %s", rule.ID, code, &errOut)
		}
		for _, want := range []string{rule.ID, rule.Title, rule.Description, rule.Expected, rule.Remediation, rule.Limitations} {
			if !strings.Contains(out.String(), want) {
				t.Errorf("%s missing %q", rule.ID, want)
			}
		}
	}
}

func TestScanFormatsAndNoWrites(t *testing.T) {
	t.Setenv("PATH", "")
	root := filepath.Join(t.TempDir(), "secret-path 上海")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, ".env")
	contents := []byte("TOKEN=secret-env-value")
	if err := os.WriteFile(file, contents, 0600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	for _, format := range []string{"--json", "--markdown", "--no-color"} {
		out.Reset()
		errOut.Reset()
		if code := run([]string{"scan", "--path", root, format}, &out, &errOut); code != 0 {
			t.Fatalf("%s exit %d: %s", format, code, &errOut)
		}
		if s := out.String(); strings.Contains(s, "secret-path") || strings.Contains(s, "secret-env-value") || strings.Contains(s, "\x1b") {
			t.Fatalf("unshareable %s: %s", format, s)
		}
		switch format {
		case "--json":
			var result rules.Report
			if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.Version != "0.1.0-beta.2" {
				t.Fatalf("invalid report: %+v %v", result, err)
			}
		case "--markdown":
			if !strings.HasPrefix(out.String(), "# RuntimeTriage") {
				t.Fatal(out.String())
			}
		case "--no-color":
			if !strings.HasPrefix(out.String(), "RuntimeTriage") {
				t.Fatal(out.String())
			}
		}
	}
	data, err := os.ReadFile(file)
	if err != nil || !bytes.Equal(data, contents) {
		t.Fatal("scan changed source contents")
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 1 {
		t.Fatal("scan changed source directory")
	}
}
