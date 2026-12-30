package security

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestInstallBoundary(t *testing.T) {
	d := t.TempDir()
	sub := filepath.Join(d, "nested")
	if err := os.MkdirAll(filepath.Join(d, ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	if workspace(sub) != d {
		t.Fatal("missed ancestor checkout")
	}
	if trusted("node", filepath.Join(d, "node")) {
		t.Fatal("untrusted installation")
	}
	if runtime.GOOS == "windows" {
		if !trusted("node", filepath.Join(os.Getenv("ProgramFiles"), "nodejs", "node.exe")) {
			t.Fatal("official node path")
		}
	} else if !trusted("node", "/usr/bin/node") {
		t.Fatal("system node")
	}
	for _, name := range []string{"python", "node", "bun", "npm"} {
		if _, ok := Version(name, filepath.Join(d, "node"), sub); ok {
			t.Fatal(name)
		}
	}
}
