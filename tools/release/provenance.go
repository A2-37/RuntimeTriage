package main

import (
	"crypto/sha256"
	"debug/buildinfo"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Hash the same source set on every target, including platform-specific files.
func sourceDigest(root string) (string, error) {
	h := sha256.New()
	tree := os.DirFS(root)
	for _, base := range []string{"go.mod", "cmd/runtimetriage", "internal", "tools/release"} {
		err := fs.WalkDir(tree, base, func(name string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || name != "go.mod" && (!strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go")) {
				return nil
			}
			if !entry.Type().IsRegular() {
				return fmt.Errorf("unexpected source type for %s", name)
			}
			b, err := fs.ReadFile(tree, name)
			if err != nil {
				return err
			}
			fmt.Fprintf(h, "%x  %s\n", sha256.Sum256(b), name)
			return nil
		})
		if err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

type provenance struct {
	Version  string   `json:"version"`
	Go       string   `json:"go"`
	Source   string   `json:"source_sha256"`
	Settings []string `json:"settings"`
	Targets  []string `json:"targets"`
}

func buildRecord(out, version, source string) ([]byte, error) {
	record := provenance{Version: version, Source: source, Settings: []string{"-trimpath", "-buildvcs=false", "-mod=readonly", "CGO_ENABLED=0", "GOAMD64=v1", "GOARM64=v8.0"}}
	for _, t := range targets {
		name := t.filename(version)
		info, err := buildinfo.ReadFile(filepath.Join(out, name))
		if err != nil {
			return nil, err
		}
		settings := map[string]string{}
		for _, s := range info.Settings {
			settings[s.Key] = s.Value
		}
		if record.Go == "" {
			record.Go = info.GoVersion
		}
		if info.GoVersion != record.Go || info.Path != "github.com/CristianFPS101/RuntimeTriage/cmd/runtimetriage" || settings["GOOS"] != t.os || settings["GOARCH"] != t.arch || settings["CGO_ENABLED"] != "0" || settings["-trimpath"] != "true" || settings["vcs"] != "" {
			return nil, fmt.Errorf("unexpected Go build settings for %s", name)
		}
		record.Targets = append(record.Targets, name)
	}
	data, err := json.MarshalIndent(record, "", "  ")
	return append(data, '\n'), err
}
