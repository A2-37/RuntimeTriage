# RuntimeTriage

RuntimeTriage 0.1.0-beta.1 is a read-only Go CLI for Python, JavaScript and TypeScript projects. It compares declared requirements with the current host, local configuration and GitHub Actions. Findings include a rule ID, source, evidence, expected condition and suggested action. A scan needs no account, network service or installed language package.

**Beta.** The Windows AMD64 binary has run locally. Builds for the other five targets have passed format and checksum verification. See the [platform evidence](docs/VERIFICATION.md) before choosing a binary.

[30-second demo](docs/DEMO.md) · [Release notes](docs/RELEASE_NOTES.md) · [24 public configuration samples](docs/VALIDATION.md) · [CI findings](docs/CI_AUDIT.md)

## Try it

From a checkout of `github.com/CristianFPS101/RuntimeTriage`, use Go 1.25 or later. The [release build](docs/RELEASE.md) uses Go 1.27.5. There are no third-party Go modules.

```sh
go build ./cmd/runtimetriage
./runtimetriage version
./runtimetriage scan --path examples/mixed --summary
./runtimetriage scan --path testdata/conflicts --json
./runtimetriage explain JS003
```

In Windows PowerShell, invoke the binary as `.\runtimetriage.exe`. Use `--path` to point it at another project. For a PATH installation from source, run `go install ./cmd/runtimetriage` and make sure your Go binary directory is on PATH.

The [conflict fixture](testdata/conflicts) deliberately exits 1. Its `.nvmrc` selects Node 18 and `package.json` requires Node 20 through 22. Rule JS003 reports disjoint ranges even if no Node binary is available. The [mixed example](examples/mixed) has four compatible CI legs. Its environment check expects a nonempty DEMO_ENDPOINT. Local interpreter versions and PATH still affect the report.

## A real scan

This excerpt comes from the packaged Windows AMD64 binary with Node 26.15.0 and a controlled PATH. Host-dependent rows are omitted.

```text
> runtimetriage scan --path testdata/conflicts --summary --no-color
RuntimeTriage 0.1.0-beta.1  |  Projects 1 (Python, JavaScript)  |  ERROR 8  |  WARNING 1  |  UNKNOWN 3  |  PASS 10  |  SKIPPED 2
ERROR  JS003  Node.js declaration agreement  |  root / .nvmrc, package.json engines.node  |  .nvmrc >=18.0.0 <19.0.0. package.json engines.node >=20.0.0 <23.0.0
ERROR  CI001  CI runtime compatibility  |  workflow #1 line 12  |  node >=18.0.0 <19.0.0 compared with package.json engines.node >=20.0.0 <23.0.0
```

Here the local pin and one CI leg select Node 18. The other two legs, 20 and 22, meet the declared range. Review the intended support policy before changing either file. Use `runtimetriage explain JS003` for the rule's evidence and limits.

## Install a local build

From a trusted source checkout, build into a fresh directory. These commands leave PATH unchanged.

```powershell
go build -trimpath -o .\dist-local\runtimetriage.exe ./cmd/runtimetriage
.\dist-local\runtimetriage.exe scan --path .\examples\mixed --summary
```

```sh
go build -trimpath -o ./dist-local/runtimetriage ./cmd/runtimetriage
./dist-local/runtimetriage scan --path ./examples/mixed --summary
```

To use a release artifact, choose the OS and architecture in its filename. Verify [the checksums](docs/RELEASE.md) before running it. Linux and macOS users may need to restore the executable bit with `chmod +x`. Run the executable directly or copy it under a unique name to a directory you control.

## Commands

| Command | Result |
| --- | --- |
| `runtimetriage scan` | Scan the current directory and recognized nested projects |
| `runtimetriage scan --path "path with spaces"` | Start discovery at another directory |
| `runtimetriage scan --json` | Emit deterministic JSON to stdout |
| `runtimetriage scan --markdown` | Emit a Markdown report to stdout |
| `runtimetriage scan --summary` | Show totals and one line per error, warning or unknown |
| `runtimetriage scan --no-color` | Disable terminal colors. A nonempty NO_COLOR works too |
| `runtimetriage rules` | List stable rule IDs |
| `runtimetriage explain PY004` | Read evidence requirements, causes, fixes and limits |
| `runtimetriage version` | Show release, platform and Go version |
| `runtimetriage help scan` | Show scan options |

Choose at most one structured format. Redirect stdout to a file outside the project when saving a report. Review it before sharing. RuntimeTriage does not create report files itself.

**Exit codes** are 0 for no confirmed errors, 1 for one or more ERROR findings and 2 for a usage, scan or output failure. PASS records a successful check. WARNING flags an ambiguity or concern. SKIPPED indicates a check with no applicable input. UNKNOWN identifies insufficient evidence. A zero exit can include UNKNOWN. Automation requiring full verification should also check `findings[].state`.

## What it checks

| Rules | Evidence |
| --- | --- |
| SCAN001, CFG001 | Discovery bounds, unreadable files and unsupported configuration |
| SYS001–SYS005 | Duplicate, missing and unsafe PATH entries, broken references and command candidates in search order |
| PY001–PY006 | Interpreter availability, numeric versions, competing candidates, pip binding, virtual environment layout and conflicting declarations |
| JS001–JS006 | Node availability, versions, declaration conflicts, lockfile ownership and npm, pnpm, yarn or bun requirements |
| ENV001 | Explicitly required variables in the process and project .env |
| CI001 | Static setup-node and setup-python versions, including literal matrix axes |

The [discovery guide](docs/DISCOVERY.md) lists markers and limits. Each nested project owns its declarations. Reports use `root`, numbered project scopes and numbered workflows in sorted relative-path order. PATH entries are one-based. Rerun with a narrower `--path` to isolate a project. Private paths and variable names are intentionally omitted.

Python reads `[project].requires-python`, simple `[tool.poetry.dependencies].python`, uv's top-level `requires-python`, Poetry lock metadata, pins and virtual environment metadata. Requirements files indicate Python projects. Package dependencies are never resolved. JavaScript reads `engines`, `packageManager`, numeric pins and lockfile names. A TypeScript config selects the Node checks. See [supported versions](docs/VERSIONS.md).

The [workflow parser](docs/WORKFLOWS.md) compares each matrix leg independently against formal project requirements. A single setup version may fall back to a local pin. A multi-version matrix with only a local default is skipped. Unknown job-to-project mappings, conditional declarations and dynamic expressions stay unresolved. An overlap means that a compatible version exists in the declared range. It does not prove which patch CI installs.

## Environment declarations

List one required name per line in `.env.required`, optionally followed by `=`. Alternatively, annotate an empty assignment in `.env.example` exactly as shown.

```dotenv
SERVICE_ENDPOINT= # required
OPTIONAL_LABEL=
```

Ordinary examples are optional. RuntimeTriage reads `.env` only when explicit requirements exist. It checks required names against the process and the project's `.env` separately. Missing from both is an error. An empty value in either source is a warning. Presence in a file does not imply that the application loads it. RuntimeTriage does not evaluate substitutions, run shell syntax or load environment files into the process. Reports cite declaration lines instead of exposing names or values.

## Limits and trust

The parser supports a subset of TOML, dotenv, version expressions and GitHub Actions YAML. It does not interpret arbitrary source code, build scripts, general YAML aliases, dynamic version managers, custom shell functions or every Windows launcher. Only recognized external native installations can receive a version probe. Unverified versions remain UNKNOWN. Read the [privacy and execution boundaries](docs/PRIVACY.md) before scanning an untrusted checkout.

## Project

- [Technical specification](docs/ARCHITECTURE.md) and [implementation checklist](docs/IMPLEMENTATION.md)
- [Verification report](docs/VERIFICATION.md), [release instructions](docs/RELEASE.md) and [comparison with other tools](docs/RESEARCH.md)
- [Contribution guide](CONTRIBUTING.md), [adding a rule](docs/ADDING_A_RULE.md), [20 proposed issues](docs/ISSUES.md) and [roadmap](ROADMAP.md)
- [Security reporting](SECURITY.md), [conduct](CODE_OF_CONDUCT.md), [changelog](CHANGELOG.md) and [MIT license](LICENSE)
