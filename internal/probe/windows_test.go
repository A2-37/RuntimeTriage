//go:build windows

package probe

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsLookup(t *testing.T) {
	t.Setenv("PATHEXT", ".COM;.EXE;.BAT;.CMD")
	d := t.TempDir()
	apps := filepath.Join(d, "Microsoft", "WindowsApps")
	file(t, filepath.Join(apps, "python.exe"), "alias")
	file(t, filepath.Join(d, "python.exe"), "candidate")
	file(t, filepath.Join(d, "npm.cmd"), "@echo do not run")
	file(t, filepath.Join(d, "npm.exe"), "candidate")
	s := Inspect(d, apps+";"+d+";"+d+string(os.PathSeparator), true, true)
	if !s.Tools["python"].Uncertain || len(s.Duplicates) != 1 || filepath.Ext(s.Tools["npm"].Hits[0].Path) != ".exe" {
		t.Fatal(s)
	}
}
func TestWindowsPipLauncher(t *testing.T) {
	d := t.TempDir()
	python := file(t, filepath.Join(d, "folder with spaces", "python.exe"), "fake")
	pip := file(t, filepath.Join(d, "pip.exe"), "MZlauncher#!\""+python+"\"\r\nPK")
	if pipBinding(pip, python) != Match {
		t.Fatal("quoted launcher path")
	}
}
