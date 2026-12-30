package config

import "testing"

func TestWorkflowDecimalVersionAmbiguity(t *testing.T) {
	for _, tc := range []struct {
		raw        string
		unresolved bool
	}{
		{"3.10", true}, {"'3.10'", false}, {"3.12", false}, {"3.10.0", false}, {"'[broken]'", true}, {"'*'", false},
	} {
		data := "jobs:\n  test:\n    steps:\n      - uses: actions/setup-python@v6\n        with:\n          python-version: " + tc.raw
		got := Workflow([]byte(data))
		if len(got) != 1 || got[0].Unresolved != tc.unresolved {
			t.Errorf("%s: %+v", tc.raw, got)
		}
	}
}

func TestWorkflowStaticMatrixIndex(t *testing.T) {
	for _, tc := range []struct {
		versions, expression string
		unresolved           bool
	}{
		{"['3.10', '3.11']", "matrix['py']", false},
		{"[3.10, '3.11']", "matrix['py']", true},
		{"['3.10', '3.11']", "matrix[vars.PY]", true},
	} {
		data := "jobs:\n  test:\n    strategy:\n      matrix:\n        py: " + tc.versions + "\n    steps:\n      - uses: actions/setup-python@v6\n        with:\n          python-version: ${{ " + tc.expression + " }}"
		got := Workflow([]byte(data))
		if len(got) != 1 || got[0].Unresolved != tc.unresolved || !tc.unresolved && len(got[0].Versions) != 2 {
			t.Errorf("%s: %+v", tc.expression, got)
		}
	}
}
