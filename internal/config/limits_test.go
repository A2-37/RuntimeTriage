package config

import (
	"strings"
	"testing"
)

func TestBoundMatrixFanout(t *testing.T) {
	data := "jobs:\n  tests:\n    strategy:\n      matrix:\n        versions: [" + strings.Repeat("22, ", 129) + "20]\n    steps:\n      - uses: actions/setup-node@v4\n        with:\n          node-version: ${{ matrix.versions }}"
	got := Workflow([]byte(data))
	if len(got) != 1 || !got[0].Unresolved {
		t.Fatal("oversized matrix was expanded")
	}
}
func TestTOMLQuotedAndMalformed(t *testing.T) {
	var c Config
	c.Add("pyproject.toml", []byte("[project]\nrequires-python = '>=3.11'\nclassifiers = [\n  'one',\n  'two',\n]\n"))
	if len(c.Declarations) != 1 || len(c.Issues) != 0 {
		t.Fatal(c)
	}
	for _, bad := range []string{"[project]\nrequires-python = ", "[project]\nrequires-python = '>=3.9'\nrequires-python = '<3.8'", "[project]\ndescription = \"\"\"[project]\nrequires-python = '>=3'", "[project]\nrequires-python = '>=3.10'\na = ["} {
		var x Config
		x.Add("pyproject.toml", []byte(bad))
		if len(x.Declarations) != 0 || len(x.Issues) != 1 {
			t.Fatal(x)
		}
	}
}
