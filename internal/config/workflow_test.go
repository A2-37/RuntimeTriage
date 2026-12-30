package config

import (
	"reflect"
	"strings"
	"testing"
)

func TestWorkflowLiteralVersions(t *testing.T) {
	data := "\ufeff--- # start\r\nname: Build # comment\r\njobs:\r\n  'compile':\r\n    steps:\r\n      - uses: actions/checkout@v6\r\n      - name: Setup Node\r\n        uses: 'actions/setup-node@v6'\r\n        with:\r\n          node-version: \"22.2\" # comment\r\n      - uses: actions/setup-python@v6\r\n        with:\r\n          'python-version': '>=3.12 <4'\r\n"
	want := []Runtime{
		{Tool: "node", Versions: []string{"22.2"}, Line: 10},
		{Tool: "python", Versions: []string{">=3.12 <4"}, Line: 13},
	}
	if got := Workflow([]byte(data)); !reflect.DeepEqual(got, want) {
		t.Fatalf("Workflow() = %#v, want %#v", got, want)
	}
}

func TestWorkflowScopedMatrices(t *testing.T) {
	data := "jobs:\n" +
		"  first:\n" +
		"    strategy:\n" +
		"      matrix:\n" +
		"        node-version: [20, '22', \"24.1\", 22, ] # literal list\n" +
		"        os: [ubuntu-latest, windows-latest]\n" +
		"    steps:\n" +
		"      - uses: actions/setup-node@v6\n" +
		"        with:\n" +
		"          node-version: ${{ matrix.node-version }}\n" +
		"  second:\n" +
		"    strategy:\n" +
		"      matrix:\n" +
		"        python-version:\n" +
		"        - '3.11'\n" +
		"        - \"3.13\"\n" +
		"    steps:\n" +
		"    - uses: actions/setup-python@v6\n" +
		"      with:\n" +
		"        python-version: '${{ matrix.python-version }}'\n"
	want := []Runtime{
		{Tool: "node", Versions: []string{"20", "22", "24.1"}, Line: 10},
		{Tool: "python", Versions: []string{"3.11", "3.13"}, Line: 20},
	}
	if got := Workflow([]byte(data)); !reflect.DeepEqual(got, want) {
		t.Fatalf("Workflow() = %#v, want %#v", got, want)
	}
}

func TestWorkflowIgnoresScriptContent(t *testing.T) {
	for _, body := range []string{
		"jobs: {}",
		"jobs:\n  main:\n    runs-on: ubuntu-latest",
		"jobs:\n  main:\n    steps: []",
		"jobs:\n  main:\n    steps:\n      - uses: actions/setup-node-other@v1",
		"jobs:\n  main:\n    steps:\n      - run: |\n          uses: actions/setup-node@v6\n          with:\n            node-version: 20",
		"jobs:\n  main:\n    steps:\n      - run: 'echo actions/setup-python@v6 # message'",
	} {
		if got := Workflow([]byte(body)); len(got) != 0 {
			t.Errorf("script/empty workflow returned %#v for %q", got, body)
		}
	}
}

func TestWorkflowUnresolvedDeclarations(t *testing.T) {
	const head = "jobs:\n  build:\n"
	step := func(strategy, with string) string {
		return head + strategy + "    steps:\n      - uses: actions/setup-node@v6\n" + with
	}
	input := func(s string) string {
		return "        with:\n          node-version: " + s
	}
	matrix := func(s string) string {
		return "    strategy:\n      matrix:\n" + s
	}
	for name, body := range map[string]string{
		"omitted":       step("", ""),
		"action ref":    strings.Replace(step("", input("20")), "@v6", "", 1),
		"file":          step("", "        with:\n          node-version-file: private/path"),
		"version alias": step("", input("*private")),
		"version null":  step("", input("null")),
		"expression":    step("", input("${{ vars.RUNTIME }}")),
		"release alias": step("", input("lts/*")),
		"anchor":        step("", input("&version 20")),
		"block scalar":  step("", input(">\n            20")),
		"empty":         step("", input("")),
		"dynamic with":  step("", "        with: ${{ inputs.options }}"),
		"dynamic axis":  step(matrix("        node: ${{ fromJSON(inputs.nodes) }}\n"), input("${{ matrix.node }}")),
		"empty axis":    step(matrix("        node: []\n"), input("${{ matrix.node }}")),
		"missing axis":  step(matrix("        os: [ubuntu-latest]\n"), input("${{ matrix.node }}")),
		"bad sequence":  step(matrix("        node: [20,,22]\n"), input("${{ matrix.node }}")),
		"nested axis":   step(matrix("        node: [[20], 22]\n"), input("${{ matrix.node }}")),
		"exclude":       step(matrix("        node: [20, 22]\n        exclude:\n          - node: 20\n"), input("${{ matrix.node }}")),
		"include":       step(matrix("        node: [20, 22]\n        include:\n          - node: 24\n"), input("${{ matrix.node }}")),
		"dynamic index": step(matrix("        node: [20]\n"), input("${{ matrix[vars.NODE] }}")),
		"matrix null":   step(matrix("        node: [20, null]\n"), input("${{ matrix.node }}")),
		"token":         step("", input("private-credential-29")),
		"plain tag":     step("", input("!12")),
		"plain block":   step("", input(">20")),
		"conditional":   step("", "        if: ${{ inputs.skip }}\n"+input("20")),
		"disabled job":  strings.Replace(head, "  build:\n", "  build:\n    if: false\n", 1) + strings.TrimPrefix(step("", input("20")), head),
	} {
		t.Run(name, func(t *testing.T) {
			got := Workflow([]byte(body))
			if len(got) != 1 || got[0].Tool != "node" || !got[0].Unresolved || len(got[0].Versions) != 0 || got[0].Line == 0 {
				t.Fatalf("expected unresolved Node declaration, got %#v", got)
			}
		})
	}
}

func TestWorkflowUnsupportedStructure(t *testing.T) {
	for name, body := range map[string]string{
		"flow jobs":       "jobs: {build: {steps: [{uses: actions/setup-node@v6}]}}",
		"dynamic job":     "jobs:\n  build: *job",
		"dynamic steps":   "jobs:\n  build:\n    steps: *steps",
		"dynamic uses":    "jobs:\n  build:\n    steps:\n      - uses: ${{ inputs.action }}",
		"reusable job":    "jobs:\n  build:\n    uses: org/repo/.github/workflows/main.yml@main",
		"duplicate key":   "jobs:\n  main:\n    steps: []\n    steps: []",
		"duplicate root":  "jobs: {}\njobs: {}",
		"tab indent":      "jobs:\n\tmain: {}",
		"bad indentation": "jobs:\n  build:\n    steps:\n      - run: echo 123\n       uses: actions/setup-node@v6",
		"second document": "jobs: {}\n---\njobs: {}",
		"empty document":  "---\n---\njobs: {}",
		"root scalar":     "credentials",
		"invalid UTF-8":   "jobs: \xff",
		"control byte":    "jobs: {} #\x00",
		"oversized":       strings.Repeat(" ", 512<<10+1),
		"too many lines":  strings.Repeat("\n", 10001),
		"excessive tree":  strings.Repeat(" ", 200) + "jobs: {}",
	} {
		t.Run(name, func(t *testing.T) {
			got := Workflow([]byte(body))
			if len(got) != 1 || got[0].Tool != "unknown" || !got[0].Unresolved || len(got[0].Versions) != 0 {
				t.Fatalf("expected unresolved workflow, got %#v", got)
			}
		})
	}
}
