package probe

import (
	"path/filepath"
	"testing"
)

func TestSearchRespectsWindowsPATHEXT(t *testing.T) {
	t.Setenv("PATHEXT", ".CMD;.EXE")
	dir := t.TempDir()
	exe := file(t, filepath.Join(dir, "node.exe"), "dummy")
	cmd := file(t, filepath.Join(dir, "node.cmd"), "dummy")
	s := Inspect(dir, dir, false, true)
	if tool := s.Tools["node"]; len(tool.Hits) != 1 || tool.Hits[0].Path != cmd {
		t.Errorf("want selected launcher %s instead of %s, got %+v", cmd, exe, tool)
	}
}

func TestInvalidPATHEXTLeavesLookupUnresolved(t *testing.T) {
	t.Setenv("PATHEXT", ".EXE;../untrusted")
	dir := t.TempDir()
	s := Inspect(dir, dir, true, false)
	if !s.Partial {
		t.Error("malformed host configuration was treated as complete")
	}
}
