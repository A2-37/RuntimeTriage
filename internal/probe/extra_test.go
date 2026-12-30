package probe

import (
	"github.com/CristianFPS101/RuntimeTriage/internal/security"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestActiveMarker(t *testing.T) {
	d := t.TempDir()
	if ActiveMarker("") != Inactive || ActiveMarker(".") != Indeterminate || ActiveMarker(d) != Broken {
		t.Fatal("invalid marker")
	}
	file(t, filepath.Join(d, "pyvenv.cfg"), "home = anywhere")
	folder := "bin"
	if runtime.GOOS == "windows" {
		folder = "Scripts"
	}
	file(t, filepath.Join(d, folder, executable("python")), "fake")
	if ActiveMarker(d) != Active {
		t.Fatal("valid marker")
	}
}
func TestNonExecutableAndManager(t *testing.T) {
	d := t.TempDir()
	if err := os.Mkdir(filepath.Join(d, executable("python")), 0700); err != nil {
		t.Fatal(err)
	}
	file(t, filepath.Join(d, executable("node")), "fake")
	file(t, filepath.Join(d, executable("npm")), "fake")
	s := Inspect(d, d, true, true)
	if len(s.Broken) != 1 || s.Tools["node"].Version != "" || s.Tools["npm"].Version != "" {
		t.Fatal(s)
	}
	if raw, ok := security.Version("node", filepath.Join(d, executable("node")), d); ok || raw != "" {
		t.Fatal(raw)
	}
}
func TestBrokenPip(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "pip")
	if pipBinding(p, "python") != Unresolved {
		t.Fatal("missing")
	}
	for _, body := range []string{"MZ", "#!/bin/sh\n", "#!python -s\n", "not a wrapper", "#!/usr/bin/python -s\n"} {
		file(t, p, body)
		if pipBinding(p, filepath.Join(d, "python")) != Unresolved {
			t.Errorf("unexpected binding %s", body)
		}
	}
}
