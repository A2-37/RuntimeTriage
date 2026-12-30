package rules

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/CristianFPS101/RuntimeTriage/internal/config"
	"github.com/CristianFPS101/RuntimeTriage/internal/probe"
)

func TestDuplicatePythonIdentityInDistinctPATHDirectories(t *testing.T) {
	name := "python"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	first, second := filepath.Join(t.TempDir(), name), filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(first, []byte("dummy"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(first, second); err != nil {
		t.Skip("hard links unavailable")
	}
	path := filepath.Dir(first) + string(os.PathListSeparator) + filepath.Dir(second)
	s := probe.Inspect(t.TempDir(), path, true, false)
	fs := Runtime("python", config.Config{}, s)
	expect(t, fs, "PY003", Pass)
	expect(t, System(s), "SYS005", Warning)
}

func TestBunProjectDoesNotAssumeNodeRequirement(t *testing.T) {
	var c config.Config
	c.Add("package.json", []byte(`{"packageManager":"bun@1.3.0"}`))
	c.Add("bun.lock", nil)
	s := probe.Snapshot{Tools: map[string]probe.Tool{"bun": {Hits: []probe.Hit{{Index: 1}}}}}
	expect(t, Runtime("node", c, s), "JS001", Skipped)
	c.Add(".node-version", []byte("22"))
	expect(t, Runtime("node", c, s), "JS001", Error)
}

func TestPythonCandidatesFindUncertainSource(t *testing.T) {
	s := probe.Snapshot{Tools: map[string]probe.Tool{"python": {Uncertain: true}}}
	expect(t, Runtime("python", config.Config{}, s), "PY003", Unknown)
}

func TestPackageManagerMetadataMismatchWarns(t *testing.T) {
	var c config.Config
	c.Add("package.json", []byte(`{"packageManager":"npm@10.8.0"}`))
	s := probe.Snapshot{Tools: map[string]probe.Tool{"npm": {Hits: []probe.Hit{{Index: 1}}, Version: "9.0.0"}}}
	expect(t, Managers(c, s), "JS006", Warning)
}

func TestMalformedManagerDeclarationLeavesAvailabilityUnresolved(t *testing.T) {
	var c config.Config
	c.Add("package.json", []byte(`{"packageManager":{"npm":"10.8.0"}}`))
	expect(t, Managers(c, probe.Snapshot{}), "JS005", Unknown)
}

func TestCIWithLocalPinAndIntentionalMatrix(t *testing.T) {
	var c config.Config
	c.Add(".node-version", []byte("22"))
	rt := config.Runtime{Tool: "node", Versions: []string{"20", "22"}, Line: 7}
	expect(t, CI("workflow #1", rt, &c), "CI001", Skipped)
	c.Add("package.json", []byte(`{"engines":{"node":}}`))
	expect(t, CI("workflow #1", rt, &c), "CI001", Unknown)
}

func TestPoetryRuntimeAndCIRequirements(t *testing.T) {
	var c config.Config
	c.Add("pyproject.toml", []byte("[tool.poetry.dependencies]\npython = \"^3.11\"\n"))
	s := probe.Snapshot{Tools: map[string]probe.Tool{"python": {Hits: []probe.Hit{{Index: 1}}, Version: "3.12.0"}}}
	expect(t, Runtime("python", c, s), "PY002", Pass)
	expect(t, CI("workflow #1", config.Runtime{Tool: "python", Versions: []string{"3.12"}}, &c), "CI001", Pass)
	c.Add(".python-version", []byte("3.10"))
	expect(t, Runtime("python", c, s), "PY006", Error)
}
