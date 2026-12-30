package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/CristianFPS101/RuntimeTriage/internal/rules"
)

func TestExecutableCommands(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "runtimetriage")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	build := exec.Command("go", "build", "-o", exe, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, out)
	}
	root := filepath.Join(t.TempDir(), "private fixture é 字")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	fixture := map[string]string{
		"package.json": `{"engines":{"node":">=22"}}`,
		".nvmrc":       "20\n",
		".env":         "INTEGRATION_TOKEN=never-share-this-token\n",
	}
	for name, body := range fixture {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	invoke := func(want int, args ...string) string {
		t.Helper()
		cmd := exec.Command(exe, args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "PATH=")
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		code := 0
		if err := cmd.Run(); err != nil {
			var exit *exec.ExitError
			if !errors.As(err, &exit) {
				t.Fatal(err)
			}
			code = exit.ExitCode()
		}
		if code != want || code != 2 && stderr.Len() > 0 {
			t.Fatalf("%v exit %d, want %d\nstdout:\n%s\nstderr:\n%s", args, code, want, &stdout, &stderr)
		}
		combined := stdout.String() + stderr.String()
		for _, private := range []string{"private fixture", "never-share-this-token", "\x1b"} {
			if strings.Contains(combined, private) {
				t.Fatalf("%v leaked %q", args, private)
			}
		}
		return combined
	}
	for _, tc := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"--help"}, 0, "Usage"},
		{[]string{"version"}, 0, runtime.GOOS + "/" + runtime.GOARCH},
		{[]string{"rules"}, 0, "JS003"},
		{[]string{"explain", "JS003"}, 0, "Remediation"},
		{[]string{"scan", "--no-color"}, 1, "JS003"},
		{[]string{"scan", "--markdown", "--path", root}, 1, "## ERROR"},
		{[]string{"scan", "--path", filepath.Join(root, "absent")}, 2, "could not open"},
	} {
		if got := invoke(tc.code, tc.args...); !strings.Contains(got, tc.want) {
			t.Fatalf("%v missing %q:\n%s", tc.args, tc.want, got)
		}
	}
	body := invoke(1, "scan", "--json")
	if body != invoke(1, "scan", "--json") {
		t.Fatal("unchanged inputs produced different reports")
	}
	var result rules.Report
	if err := json.Unmarshal([]byte(body), &result); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, finding := range result.Findings {
		if finding.ID == "JS003" && finding.State == rules.Error {
			found = finding.Source != "" && finding.Evidence != ""
		}
	}
	if !found {
		t.Fatal("missing Node declaration conflict evidence")
	}
	for name, want := range fixture {
		got, err := os.ReadFile(filepath.Join(root, name))
		if err != nil || string(got) != want {
			t.Fatalf("scan modified %s: %v", name, err)
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != len(fixture) {
		t.Fatal("scan changed the fixture directory")
	}
}
