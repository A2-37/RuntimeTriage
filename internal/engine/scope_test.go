package engine

import (
	"encoding/json"
	"github.com/CristianFPS101/RuntimeTriage/internal/rules"
	"strings"
	"testing"
)

func TestSkipUnneededDotenv(t *testing.T) {
	d := t.TempDir()
	t.Setenv("PATH", d)
	write(t, d, "package.json", "{}")
	write(t, d, ".env.example", "OPTIONAL_KEY=\n")
	write(t, d, ".env", strings.Repeat("x", maxFile+1))
	r := scanFixture(t, d)
	has(t, r, "CFG001", rules.Pass)
	has(t, r, "SCAN001", rules.Pass)
	for _, f := range r.Findings {
		if f.ID == "ENV001" {
			t.Fatal("ordinary examples must stay optional")
		}
	}
	write(t, d, ".env.required", "NEEDED\n")
	r = scanFixture(t, d)
	has(t, r, "CFG001", rules.Unknown)
	has(t, r, "ENV001", rules.Unknown)
}

func TestScopeLabels(t *testing.T) {
	d := t.TempDir()
	t.Setenv("PATH", d)
	write(t, d, "requirements.txt", "")
	write(t, d, "tsconfig.json", "{}")
	write(t, d, "secret-name/package.json", "{}")
	write(t, d, "zzz/.env.required", "KEY_NAME")
	r := scanFixture(t, d)
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Scopes []struct {
			Source string
			Types  []string
		}
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Scopes) != 3 || got.Scopes[0].Source != "root" || strings.Join(got.Scopes[0].Types, ",") != "Python,TypeScript" || got.Scopes[1].Source != "project #2" || got.Scopes[1].Types[0] != "JavaScript" || got.Scopes[2].Types[0] != "Environment" || strings.Contains(string(data), "secret-name") {
		t.Fatalf("missing or unsafe scope labels %+v", got)
	}
}
