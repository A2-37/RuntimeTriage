# Contributing to RuntimeTriage

Start with an issue that explains the diagnostic you want to improve and the evidence RuntimeTriage can observe. For a bug, give the command, platform, rule ID if available, and a minimal synthetic project that reproduces it. Review the [privacy guide](docs/PRIVACY.md) before sharing any report or fixture. Send sensitive security findings through the process in [SECURITY.md](SECURITY.md).

## Pick an issue and reproduce it

Choose a [backlog item](ROADMAP.md) with acceptance criteria or describe a new case in the issue tracker. For a diagnostic bug, include `runtimetriage version`, the expected and observed states, and the scan exit code. Include a small configuration snippet or fixture. Redact private paths and replace real environment values with synthetic values.

Start with a targeted test in the package that owns the behavior. Use `internal/rules` for decisions, `internal/config` for parsing and `internal/engine` for end-to-end fixture scans. Capture the failing test before the fix. The [rule and fixture guide](docs/ADDING_A_RULE.md) describes where to put fixtures and how to avoid host-dependent tests.

## Run local checks

For Action changes, run `node --test action/scan.test.cjs` and follow the [signed CLI integration instructions](docs/ACTION.md#recheck-or-update-the-pin). State whether the live integration test ran. See [how maintainers review a contribution](docs/REVIEW.md).

Use the Go version specified in `go.mod` or a newer compatible toolchain. From the repository root, run these commands.

```shell
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go build ./cmd/runtimetriage
```

The race detector requires CGO and a compatible C compiler on supported platforms. In your pull request, record which checks you ran and which platforms you verified.

## Send a pull request

Link the issue or describe the finding you reproduced. List the tests and platforms you ran, and call out skipped checks. For changes to diagnostic behavior, include a fixture or table-driven test for the expected result, the evidence that justifies it and a case where evidence is incomplete. Preserve stable rule IDs and document any change to the output contract or exit codes. Leave build output in ignored locations.

Follow the [code of conduct](CODE_OF_CONDUCT.md) in project spaces.
