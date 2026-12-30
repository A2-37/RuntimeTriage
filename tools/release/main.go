// Command release builds and verifies RuntimeTriage release binaries.
package main

import (
	"bytes"
	"crypto/sha256"
	"debug/elf"
	"debug/macho"
	"debug/pe"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

const defaultVersion = "0.1.0-beta.2"

var releaseVersion = regexp.MustCompile(`^[0-9]{1,9}\.[0-9]{1,9}\.[0-9]{1,9}(-beta\.[1-9][0-9]{0,8})?$`)

type target struct {
	os, arch string
	machine  uint32
}

var targets = []target{
	{"darwin", "amd64", uint32(macho.CpuAmd64)},
	{"darwin", "arm64", uint32(macho.CpuArm64)},
	{"linux", "amd64", uint32(elf.EM_X86_64)},
	{"linux", "arm64", uint32(elf.EM_AARCH64)},
	{"windows", "amd64", pe.IMAGE_FILE_MACHINE_AMD64},
	{"windows", "arm64", pe.IMAGE_FILE_MACHINE_ARM64},
}

func (t target) filename(version string) string {
	name := fmt.Sprintf("runtimetriage_%s_%s_%s", version, t.os, t.arch)
	if t.os == "windows" {
		name += ".exe"
	}
	return name
}

func main() {
	out := flag.String("out", "dist", "artifact directory")
	version := flag.String("version", defaultVersion, "release version with optional -beta.N suffix")
	verifyOnly := flag.Bool("verify", false, "verify existing artifacts without building")
	flag.Parse()
	if flag.NArg() != 0 || !releaseVersion.MatchString(*version) {
		fmt.Fprintln(os.Stderr, "expected flags only and a release version such as "+defaultVersion)
		os.Exit(2)
	}
	action := build
	if *verifyOnly {
		action = verify
	}
	if err := action(*out, *version); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Verified %d release artifacts in %s\n", len(targets), *out)
}

func build(out, version string) error {
	out, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(out); !errors.Is(err, os.ErrNotExist) {
		if err != nil {
			return err
		}
		return fmt.Errorf("output directory already exists: %s", out)
	}
	stage, err := os.MkdirTemp(filepath.Dir(out), ".runtimetriage-release-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	source, err := sourceDigest(".")
	if err != nil {
		return err
	}
	for _, t := range targets {
		name := t.filename(version)
		fmt.Println("Building", name)
		cmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-mod=readonly",
			"-ldflags=-X main.version="+version, "-o", filepath.Join(stage, name), "./cmd/runtimetriage")
		cmd.Env = append(os.Environ(), "GOOS="+t.os, "GOARCH="+t.arch, "CGO_ENABLED=0",
			"GOFLAGS=", "GOEXPERIMENT=", "GOAMD64=v1", "GOARM64=v8.0", "GOTOOLCHAIN=local", "GOENV=off", "GOWORK=off")
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("build %s: %w", name, err)
		}
	}
	record, err := buildRecord(stage, version, source)
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(stage, "PROVENANCE.json"), record, 0644); err != nil {
		return err
	}
	sum, err := manifest(stage, version)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(stage, "SHA256SUMS"), []byte(sum), 0644); err != nil {
		return err
	}
	if err := verify(stage, version); err != nil {
		return err
	}
	return os.Rename(stage, out)
}

func verify(out, version string) error {
	if err := verifyManifest(out, version); err != nil {
		return err
	}
	source, err := sourceDigest(".")
	if err != nil {
		return err
	}
	want, err := buildRecord(out, version, source)
	if err != nil {
		return err
	}
	got, err := os.ReadFile(filepath.Join(out, "PROVENANCE.json"))
	if err != nil {
		return err
	}
	if !bytes.Equal(got, want) {
		return errors.New("provenance does not match build settings or local sources")
	}
	return nil
}

func verifyManifest(out, version string) error {
	for _, name := range []string{"SHA256SUMS", "PROVENANCE.json"} {
		info, err := os.Lstat(filepath.Join(out, name))
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() > 8192 {
			return fmt.Errorf("invalid %s", name)
		}
	}
	f, err := os.Open(filepath.Join(out, "SHA256SUMS"))
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 8192))
	if err != nil {
		return err
	}
	sum, err := manifest(out, version)
	if err != nil {
		return err
	}
	if string(data) != sum {
		return errors.New("SHA256SUMS does not match the expected artifact names and digests")
	}
	return nil
}

func manifest(out, version string) (string, error) {
	var sum strings.Builder
	for _, t := range targets {
		name := t.filename(version)
		path := filepath.Join(out, name)
		digest, err := t.digest(path)
		if err != nil {
			return "", fmt.Errorf("%s: %w", name, err)
		}
		fmt.Fprintf(&sum, "%x  %s\n", digest, name)
	}
	record, err := os.ReadFile(filepath.Join(out, "PROVENANCE.json"))
	if err != nil {
		return "", err
	}
	fmt.Fprintf(&sum, "%x  PROVENANCE.json\n", sha256.Sum256(record))
	return sum.String(), nil
}

func (t target) digest(path string) ([]byte, error) {
	st, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, errors.New("expected a regular binary file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	machine, err := t.readMachine(f)
	if err != nil {
		return nil, err
	}
	if machine != t.machine {
		return nil, fmt.Errorf("binary architecture does not match %s/%s", t.os, t.arch)
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return nil, err
	}
	return h.Sum(nil), nil
}

func (t target) readMachine(r io.ReaderAt) (uint32, error) {
	switch t.os {
	case "darwin":
		f, err := macho.NewFile(r)
		if err != nil {
			return 0, err
		}
		if f.Type != macho.TypeExec || f.Magic != macho.Magic64 {
			return 0, errors.New("expected a 64-bit Mach-O executable")
		}
		return uint32(f.Cpu), nil
	case "linux":
		f, err := elf.NewFile(r)
		if err != nil {
			return 0, err
		}
		if f.Class != elf.ELFCLASS64 || (f.Type != elf.ET_EXEC && f.Type != elf.ET_DYN) {
			return 0, errors.New("expected a 64-bit ELF executable")
		}
		return uint32(f.Machine), nil
	case "windows":
		f, err := pe.NewFile(r)
		if err != nil {
			return 0, err
		}
		if _, ok := f.OptionalHeader.(*pe.OptionalHeader64); !ok ||
			f.Characteristics&pe.IMAGE_FILE_EXECUTABLE_IMAGE == 0 ||
			f.Characteristics&pe.IMAGE_FILE_DLL != 0 {
			return 0, errors.New("expected a 64-bit PE executable")
		}
		return uint32(f.Machine), nil
	}
	return 0, errors.New("unknown release platform")
}
