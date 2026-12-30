# Contribution issue drafts

These drafts can be copied into individual GitHub issues. Each has a bounded change and its own checks. Follow the [contributing guide](../CONTRIBUTING.md) and use the [rule and fixture guide](ADDING_A_RULE.md) for synthetic test inputs. Combine changes only where a maintainer identifies an actual dependency. Findings, examples, and test output should use safe synthetic data.

## 01 Document version alias diagnostics

**Difficulty** Beginner

A supported version file can contain an alias such as `lts/*`. The scanner cannot turn that alias into a numeric promise without the version manager.

**Relevant files** [Version guide](VERSIONS.md), [runtime rules](../internal/rules/runtime.go), [engine fixtures](../internal/engine/scan_test.go).

**Acceptance criteria** Run a synthetic project with `.nvmrc` set to `lts/*` and a second scan with a numeric pin. Record the `JS002` state for the alias and explain why a numeric pin can be compared when a runtime version is available. Link each result to `explain JS002`.

## 02 Test Unicode equivalent scan roots

**Difficulty** Beginner

Filesystems differ in how they store composed and decomposed Unicode names. Moving a project between those spellings should preserve its diagnostic result.

**Relevant files** [Engine scope tests](../internal/engine/scope_test.go), [report tests](../internal/report/report_test.go).

**Acceptance criteria** Create equivalent projects under separate temporary parents with composed and decomposed spellings. Assert equal JSON output and verify that neither private spelling enters the report. Allow the host filesystem to normalize a name.

## 03 Test process environment key casing

**Difficulty** Beginner

Windows process environment lookups are case-insensitive. Unix lookups are case-sensitive. Contributors need a fixture that shows how the distinction affects `ENV001`.

**Relevant files** [Engine environment lookup](../internal/engine/scan.go), [scan tests](../internal/engine/scan_test.go), [environment rule](../internal/rules/system.go).

**Acceptance criteria** Declare a synthetic required key and set only its case variant in the process. Assert the expected `ENV001` state on each OS, provide a same-case control, and check that neither key nor value is printed.

## 04 Document JSON exit handling in CI

**Difficulty** Beginner

A scan can emit useful JSON and exit 1. CI examples need to preserve the report while treating invocation failures separately.

**Relevant files** [README](../README.md), [report writer](../internal/report/report.go), [conflict fixture](../testdata/conflicts).

**Acceptance criteria** Add a copyable shell example that captures exit 0 and 1 reports, treats exit 2 as a failed invocation, and shows how to count `UNKNOWN` findings. Run it against an empty temporary directory, the conflict fixture and a deliberately invalid CLI invocation.

## 05 Verify terminal color controls

**Difficulty** Beginner

Redirected output tests cannot establish how ANSI colors appear in a live terminal. A small repeatable check gives maintainers evidence for interactive behavior.

**Relevant files** [CLI entrypoints](../cmd), [terminal report](../internal/report/report.go), [report tests](../internal/report/summary_test.go).

**Acceptance criteria** Record default, `NO_COLOR`, `--no-color`, and redirected behavior on a Windows terminal and one Unix terminal. Capture actual output or byte-level evidence with the OS and terminal noted. Add or extend an automated redirected-output assertion for a reproducible mismatch if one is found.

## 06 Document pip launcher evidence

**Difficulty** Beginner

A direct pip launcher can point to a different interpreter path. A wrapper can hide the binding. Users need to know what a `PY004` finding supports.

**Relevant files** [Probe implementation](../internal/probe/probe.go), [probe tests](../internal/probe/probe_test.go), [privacy guide](PRIVACY.md).

**Acceptance criteria** Show one synthetic direct launcher and one `/usr/bin/env` wrapper. Record rule states and describe how to confirm the intended interpreter locally. Include a probe test if the direct or wrapper case is missing. Use redacted paths in the guide.

## 07 Test common file encodings

**Difficulty** Beginner

Git and editors can produce LF or CRLF files and may add a UTF-8 byte order mark. Readers should treat supported encodings consistently across platforms.

**Relevant files** [Config reader](../internal/config/config.go), [config tests](../internal/config/config_test.go).

**Acceptance criteria** Add a table that feeds equivalent JSON, Python requirement, and dotenv configurations with their supported newline and UTF-8 BOM variants. Compare parsed evidence and findings with a baseline. Include one invalid UTF-8 control that stays unresolved.

## 08 Report each required environment key once

**Difficulty** Intermediate

A key can appear in both `.env.required` and an annotated `.env.example`. Reporting the same check twice can inflate counts and distract from other missing settings.

**Relevant files** [Config reader](../internal/config/config.go), [engine scan](../internal/engine/scan.go), [engine fixtures](../internal/engine/scan_test.go).

**Acceptance criteria** Add a fixture where the same key occurs in both files. Expect one `ENV001` result and documented, deterministic source attribution. Check missing, empty and set values. Preserve results for other keys and keep key names redacted.

## 09 Recognize npm shrinkwrap files

**Difficulty** Intermediate

Some npm projects use `npm-shrinkwrap.json`. Its presence can help identify a project and explain the intended manager.

**Relevant files** [Project discovery](../internal/detect/discover.go), [config reader](../internal/config/config.go), [lockfile tests](../internal/rules/lockfiles_test.go).

**Acceptance criteria** Add a discovery test for a directory containing only shrinkwrap. A rule test should distinguish shrinkwrap with `package-lock.json` from shrinkwrap alongside a pnpm or Yarn lockfile. Confirm that the expected npm pairing leaves `JS004` clear and the cross-manager pairing raises a warning.

## 10 Read numeric asdf runtime pins

**Difficulty** Intermediate

Projects can declare Node.js or Python in `.tool-versions`. A static numeric entry can corroborate or contradict an existing runtime pin.

**Relevant files** [Project discovery](../internal/detect/discover.go), [config reader](../internal/config/config.go), [runtime rules](../internal/rules/runtime.go).

**Acceptance criteria** Test one numeric `nodejs` or `python` entry alongside a conflicting existing pin. Test `system`, extra fallback versions, and malformed input. Keep unsupported entries unresolved, use a fixed source label, and leave unrelated tools alone.

## 11 Cite line numbers for Python requirements

**Difficulty** Intermediate

A large `pyproject.toml` may contain several Python declarations. The source line helps the maintainer locate the relevant constraint quickly.

**Relevant files** [Config parser](../internal/config/config.go), [runtime rules](../internal/rules/runtime.go), [parser audit tests](../internal/config/audit_test.go).

**Acceptance criteria** Assert correct one-based lines for `requires-python` and Poetry's Python constraint when comments, quoted keys, or multiline values appear earlier. Keep the existing source label usable for version grammar selection. Verify that the report prints the allowed label and line without a private path.

## 12 Describe the JSON report with a schema

**Difficulty** Intermediate

A machine-readable contract helps CI integrations validate scopes, findings, and states before depending on them.

**Relevant files** [Report types](../internal/rules/types.go), [JSON writer](../internal/report/report.go), [report tests](../internal/report/report_test.go).

**Acceptance criteria** Add a schema for report fields, types, severity and state values. Validate representative serialized reports with populated and empty collections. Document how consumers should handle new fields. Keep schema validation outside runtime dependencies.

## 13 Benchmark nested project discovery

**Difficulty** Intermediate

A repeatable benchmark can show which discovery changes affect scan time and allocations near the existing traversal limits.

**Relevant files** [Project discovery](../internal/detect/discover.go), [discovery tests](../internal/detect/discover_test.go), [discovery guide](DISCOVERY.md).

**Acceptance criteria** Generate small, nested and near-limit directory trees in temporary directories using fixed fixture sizes. Benchmark only the discovery calls, report allocations, and document the command, OS and Go version. Keep hardware-dependent thresholds out of CI.

## 14 Fuzz Python version constraints

**Difficulty** Intermediate

Version declarations are untrusted input. Go fuzzing can exercise punctuation, ranges and intersections beyond hand-written examples.

**Relevant files** [Version evaluation](../internal/version/version.go), [source grammar tests](../internal/version/source_test.go), [Poetry tests](../internal/version/poetry_test.go).

**Acceptance criteria** Seed a Go fuzz target with valid PEP 440 and Poetry forms, unsupported syntax and over-limit input. Assert deterministic parse acceptance and canonical output for repeated parsing. Run a bounded fuzz session and keep any new failure seeds as regression cases.

## 15 Explain why a discovery scan is incomplete

**Difficulty** Intermediate

A generic partial-scan warning provides little guidance when a user needs to narrow the path or fix access to a directory.

**Relevant files** [Project discovery](../internal/detect/discover.go), [engine scan](../internal/engine/scan.go), [system rules](../internal/rules/system.go).

**Acceptance criteria** Add bounded, categorized evidence for existing causes such as a directory limit or entry limit. Test at least two causes through `SCAN001`. Use counts and fixed labels so the report stays deterministic and private.

## 16 Read metadata from standard Windows pnpm shims

**Difficulty** Intermediate

A standard npm-installed pnpm shim can point to on-disk pnpm metadata. It may be possible to infer a version where PATH resolution currently finds only a shim.

**Relevant files** [Probe implementation](../internal/probe/probe.go), [Windows probe tests](../internal/probe/windows_test.go), [runtime rules](../internal/rules/runtime.go).

**Acceptance criteria** Use synthetic generated-shim and package-manifest fixtures. Expect linked metadata only when the launcher path and manifest entry agree. Keep ambiguous or malformed launchers unresolved. Test that no launcher runs and `JS006` treats a mismatch based on linked metadata as a warning.

## 17 Check active virtual environment interpreter selection

**Difficulty** Intermediate

A valid virtual environment and a matching `VIRTUAL_ENV` variable alone cannot show which Python a bare command will reach.

**Relevant files** [Probe implementation](../internal/probe/probe.go), [environment findings](../internal/rules/system.go), [active environment tests](../internal/engine/active_test.go).

**Acceptance criteria** Demonstrate one clear `PATH` selection within the active virtual environment and one clear selection outside it. Keep uncertain lookup unresolved. Preserve existing detection of missing layout and verify with synthetic directories that no executable runs or path is disclosed.

## 18 Read Windows Python registration metadata

**Difficulty** Advanced

An interpreter can be registered without appearing on PATH. Reporting that fact separately can help a user find an installation without making a claim about command resolution.

**Relevant files** [Probe implementation](../internal/probe/probe.go), [Windows probe tests](../internal/probe/windows_test.go), [runtime rules](../internal/rules/runtime.go).

**Acceptance criteria** Add fixtures with one valid registration and one stale path. Keep metadata lookup read-only and independent of live registry state in tests. Show registration evidence separately from the result about a PATH command, with a fixed label or count. Exercise missing and inaccessible records.

## 19 Classify explicit JavaScript workspace members

**Difficulty** Advanced

An example with its own `package.json` can sit next to a workspace package. Literal membership declared by the root can give users better context for a finding.

**Relevant files** [Project discovery](../internal/detect/discover.go), [JSON config parser](../internal/config/config.go), [engine scope tests](../internal/engine/scope_test.go).

**Acceptance criteria** Build a fixture with one literal npm workspace member and one unlisted example. Surface membership without dropping either existing scope. Include unsupported wildcard and malformed cases that leave membership unresolved. Keep the report path-redacted.

## 20 Identify the declarations needed to explain a version conflict

**Difficulty** Advanced

A project can declare many runtime ranges. Listing all of them can obscure which constraints are sufficient to explain `PY006` or `JS003`.

**Relevant files** [Runtime rules](../internal/rules/runtime.go), [version arithmetic](../internal/version/version.go), [rule tests](../internal/rules/rules_test.go).

**Acceptance criteria** For a proved conflict, cite a deterministic subset of declaration labels and normalized constraints whose intersection is empty. Test a conflicting pair, a three-way conflict with pairwise overlap, and unresolved input. Bound extra work and preserve rule states.
