// Package security owns file and process boundaries for untrusted scans.
package security

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Read accepts only small regular files reached without following links.
// os.Root also enforces containment if an entry changes during inspection.
func Read(root *os.Root, name string, limit int64) ([]byte, bool) {
	if !filepath.IsLocal(name) || limit < 0 {
		return nil, false
	}
	name = filepath.Clean(name)
	var original os.FileInfo
	for p := name; p != "."; p = filepath.Dir(p) {
		info, err := root.Lstat(p)
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			return nil, false
		}
		if p == name && (!info.Mode().IsRegular() || info.Size() > limit) {
			return nil, false
		}
		if p == name {
			original = info
		}
	}
	if name == "." {
		return nil, false
	}
	f, err := root.OpenFile(name, os.O_RDONLY|nonblock, 0)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || !os.SameFile(original, st) {
		return nil, false
	}
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	return b, err == nil && int64(len(b)) <= limit
}

func inside(base, path string) bool {
	rel, err := filepath.Rel(base, path)
	return err == nil && filepath.IsLocal(rel)
}

// LocalPath excludes relative paths and Windows UNC/device spellings.
func LocalPath(path string) bool {
	return filepath.IsAbs(path) && (runtime.GOOS != "windows" || len(filepath.VolumeName(path)) == 2)
}

func Eligible(path, project string) bool {
	if !LocalPath(path) || !LocalPath(project) || inside(project, path) {
		return false
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil || !LocalPath(real) {
		return false
	}
	base, err := filepath.EvalSymlinks(project)
	if err != nil || inside(base, real) {
		return false
	}
	// Compare directory identities too, including case aliases on macOS.
	root, err := os.Stat(base)
	if err != nil {
		return false
	}
	for p := filepath.Dir(real); ; p = filepath.Dir(p) {
		info, err := os.Stat(p)
		if err != nil || os.SameFile(info, root) {
			return false
		}
		if filepath.Dir(p) == p {
			break
		}
	}
	info, err := os.Stat(real)
	if err != nil || !info.Mode().IsRegular() || info.Mode()&(os.ModeSetuid|os.ModeSetgid) != 0 {
		return false
	}
	f, err := os.Open(real)
	if err != nil {
		return false
	}
	defer f.Close()
	var b [4]byte
	if _, err = io.ReadFull(f, b[:]); err != nil {
		return false
	}
	switch runtime.GOOS {
	case "windows":
		return strings.EqualFold(filepath.Ext(real), ".exe") && string(b[:2]) == "MZ"
	case "linux":
		return string(b[:]) == "\x7fELF"
	case "darwin":
		return string(b[:]) == "\xcf\xfa\xed\xfe" || string(b[:]) == "\xca\xfe\xba\xbe" || string(b[:]) == "\xca\xfe\xba\xbf"
	}
	return false
}

// Version uses only fixed arguments. Never invoke a shell or run a script.
func Version(tool, path, project string) (string, bool) {
	args := []string{"--version"}
	switch tool {
	case "python", "python3":
		args = []string{"-I", "-S", "-B", "--version"}
	case "node", "bun":
	default:
		return "", false
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil || !trusted(tool, real) || inside(project, path) || !Eligible(real, workspace(project)) {
		return "", false
	}
	return run(real, args, 2*time.Second)
}

type output struct {
	data     bytes.Buffer
	overflow bool
}

func (o *output) Write(p []byte) (int, error) {
	if o.data.Len()+len(p) > 512 {
		o.overflow = true
		return 0, io.ErrShortBuffer
	}
	return o.data.Write(p)
}

func run(path string, args []string, timeout time.Duration) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = "/"
	cmd.Env = []string{"LANG=C", "LC_ALL=C"}
	if runtime.GOOS == "windows" {
		cmd.Dir = os.Getenv("SystemRoot")
		if !LocalPath(cmd.Dir) {
			return "", false
		}
	}
	var buf output
	cmd.Stdout = &buf
	cmd.WaitDelay = 200 * time.Millisecond
	if err := cmd.Run(); err != nil || buf.overflow {
		return "", false
	}
	return strings.TrimSpace(buf.data.String()), true
}
