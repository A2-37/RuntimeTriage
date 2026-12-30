package security

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBoundedRead(t *testing.T) {
	d := t.TempDir()
	root, err := os.OpenRoot(d)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err = os.WriteFile(filepath.Join(d, "plain"), []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	if b, ok := Read(root, "plain", 5); !ok || string(b) != "hello" {
		t.Fatal("plain read")
	}
	if _, ok := Read(root, "plain", 4); ok {
		t.Fatal("oversize")
	}
	for _, name := range []string{".", "../plain", "absent", filepath.Join(d, "plain")} {
		if _, ok := Read(root, name, 10); ok {
			t.Fatal(name)
		}
	}
	if os.Symlink("plain", filepath.Join(d, "alias")) == nil {
		if _, ok := Read(root, "alias", 10); ok {
			t.Fatal("symlink")
		}
	}
}
func TestRejectRepositoryAndScripts(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "node")
	if err := os.WriteFile(p, []byte("#!/bin/sh\nexit 1"), 0700); err != nil {
		t.Fatal(err)
	}
	if Eligible(p, d) || Eligible(p, t.TempDir()) {
		t.Fatal("script accepted")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if Eligible(self, filepath.Dir(self)) || !Eligible(self, d) {
		t.Fatal("binary trust boundary")
	}
	if Eligible("node", d) || Eligible(filepath.Join(d, "none"), d) {
		t.Fatal("missing")
	}
}
func TestExecutionLimits(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		mode  string
		delay time.Duration
		want  bool
	}{{"ok", 5 * time.Second, true}, {"large", 5 * time.Second, false}, {"hang", 100 * time.Millisecond, false}, {"fail", 5 * time.Second, false}} {
		out, ok := run(self, []string{"-test.run=^TestChild$", "--", tc.mode}, tc.delay)
		if ok != tc.want || ok && out != "v20.1.0" {
			t.Fatalf("%s %q %v", tc.mode, out, ok)
		}
	}
}
func TestChild(t *testing.T) {
	if len(os.Args) < 3 || os.Args[len(os.Args)-2] != "--" {
		return
	}
	switch os.Args[len(os.Args)-1] {
	case "ok":
		os.Stdout.WriteString("v20.1.0\n")
	case "large":
		os.Stdout.WriteString(strings.Repeat("f", 8000))
	case "hang":
		time.Sleep(10 * time.Second)
	default:
		os.Exit(3)
	}
	os.Exit(0)
}
