package probe

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEarlierUnsafeEntry(t *testing.T) {
	d := t.TempDir()
	file(t, filepath.Join(d, executable("python")), "fake")
	file(t, filepath.Join(d, executable("pip")), "#!"+filepath.Join(d, executable("python"))+"\n")
	s := Inspect(d, "."+string(os.PathListSeparator)+d, true, false)
	if s.Pip != Unresolved || !s.Tools["python"].Uncertain {
		t.Fatal("ambiguous search order")
	}
}
