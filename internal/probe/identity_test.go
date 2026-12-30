package probe

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIdentitiesAndLinkedPackages(t *testing.T) {
	d := t.TempDir()
	path := file(t, filepath.Join(d, "bin", "pnpm.cjs"), "stub")
	if (Tool{}).MultipleExecutables() {
		t.Fatal("empty candidates")
	}
	other := file(t, filepath.Join(d, "bin", "pnpm-alt.cjs"), "stub")
	if !(Tool{Hits: []Hit{{Path: path}, {Path: other}}}).MultipleExecutables() {
		t.Fatal("distinct files")
	}
	alias := filepath.Join(d, "alias")
	if err := os.Link(path, alias); err != nil {
		t.Fatal(err)
	}
	if (Tool{Hits: []Hit{{Path: path}, {Path: alias}}}).MultipleExecutables() {
		t.Fatal("hard link counted twice")
	}
	for _, tc := range []struct{ entry, want string }{
		{`"bin/pnpm.cjs"`, "9.1.0"}, {`{"pnpm":"./bin/pnpm.cjs"}`, "9.1.0"}, {`123`, ""}, {`"../bin/pnpm.cjs"`, ""}, {`{"other":"bin/pnpm.cjs"}`, ""},
	} {
		file(t, filepath.Join(d, "package.json"), `{"name":"pnpm","version":"9.1.0","bin":`+tc.entry+`}`)
		if v := managerVersion("pnpm", path); v != tc.want {
			t.Errorf("%s got %q", tc.entry, v)
		}
	}
	if managerVersion("pnpm", filepath.Join(d, "missing")) != "" {
		t.Fatal("missing launcher")
	}
	if ActiveMarker(filepath.Join(d, "missing")) != Broken {
		t.Fatal("missing environment")
	}
	file(t, filepath.Join(d, "pyvenv.cfg"), strings.Repeat("x", 66000))
	if ActiveMarker(d) != Indeterminate {
		t.Fatal("oversized active marker")
	}
}
