package rules

// IDs are stable across presentation formats. Keep the catalog in display order.
var catalog = []Definition{
	{"SCAN001", "Project discovery", "Project markers select which checks run.", "All supported project scopes can be inspected.", "Point --path at a smaller readable directory or a specific nested project.", "Generated folders, links, deep trees and oversized listings are excluded."},
	{"CFG001", "Configuration readability", "Malformed or unsupported declarations can hide requirements.", "Supported settings parse within the scan budget.", "Check the named file's syntax and supported subset.", "Only selected settings are parsed. This is not a full syntax validator."},
	{"SYS001", "Duplicate PATH entries", "Repeated directories obscure command search order.", "Each directory appears once.", "Review repeated entries in your shell or system PATH.", "Compares cleaned absolute paths, ignoring case on Windows."},
	{"SYS002", "Missing PATH directories", "Old installations can leave invalid search locations.", "PATH entries refer to existing directories.", "Check the indexed directory before removing obsolete entries.", "Inaccessible locations can leave the check incomplete."},
	{"SYS003", "Unsafe PATH entries", "Relative, empty or remote entries can change resolution by working directory.", "Use absolute local directories.", "Check the indexed entries and prefer explicit local paths.", "The scanner skips relative paths and Windows network shares."},
	{"SYS004", "Broken executable references", "A dangling link or non-executable file cannot supply the expected tool.", "Recognized names resolve to executable files.", "Repair the link or check permissions on the indicated PATH entry.", "Checks known Python and JavaScript commands only."},
	{"SYS005", "Executable search order", "More than one candidate can shadow another installation.", "The intended tool is the first candidate.", "Compare PATH indexes with your shell's command lookup.", "Windows follows validated PATHEXT order. Shell aliases, functions and version managers can change the result."},
	{"PY001", "Python availability", "Python project markers require an interpreter for local development.", "A Python command is discoverable.", "Check Python installation and the active shell's PATH.", "Checks python first, then python3. Launchers and Windows app aliases are not interpreters."},
	{"PY002", "Python version", "An interpreter outside the declared range may prevent installation.", "The observed Python version satisfies each supported declaration.", "Select a matching interpreter or review the stated Python requirement.", "Numeric declarations only. Shims and local interpreters may have no verified version."},
	{"PY003", "Multiple Python candidates", "Distinct PATH candidates may select a different Python than intended.", "One intended interpreter takes precedence.", "Compare the PATH indexes and activate the intended environment.", "Aliases pointing at the same executable may be combined."},
	{"PY004", "pip interpreter binding", "A standalone pip launcher may target a different interpreter.", "The pip launcher references the selected Python.", "Use python -m pip with the intended interpreter and check its environment.", "Only direct interpreter references are comparable. Wrapper behavior is unresolved."},
	{"PY005", "Virtual environment health", "A local environment can be invalid or inactive.", "The environment has a usable layout and matches VIRTUAL_ENV.", "Inspect pyvenv.cfg, check the interpreter path and activate the intended environment.", "VIRTUAL_ENV is a shell marker. It does not prove which interpreter a command uses."},
	{"PY006", "Python declaration agreement", "Project pins and Python constraints can disagree.", "The declarations share a possible numeric release.", "Align Python pins and project or lockfile constraints.", "Multi-interpreter declarations and unsupported specifiers remain unresolved."},
	{"JS001", "Node.js availability", "JavaScript or TypeScript markers suggest a Node.js toolchain.", "A Node.js command is discoverable.", "Check Node.js installation and PATH order.", "Alternative runtimes may intentionally omit Node.js."},
	{"JS002", "Node.js version", "The selected Node.js version can fall outside a declared requirement.", "Node.js satisfies each supported declaration.", "Select a matching Node.js version or review the requirement.", "Aliases, prereleases and shims may be unresolved."},
	{"JS003", "Node.js declaration agreement", "A runtime pin can disagree with engines.node.", "All Node.js declarations share a possible release.", "Align .nvmrc, .node-version and package.json.", "Only supported numeric ranges are compared."},
	{"JS004", "Lockfile ownership", "Competing lockfiles or a manager mismatch can change dependency resolution.", "Lockfiles agree with each other and packageManager.", "Identify the intended manager and review stale lockfiles with the project owner.", "Some repositories deliberately maintain more than one lockfile."},
	{"JS005", "Package manager availability", "A declared package manager can be absent from PATH.", "Declared package managers are discoverable.", "Check the declared manager and its PATH entry.", "A shim can exist even when its target is unavailable."},
	{"JS006", "Package manager version", "A manager version can disagree with the project's declaration.", "Observed manager metadata satisfies its version requirement.", "Check packageManager and engines against your intended installation.", "Launcher metadata mismatches are warnings. Dynamic shims are never run."},
	{"ENV001", "Required environment variable", "A required setting can be missing or empty.", "Each explicitly required variable has a nonempty value.", "Review the indicated declaration line and set the key privately.", "Process and .env presence are checked separately. No interpolation or loading occurs."},
	{"CI001", "CI runtime compatibility", "A workflow runtime can fall outside project requirements.", "Each resolved CI version overlaps applicable project constraints.", "Check the setup version, workflow environment, root pin file and matrix entries against the runtime range.", "Each leg is independent. Moving aliases, conditionals and ambiguous project scopes stay unresolved."},
}

func All() []Definition { return append([]Definition(nil), catalog...) }

func finding(id string, state State, source, evidence string) Finding {
	var def Definition
	for _, d := range catalog {
		if d.ID == id {
			def = d
			break
		}
	}
	if def.ID == "" {
		panic("unregistered rule " + id)
	}
	severity, verification := "info", "observed"
	switch state {
	case Warning:
		severity = "warning"
	case Error:
		severity = "error"
	case Unknown:
		verification = "unresolved"
	case Skipped:
		verification = "not applicable"
	}
	return Finding{def, state, severity, evidence, source, verification}
}
