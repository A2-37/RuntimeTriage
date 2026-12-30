package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSourceDigest(t *testing.T) {
	d := t.TempDir()
	for _, path := range []string{"go.mod", "cmd/runtimetriage/main.go", "internal/doc.go", "tools/release/main.go"} {
		p := filepath.Join(d, path)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("source"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	digest := func() string {
		t.Helper()
		s, err := sourceDigest(d)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	before := digest()
	if len(before) != 64 || strings.Contains(before, d) {
		t.Fatal("invalid source identifier")
	}
	if err := os.WriteFile(filepath.Join(d, "internal/doc_test.go"), []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	if digest() != before {
		t.Fatal("test-only edit changed build inputs")
	}
	if err := os.WriteFile(filepath.Join(d, "cmd/runtimetriage/main.go"), []byte("new source"), 0600); err != nil {
		t.Fatal(err)
	}
	if digest() == before {
		t.Fatal("source edit missed")
	}
	if _, err := sourceDigest(t.TempDir()); err == nil {
		t.Fatal("missing build inputs accepted")
	}
}
func TestRejectForeignBuild(t *testing.T) {
	if _, err := buildRecord(t.TempDir(), "0.1.0-beta.1", "source"); err == nil {
		t.Fatal("missing binary accepted")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, targets[0].filename("0.1.0-beta.1")), testHeader(targets[0]), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := buildRecord(dir, "0.1.0-beta.1", "source"); err == nil {
		t.Fatal("missing Go build information accepted")
	}
}
