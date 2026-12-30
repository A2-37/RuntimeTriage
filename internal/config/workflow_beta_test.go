package config

import (
	"strings"
	"testing"
)

func TestWorkflowEnvResolution(t *testing.T) {
	const header = "env:\n  NODE_VERSION: '18.x'\njobs:\n  tests:\n"
	const setup = "      - uses: actions/setup-node@v6\n"
	const input = "        with:\n          node-version: ${{ env.NODE_VERSION }}\n"
	const checkout = "      - uses: actions/checkout@v7\n"
	for _, tc := range []struct{ job, prior, step, want string }{
		{"", checkout, "", "18.x"},
		{"    env:\n      NODE_VERSION: 20\n", "", "", "20"},
		{"    env:\n      NODE_VERSION: 20\n", "", "        env:\n          NODE_VERSION: '22'\n", "22"},
		{"    env:\n      NODE_VERSION: ${{ inputs.node }}\n", "", "", ""},
		{"    env: ${{ inputs.settings }}\n", "", "", ""},
		{"", "      - run: echo anything\n", "", ""},
		{"", "      - uses: org/action@main\n", "", ""},
		{"", "", "        env:\n          NODE_VERSION: secret-value\n", ""},
		{"", "", "        env:\n          NODE_VERSION: 3.10\n", ""},
		{"", "", "        if: ${{ inputs.skip }}\n", ""},
	} {
		got := Workflow([]byte(header + tc.job + "    steps:\n" + tc.prior + setup + tc.step + input))
		if len(got) != 1 || strings.Join(got[0].Versions, ",") != tc.want || got[0].Unresolved != (tc.want == "") {
			t.Errorf("want %q got %#v", tc.want, got)
		}
	}
}
func TestMissingVersionReasons(t *testing.T) {
	for _, tc := range []struct{ input, reason string }{
		{"node-version: 'lts/*'", "alias"}, {"cache: npm", "no version"}, {"node-version: ${{ inputs.secret }}", "expression"},
		{"node-version-file: ../../private", "version file"}, {"node-version: ${{ matrix.node }}", "matrix"},
	} {
		s := "jobs:\n  build:\n    steps:\n      - uses: actions/setup-node@v6\n        with:\n          " + tc.input
		rt := Workflow([]byte(s))
		if len(rt) != 1 || !rt[0].Unresolved || !strings.Contains(rt[0].Reason, tc.reason) {
			t.Errorf("unresolved expected %s", tc.reason)
		}
	}
}
