package engine

import (
	"github.com/CristianFPS101/RuntimeTriage/internal/rules"
	"strings"
	"testing"
)

func TestVersionFileBoundary(t *testing.T) {
	for _, tc := range []struct {
		file, pin, checkout string
		state               rules.State
	}{
		{".python-version", "3.12", "", rules.Pass}, {"./.python-version", "3.10", "", rules.Error},
		{".python-version", "", "", rules.Unknown}, {"other/.python-version", "3.12", "", rules.Unknown},
		{".python-version", "lts/*", "", rules.Unknown}, {".python-version", "3.12", "        with:\n          ref: other\n", rules.Unknown},
		{".python-version", "3.12", "      - run: echo changed\n", rules.Unknown},
	} {
		d := t.TempDir()
		t.Setenv("PATH", d)
		write(t, d, "pyproject.toml", "[project]\nrequires-python = '>=3.11'")
		if tc.pin != "" {
			write(t, d, ".python-version", tc.pin)
		}
		write(t, d, ".github/workflows/run.yml", "jobs:\n  test:\n    steps:\n      - uses: actions/checkout@v6\n"+tc.checkout+"      - uses: actions/setup-python@v6\n        with:\n          python-version-file: "+tc.file+"\n")
		r := scanFixture(t, d)
		has(t, r, "CI001", tc.state)
	}
}
func TestCIEnvironmentEvidence(t *testing.T) {
	d := t.TempDir()
	t.Setenv("PATH", d)
	write(t, d, "package.json", `{"engines":{"node":">=22"}}`)
	write(t, d, ".github/workflows/run.yml", "env:\n  PRIVATE_KEY: '18.22.333'\njobs:\n  test:\n    steps:\n      - uses: actions/setup-node@v6\n        with:\n          node-version: ${{ env.PRIVATE_KEY }}\n")
	r := scanFixture(t, d)
	has(t, r, "CI001", rules.Error)
	for _, f := range r.Findings {
		if strings.Contains(f.Evidence, "PRIVATE_KEY") || strings.Contains(f.Evidence, "18.22.333") {
			t.Fatal("raw environment disclosure")
		}
	}
}
