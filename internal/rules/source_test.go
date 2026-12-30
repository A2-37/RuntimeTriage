package rules

import (
	"github.com/CristianFPS101/RuntimeTriage/internal/config"
	"github.com/CristianFPS101/RuntimeTriage/internal/probe"
	"testing"
)

func TestVersionGrammarBySource(t *testing.T) {
	for _, tc := range []struct {
		file, content, tool, id string
		state                   State
	}{
		{".python-version", ">=3.11", "python", "PY002", Unknown},
		{".nvmrc", "^22", "node", "JS002", Unknown},
		{".node-version", ">=18", "node", "JS002", Unknown},
		{"pyproject.toml", "[project]\nrequires-python = '3.11'", "python", "PY002", Unknown},
		{"uv.lock", "requires-python = '3.11'", "python", "PY002", Unknown},
		{"poetry.lock", "[metadata]\npython-versions = '^3.11'", "python", "PY002", Pass},
		{"pyproject.toml", "[tool.poetry.dependencies]\npython = '^3.11'", "python", "PY002", Pass},
	} {
		var c config.Config
		c.Add(tc.file, []byte(tc.content))
		s := probe.Snapshot{Tools: map[string]probe.Tool{"node": {Version: "22.0.0"}, "python": {Version: "3.11.2"}}}
		found := false
		for _, f := range Runtime(tc.tool, c, s) {
			if f.ID == tc.id {
				found = true
				if f.State != tc.state {
					t.Errorf("%s %s got %s wanted %s", tc.file, tc.content, f.State, tc.state)
				}
			}
		}
		if !found {
			t.Errorf("missing %s", tc.id)
		}
	}
}
