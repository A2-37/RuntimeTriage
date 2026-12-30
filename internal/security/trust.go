package security

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

func workspace(project string) string {
	base := project
	for p := project; ; p = filepath.Dir(p) {
		if _, err := os.Lstat(filepath.Join(p, ".git")); err == nil {
			base = p
		}
		if p == filepath.Dir(p) {
			return base
		}
	}
}

var pythonName = regexp.MustCompile(`^python(?:3(?:\.[0-9]{1,2})?)?(?:\.exe)?$`)

// Trust the host's standard installation locations, never arbitrary PATH folders.
func trusted(tool, real string) bool {
	name := strings.ToLower(filepath.Base(real))
	if tool == "python" || tool == "python3" {
		if !pythonName.MatchString(name) {
			return false
		}
	} else if name != tool && name != tool+".exe" {
		return false
	}
	dir := filepath.Dir(real)
	if runtime.GOOS == "windows" {
		for _, key := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
			base := os.Getenv(key)
			if !LocalPath(base) || !inside(base, real) {
				continue
			}
			rel, err := filepath.Rel(base, dir)
			if err != nil {
				continue
			}
			rel = strings.ToLower(rel)
			if rel == "nodejs" || rel == "bun" || strings.HasPrefix(rel, "python") && !strings.ContainsRune(rel, filepath.Separator) {
				return true
			}
		}
		return false
	}
	if dir == "/usr/bin" || dir == "/usr/local/bin" || dir == "/bin" {
		return true
	}
	if runtime.GOOS == "darwin" {
		return strings.HasSuffix(dir, "/bin") && (inside("/opt/homebrew/Cellar", real) || inside("/usr/local/Cellar", real) || inside("/Library/Frameworks/Python.framework/Versions", real))
	}
	return false
}
