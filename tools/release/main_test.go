package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReleaseVerification(t *testing.T) {
	out := t.TempDir()
	for _, target := range targets {
		path := filepath.Join(out, target.filename("0.1.0-beta.1"))
		if err := os.WriteFile(path, testHeader(target), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(out, "PROVENANCE.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	sum, err := manifest(out, "0.1.0-beta.1")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(sum, "\n") != 7 || !strings.Contains(sum, "  runtimetriage_0.1.0-beta.1_windows_arm64.exe\n") {
		t.Fatalf("invalid checksum manifest %q", sum)
	}
	writeManifest := func(s string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(out, "SHA256SUMS"), []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	writeManifest(sum)
	if err := verifyManifest(out, "0.1.0-beta.1"); err != nil {
		t.Fatal(err)
	}
	if err := verify(out, "0.1.0-beta.1"); err == nil {
		t.Fatal("synthetic headers passed full release verification")
	}
	if err := os.WriteFile(filepath.Join(out, "PROVENANCE.json"), []byte("altered"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := verifyManifest(out, "0.1.0-beta.1"); err == nil {
		t.Fatal("provenance tampering accepted")
	}
	if err := os.WriteFile(filepath.Join(out, "PROVENANCE.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	writeManifest(sum + "../outside\n")
	if err := verify(out, "0.1.0-beta.1"); err == nil {
		t.Fatal("unexpected manifest entry accepted")
	}
	writeManifest(sum)
	path := filepath.Join(out, targets[0].filename("0.1.0-beta.1"))
	b := append(testHeader(targets[0]), 1)
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	if err := verify(out, "0.1.0-beta.1"); err == nil {
		t.Fatal("checksum mismatch accepted")
	}
	if err := os.WriteFile(path, testHeader(targets[1]), 0600); err != nil {
		t.Fatal(err)
	}
	if err := verify(out, "0.1.0-beta.1"); err == nil || !strings.Contains(err.Error(), "architecture") {
		t.Fatalf("expected architecture failure, got %v", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := verify(out, "0.1.0-beta.1"); err == nil {
		t.Fatal("missing binary accepted")
	}
}

func TestOutputDirectoryPreserved(t *testing.T) {
	out := t.TempDir()
	sentinel := filepath.Join(out, "keep")
	if err := os.WriteFile(sentinel, []byte("content"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := build(out, "0.1.0-beta.1"); err == nil {
		t.Fatal("existing output directory accepted")
	}
	b, err := os.ReadFile(sentinel)
	if err != nil || string(b) != "content" {
		t.Fatalf("existing bytes changed %q %v", b, err)
	}
}

func testHeader(tgt target) []byte {
	order := binary.LittleEndian
	pick := func(amd64, arm64 uint32) uint32 {
		if tgt.arch == "amd64" {
			return amd64
		}
		return arm64
	}
	switch tgt.os {
	case "darwin":
		b := make([]byte, 32)
		order.PutUint32(b[0:], 0xfeedfacf)
		order.PutUint32(b[4:], pick(0x1000007, 0x100000c))
		order.PutUint32(b[12:], 2)
		return b
	case "linux":
		b := make([]byte, 64)
		copy(b, "\x7fELF\x02\x01\x01")
		order.PutUint16(b[16:], 2)
		order.PutUint16(b[18:], uint16(pick(0x3e, 0xb7)))
		order.PutUint32(b[20:], 1)
		order.PutUint16(b[52:], 64)
		return b
	case "windows":
		b := make([]byte, 64+24+112)
		copy(b, "MZ")
		order.PutUint32(b[60:], 64)
		copy(b[64:], "PE\x00\x00")
		order.PutUint16(b[68:], uint16(pick(0x8664, 0xaa64)))
		order.PutUint16(b[84:], 112)
		order.PutUint16(b[86:], 2)
		order.PutUint16(b[88:], 0x20b)
		return b
	default:
		panic("unsupported test target")
	}
}
