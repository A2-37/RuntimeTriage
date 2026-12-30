package engine

import (
	"github.com/CristianFPS101/RuntimeTriage/internal/rules"
	"strings"
	"testing"
)

func TestNodeFileScope(t *testing.T) {
	for _, tc := range []struct {
		mode  string
		state rules.State
	}{
		{"mismatch", rules.Error}, {"match", rules.Pass}, {"nested-only", rules.Unknown}, {"ambiguous", rules.Unknown}, {"pin-only", rules.Skipped}, {"invalid", rules.Unknown},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			d := t.TempDir()
			t.Setenv("PATH", d)
			root := ""
			if tc.mode == "nested-only" {
				root = "child/"
			}
			pin := "22"
			if tc.mode == "mismatch" {
				pin = "18"
			}
			if tc.mode == "invalid" {
				pin = "lts/*"
			}
			write(t, d, root+".nvmrc", pin)
			if tc.mode != "pin-only" {
				write(t, d, root+"package.json", `{"engines":{"node":">=20"}}`)
			}
			if tc.mode == "ambiguous" {
				write(t, d, "another/project/package.json", "{}")
			}
			write(t, d, ".github/workflows/ci.yaml", "jobs:\n  test:\n    steps:\n      - uses: actions/checkout@v6\n      - uses: actions/setup-node@v6\n        with:\n          node-version-file: .nvmrc")
			r := scanFixture(t, d)
			has(t, r, "CI001", tc.state)
			for _, f := range r.Findings {
				if f.ID == "CI001" && !strings.Contains(f.Source, ".nvmrc") {
					t.Fatal(f.Source)
				}
			}
		})
	}
}
func TestUnknownCICauses(t *testing.T) {
	for _, tc := range []struct{ body, reason string }{
		{"jobs: {bad: {}}", "unsupported workflow structure"},
		{"jobs:\n  a:\n    uses: owner/project/.github/workflows/private.yml@main", "reusable workflow call"},
		{"jobs:\n  a:\n    if: false\n    steps:\n      - uses: actions/setup-node@v5", "conditional job or setup step"},
		{"jobs:\n  a:\n    steps:\n      - uses: actions/setup-node@v5\n        with:\n          node-version: lts/*", "moving runtime alias"},
	} {
		d := t.TempDir()
		t.Setenv("PATH", d)
		write(t, d, ".github/workflows/ci.yml", tc.body)
		r := scanFixture(t, d)
		has(t, r, "CI001", rules.Unknown)
		for _, f := range r.Findings {
			if f.ID == "CI001" && !strings.Contains(f.Evidence, tc.reason) {
				t.Errorf("want %q, got %q", tc.reason, f.Evidence)
			}
		}
	}
}
