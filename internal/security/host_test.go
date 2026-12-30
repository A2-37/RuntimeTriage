package security

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestTrustRejectsAliasesAndTemporaryBinaries(t *testing.T) {
	d := t.TempDir()
	fake := filepath.Join(d, "python.exe")
	if err := os.WriteFile(fake, []byte("MZno"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, ok := Version("python", fake, t.TempDir()); ok {
		t.Fatal("accepted outside standard installs")
	}
	if Eligible(d, t.TempDir()) || Eligible(fake, filepath.Join(d, "missing")) {
		t.Fatal("invalid base")
	}
	if err := os.WriteFile(fake, []byte("MZ"), 0600); err != nil {
		t.Fatal(err)
	}
	if Eligible(fake, t.TempDir()) {
		t.Fatal("short magic")
	}
	if trusted("python", filepath.Join(d, "python-helper.exe")) || trusted("node", fake) {
		t.Fatal("wrong names")
	}
	if runtime.GOOS == "windows" {
		base := os.Getenv("ProgramFiles")
		if trusted("python", filepath.Join(base, "Other", "python.exe")) || trusted("python", filepath.Join(base, "Python312", "scripts", "python.exe")) {
			t.Fatal("accepted unrelated program")
		}
		if !trusted("python", filepath.Join(base, "Python312", "python.exe")) {
			t.Fatal("expected conventional Python installation")
		}
	}
}
