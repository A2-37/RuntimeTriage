package probe

import (
	"path/filepath"
	"testing"
)

func TestActiveMarkerRejectsMalformedConfiguration(t *testing.T) {
	root := t.TempDir()
	file(t, filepath.Join(root, "pyvenv.cfg"), "include-system-site-packages = false\n")
	for _, folder := range []string{"bin", "Scripts"} {
		file(t, filepath.Join(root, folder, executable("python")), "dummy")
	}
	if got := ActiveMarker(root); got != Broken {
		t.Errorf("missing home was classified %d", got)
	}
}

func TestUnrelatedManagerManifest(t *testing.T) {
	root := t.TempDir()
	manager := file(t, filepath.Join(root, executable("npm")), "unrelated executable")
	file(t, filepath.Join(root, "node_modules", "npm", "package.json"), `{"name":"npm","version":"10.8.2"}`)
	if got := managerVersion("npm", manager); got != "" {
		t.Errorf("accepted unrelated manifest version %q", got)
	}
}
