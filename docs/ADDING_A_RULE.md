# Adding a rule

Start with a question a user can answer independently. For example, can a project’s declared package manager explain the lockfiles on disk? JS004 already answers this question in `internal/rules/runtime.go`. Follow its path to add a related check.

1. Create a small failing test in `internal/rules`. Construct a `config.Config` and `probe.Snapshot` with synthetic data. Assert state, rule ID, source and evidence. Include an applicable good case, a mismatch and a case where the facts do not support a conclusion.
2. Reserve an unused ID in `internal/rules/catalog.go`. Supply a title, cause, expected condition, action and limitations. Keep published IDs stable. The CLI reads this catalog for both `rules` and `explain`.
3. Implement the decision as a function in the applicable rule file. Use the existing typed facts and the package's `finding` constructor. Use ERROR only for a supported contradiction, WARNING for concerns, UNKNOWN for unresolved inputs and SKIPPED for genuinely inapplicable checks.
4. Append the result in `Managers`, `Runtime`, `System` or the relevant existing group. A check using those inputs needs no engine or renderer changes. When new facts are indispensable, acquire them once through the owning detector, configuration reader or probe. Never perform arbitrary I/O from a rule.
5. Exercise the full scan with a regression fixture when the change spans packages. Review affected output formats for accidental disclosure. Update the README, supported syntax, changelog and any affected exit-code expectations.

## Evidence contract

A result includes the complete catalog entry plus state, severity, source, evidence and verification. Only pass allowlisted file labels, numeric version ranges, fixed tool names and ordinal indexes to the constructor. Keep raw project, workflow, environment and subprocess data out of display strings. Assign missing and empty states explicitly. Ensure maps do not determine result order.

## Add a regression fixture

1. Use a string input in a parser test for a one-file case. Use `t.TempDir()` and the existing `write` helper in `internal/engine/scan_test.go` for a generated project. For a fixture that should remain runnable from the CLI, add a named directory under `testdata/` with only the configuration files that demonstrate the diagnostic.
2. Add a test that scans the fixture. The `scanFixture` and `has` helpers in `internal/engine/scan_test.go` show how to assert a rule ID and state. For overlapping findings, check the count, source and evidence. For a deliberate conflict or resolved case, assert the scan exit code. Check that the same fixture has the same result on repeat scans when determinism matters.
3. Set `PATH` to a temporary empty directory with `t.Setenv` when discovery of host tools would affect assertions. Set any relevant environment keys explicitly and write only synthetic values. A test that changes the environment with `t.Setenv` needs to run outside `t.Parallel`. Keep downloaded scripts, installed dependencies, generated binaries and real secrets out of fixtures.
4. If adding a version, path or environment source, include a redaction assertion using a synthetic private value. Where possible, pair a positive case with a valid configuration that must stay UNKNOWN or PASS. For platform-dependent behavior, assert the expected result on each supported platform or record the reason for a test skip.

The existing `testdata/conflicts` fixture illustrates a confirmed JS003 error. `package.json` requires Node.js versions 20 through 22 and `.nvmrc` pins major version 18. The declarations conflict on any host. The compiled CLI returns exit 1. Other findings may vary with the host toolchain.

## Local verification

```sh
go test -count=1 -run TestManagers ./internal/rules
go test -count=1 -run '^TestFixture$' ./internal/engine
go run ./cmd/runtimetriage explain JS004
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go build ./cmd/runtimetriage
```

Substitute the affected test names and rule ID in the targeted commands. Build and invoke the compiled binary when verifying CLI exit codes. The race detector requires a supported C toolchain.
