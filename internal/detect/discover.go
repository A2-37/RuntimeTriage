// Package detect discovers project markers without reading their contents.
package detect

import (
	"errors"
	"io"
	"os"
	"path"
	"sort"
	"strings"
)

const (
	maxDepth            = 12
	maxDirectories      = 512
	maxDirectoryEntries = 2048
	maxTotalEntries     = 20000
	maxProjects         = 128
	maxWorkflows        = 64
)

// Project describes one directory that owns recognized configuration files.
// Dir is slash-separated and relative to the scan root. Files are relative to Dir.
type Project struct {
	Dir                      string
	Files                    []string
	Python, Node, TypeScript bool
}

// Discovery includes rooted workflow paths and whether scanning was curtailed.
type Discovery struct {
	Projects   []Project
	Workflows  []string
	Incomplete bool
}

// Discover scans the provided root without following links into child directories.
func Discover(root *os.Root) Discovery {
	scan := scanner{}
	scan.findWorkflows(root)
	scan.walk(root, ".", 0)
	sort.Slice(scan.Projects, func(i, j int) bool { return scan.Projects[i].Dir < scan.Projects[j].Dir })
	return scan.Discovery
}

type scanner struct {
	Discovery
	directories int
	entries     int
}

func (s *scanner) list(root *os.Root) []os.DirEntry {
	file, err := root.Open(".")
	if err != nil {
		s.Incomplete = true
		return nil
	}
	defer file.Close()
	limit := min(maxDirectoryEntries, maxTotalEntries-s.entries)
	entries, err := file.ReadDir(limit + 1)
	s.entries += min(limit, len(entries))
	if (err != nil && !errors.Is(err, io.EOF)) || len(entries) > limit {
		// Process whole listings so filesystem iteration order cannot change which files are used.
		s.Incomplete = true
		return nil
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	return entries
}

func (s *scanner) walk(root *os.Root, dir string, depth int) {
	s.directories++
	entries := s.list(root)
	project := Project{Dir: dir}
	hasEnvDeclaration := false
	for _, entry := range entries {
		name := entry.Name()
		switch {
		case entry.IsDir() && (name == ".venv" || name == "venv"):
			if s.hasVenvConfig(root, name) {
				project.Python = true
				project.Files = append(project.Files, path.Join(name, "pyvenv.cfg"))
			}
		case entry.Type().IsRegular():
			switch name {
			case "pyproject.toml", "requirements.txt", ".python-version", "uv.lock", "poetry.lock", "pyvenv.cfg":
				project.Python = true
			case "package.json", "npm-shrinkwrap.json", "package-lock.json", "pnpm-lock.yaml", "yarn.lock", "bun.lock", "bun.lockb", ".nvmrc", ".node-version":
				project.Node = true
			case "tsconfig.json":
				project.TypeScript = true
				project.Node = true
			case ".env.example", ".env.required":
				hasEnvDeclaration = true
			case ".env":
			default:
				continue
			}
			project.Files = append(project.Files, name)
		}
	}
	if project.Python || project.Node || hasEnvDeclaration {
		sort.Strings(project.Files)
		s.Projects = append(s.Projects, project)
	}
	for _, entry := range entries {
		if !entry.IsDir() || excluded(entry.Name()) {
			continue
		}
		if depth == maxDepth || s.directories == maxDirectories || s.entries == maxTotalEntries || len(s.Projects) == maxProjects {
			s.Incomplete = true
			break
		}
		child := s.openChild(root, entry.Name())
		if child == nil {
			s.Incomplete = true
			continue
		}
		s.walk(child, path.Join(dir, entry.Name()), depth+1)
		child.Close()
	}
}

func excluded(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}
	switch strings.ToLower(name) {
	case "node_modules", "bower_components", "vendor", "venv", "site-packages", "__pycache__", "build", "dist", "out", "coverage", "target":
		return true
	}
	return false
}

func (s *scanner) openChild(root *os.Root, name string) *os.Root {
	info, err := root.Lstat(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		s.Incomplete = true
		return nil
	}
	if !info.IsDir() {
		return nil
	}
	child, err := root.OpenRoot(name)
	if err != nil {
		s.Incomplete = true
		return nil
	}
	opened, err := child.Stat(".")
	if err != nil || !os.SameFile(info, opened) {
		child.Close()
		s.Incomplete = true
		return nil
	}
	return child
}

func (s *scanner) hasVenvConfig(root *os.Root, dir string) bool {
	venv := s.openChild(root, dir)
	if venv == nil {
		return false
	}
	defer venv.Close()
	info, err := venv.Lstat("pyvenv.cfg")
	if err != nil {
		s.Incomplete = s.Incomplete || !errors.Is(err, os.ErrNotExist)
		return false
	}
	return info.Mode().IsRegular()
}

func (s *scanner) findWorkflows(root *os.Root) {
	github := s.openChild(root, ".github")
	if github == nil {
		return
	}
	defer github.Close()
	workflows := s.openChild(github, "workflows")
	if workflows == nil {
		return
	}
	defer workflows.Close()
	for _, entry := range s.list(workflows) {
		ext := path.Ext(entry.Name())
		if !entry.Type().IsRegular() || (ext != ".yml" && ext != ".yaml") {
			continue
		}
		if len(s.Workflows) == maxWorkflows {
			s.Incomplete = true
			break
		}
		s.Workflows = append(s.Workflows, path.Join(".github/workflows", entry.Name()))
	}
}
