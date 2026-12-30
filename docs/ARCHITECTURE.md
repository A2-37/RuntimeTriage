# RuntimeTriage 0.1.0-beta.1 technical specification

A scan examines a local directory and returns deterministic, evidence-based diagnostics. Treat filenames, contents, PATH entries and tool output as untrusted. No network, package installation, repair or project writes.

## Data flow

1. cmd/runtimetriage validates flags. The engine discovers bounded project scopes, then takes a single host snapshot. Nested projects own their declarations. Independent jobs may use different versions.
2. internal/detect finds recognized files, ignores generated directories and links, and reports incomplete scans. internal/security bounds file reads and suppresses untrusted output. Never interpolate input into commands.
3. internal/config parses only supported settings. internal/version models numeric requirements as intervals. Dynamic declarations and unsupported formats stay unresolved. A contradiction requires proof of disjoint constraints.
4. internal/probe resolves tools in PATH order. Trust only external native executables for version checks. Never invoke a shell, package script, shim or project binary. Prefer static metadata where feasible. Treat unresolved versions separately from missing commands.
5. internal/rules holds stable IDs and their explanations. Checks return state, severity, title, description, observed evidence, expected condition, source, remediation and verification status. The engine orders results deterministically. internal/report serializes the same facts to terminal text, Markdown and JSON. The optional summary lists state counts and only actionable or unresolved findings.

The JSON report includes version, projects, scopes and findings. Each scope contains a source label and types. Service-specific names and directories stay private. Project groups follow sorted relative directory order. Workflows are compared only when their runtime can be associated with one unambiguous project.

## Trust and scope

Use allowlisted configuration labels, numeric versions and indexes in place of private paths. Never emit environment values, arbitrary parser errors, job names or command output. Compare explicit required variable names by presence and emptiness. Examples alone do not make variables required. Restrict CI comparisons to a resolved runtime and unambiguous project scope.

Exit 0 means no confirmed errors, 1 means at least one diagnostic error, 2 indicates usage or scan failure. Warnings and incomplete checks remain visible. Version and rules commands require no project.

See [the implementation checklist](IMPLEMENTATION.md), [privacy boundaries](PRIVACY.md) and [rule guide](ADDING_A_RULE.md).
