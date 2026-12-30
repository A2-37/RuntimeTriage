package detect

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestDiscoverWindowsJunction(t *testing.T) {
	dir := fixture(t, "package.json")
	target := fixture(t, "pyvenv.cfg", "workflows/outside.yml")
	powershell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	if _, err := os.Stat(powershell); os.IsNotExist(err) {
		t.Skip("Windows PowerShell unavailable for creating a test junction")
	}
	for _, name := range []string{"external", ".venv", ".github"} {
		junction := filepath.Join(dir, name)
		command := exec.Command(powershell, "-NoProfile", "-NonInteractive", "-Command",
			"New-Item -ItemType Junction -Path $env:RUNTIMETRIAGE_TEST_JUNCTION -Target $env:RUNTIMETRIAGE_TEST_TARGET -ErrorAction Stop | Out-Null")
		command.Env = append(os.Environ(), "RUNTIMETRIAGE_TEST_JUNCTION="+junction, "RUNTIMETRIAGE_TEST_TARGET="+target)
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("create test junction: %v\n%s", err, output)
		}
		t.Cleanup(func() { os.Remove(junction) })
	}
	got := Discover(openDirectory(t, dir))
	if got.Incomplete || len(got.Workflows) != 0 || len(got.Projects) != 1 ||
		got.Projects[0].Dir != "." || got.Projects[0].Python {
		t.Fatalf("discovery traversed a Windows junction: %#v", got)
	}
}
