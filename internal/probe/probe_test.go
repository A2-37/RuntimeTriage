package probe

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func file(t *testing.T, p, body string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0700); err != nil {
		t.Fatal(err)
	}
	return p
}
func executable(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}
func TestSearchOrderAndUntrusted(t *testing.T) {
	root := t.TempDir()
	a := filepath.Join(root, "first ä")
	b := filepath.Join(root, "other")
	for _, d := range []string{a, b} {
		file(t, filepath.Join(d, executable("node")), "#!/bin/sh\necho v1.2.3\n")
	}
	sep := string(os.PathListSeparator)
	path := strings.Join([]string{a, b, filepath.Join(root, "missing"), a, ".", ""}, sep)
	snap := Inspect(root, path, false, true)
	tool := snap.Tools["node"]
	if len(tool.Hits) != 2 || tool.Hits[0].Index != 1 || tool.Hits[1].Index != 2 || tool.Version != "" {
		t.Fatal(tool)
	}
	if len(snap.Duplicates) != 1 || len(snap.Missing) != 1 || len(snap.Unsafe) != 2 {
		t.Fatalf("%+v", snap)
	}
	if len(snap.Tools["npm"].Hits) != 0 {
		t.Fatal("unexpected npm")
	}
}
func TestPipLinkAndMultiplePython(t *testing.T) {
	d := t.TempDir()
	python := file(t, filepath.Join(d, executable("python")), "fake")
	file(t, filepath.Join(d, executable("python3")), "fake")
	pip := file(t, filepath.Join(d, executable("pip")), "#!"+python+"\n")
	s := Inspect(d, d, true, false)
	if s.Pip != Match || len(s.Tools["python"].Hits) != 2 {
		t.Fatal(s)
	}
	file(t, pip, "#!"+filepath.Join(d, executable("python3"))+"\n")
	if Inspect(d, d, true, false).Pip != Mismatch {
		t.Fatal("mismatch")
	}
	file(t, pip, "#!/usr/bin/env python\n")
	if Inspect(d, d, true, false).Pip != Unresolved {
		t.Fatal("dynamic")
	}
}
func TestManifestAndVersion(t *testing.T) {
	d := t.TempDir()
	path := file(t, filepath.Join(d, "npm.cmd"), `SET "NPM_CLI_JS=%~dp0\node_modules\npm\bin\npm-cli.js"`)
	file(t, filepath.Join(d, "node_modules", "npm", "bin", "npm-cli.js"), "fixture")
	file(t, filepath.Join(d, "node_modules", "npm", "package.json"), `{"name":"npm","version":"10.8.2","bin":{"npm":"bin/npm-cli.js"}}`)
	if got := managerVersion("npm", path); got != "10.8.2" {
		t.Fatal(got)
	}
	if got := managerVersion("pnpm", path); got != "" {
		t.Fatal(got)
	}
	for _, tc := range [][2]string{{"Python 3.10.1", "3.10.1"}, {"v20.12.3", "20.12.3"}, {"3.12.1 secret", ""}, {"10.1", ""}} {
		if got := numeric(tc[0]); got != tc[1] {
			t.Errorf("%s got %s", tc[0], got)
		}
	}
}
func TestVirtual(t *testing.T) {
	d := t.TempDir()
	if Venv(d, ".venv/pyvenv.cfg", "") != Broken {
		t.Fatal("missing interpreter")
	}
	folder := "bin"
	if runtime.GOOS == "windows" {
		folder = "Scripts"
	}
	file(t, filepath.Join(d, ".venv", folder, executable("python")), "fake")
	if Venv(d, ".venv/pyvenv.cfg", "") != Inactive || Venv(d, ".venv/pyvenv.cfg", filepath.Join(d, ".venv")) != Active {
		t.Fatal("activation")
	}
}
func TestPathBound(t *testing.T) {
	s := Inspect(t.TempDir(), strings.Repeat("."+string(os.PathListSeparator), 600), false, false)
	if !s.Partial {
		t.Fatal("no limit")
	}
}
func TestBrokenLink(t *testing.T) {
	d := t.TempDir()
	if err := os.Symlink("absent", filepath.Join(d, executable("python"))); err != nil {
		t.Skip(err)
	}
	s := Inspect(d, d, true, false)
	if len(s.Broken) != 1 {
		t.Fatal(s)
	}
}
