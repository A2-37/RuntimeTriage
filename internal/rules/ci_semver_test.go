package rules

import (
	"github.com/CristianFPS101/RuntimeTriage/internal/config"
	"testing"
)

func TestSetupPythonUsesSemver(t *testing.T) {
	for _, tc := range []struct {
		req, action string
		want        State
	}{
		{">=3.11", "3.11.x", Pass}, {"==3.11.*", ">3.11", Error}, {"<3.11", "3.11.x", Error}, {">=3.12", "3.11 - 3.13", Pass},
	} {
		var c config.Config
		c.Add("pyproject.toml", []byte("[project]\nrequires-python = '"+tc.req+"'"))
		rt := config.Runtime{Tool: "python", Versions: []string{tc.action}, Line: 2}
		f := CI("workflow #1", rt, &c)
		if len(f) != 1 || f[0].State != tc.want {
			t.Errorf("action %q vs %q expected %s got %s", tc.action, tc.req, tc.want, f[0].State)
		}
	}
}
