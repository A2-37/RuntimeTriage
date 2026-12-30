# RuntimeTriage

**Find out why a project works locally and fails in CI.** RuntimeTriage compares Python and Node.js requirements with installed tools, local version pins, package managers, environment declarations and GitHub Actions. Each finding points to the files and evidence behind it.

The CLI runs locally, reads configuration and never runs repository scripts. It needs no account or network service. If the evidence is incomplete, the report says `UNKNOWN`.

## One failing CI job

A project pins Node 18 in `.nvmrc`. Its `package.json` requires Node 20 through 22. The CI matrix tests 18, 20 and 22. Here are two rows from a Windows AMD64 scan of the [included fixture](testdata/conflicts).

```text
> runtimetriage scan --path testdata/conflicts --summary --no-color
RuntimeTriage 0.1.0-beta.1  |  Projects 1 (Python, JavaScript)  |  ERROR 8  |  WARNING 1  |  UNKNOWN 3  |  PASS 10  |  SKIPPED 2
ERROR  JS003  Node.js declaration agreement  |  root / .nvmrc, package.json engines.node  |  .nvmrc >=18.0.0 <19.0.0. package.json engines.node >=20.0.0 <23.0.0
ERROR  CI001  CI runtime compatibility  |  workflow #1 line 12  |  node >=18.0.0 <19.0.0 compared with package.json engines.node >=20.0.0 <23.0.0
```

Only the Node 18 job conflicts with the declared range. Check which versions the project intends to support before editing the pin or the matrix. Run `runtimetriage explain CI001` for the comparison rules. The fixture deliberately exits 1. Other findings and totals depend on the host.

[30-second demo](docs/DEMO.md) · [Release notes](docs/RELEASE_NOTES.md) · [24 public configuration samples](docs/VALIDATION.md) · [CI findings](docs/CI_AUDIT.md)

## Quick install

Download the [v0.1.0-beta.1 prerelease](https://github.com/CristianFPS101/RuntimeTriage/releases/tag/v0.1.0-beta.1) binary for your platform and `SHA256SUMS`. [Verify the checksum and GitHub attestation](docs/RELEASE.md#verify-a-download) before running it. Rename the binary to `runtimetriage` or `runtimetriage.exe`. On Linux and macOS, run `chmod +x runtimetriage`.

From the download directory, run `./runtimetriage scan --path /path/to/project --summary`. In PowerShell, use `.\runtimetriage.exe scan --path . --summary` and change `.` to the project directory.

| Download platform | Native source tests and CLI smoke test | Additional cross-compiled target |
| --- | --- | --- |
| Windows | AMD64 | ARM64 |
| Linux | AMD64 | ARM64 |
| macOS (`darwin`) | ARM64 | AMD64 |

[GitHub Actions run 52673658779](https://github.com/CristianFPS101/RuntimeTriage/actions/runs/52673658779) passed on those three native hosts. A separate Linux job builds all six download files. See the [verification report](docs/VERIFICATION.md) for the difference between source tests and binary checks.

## Build from source

Use Go 1.25 or later. There are no third-party Go modules. The [release build](docs/RELEASE.md) uses Go 1.27.5.

```sh
git clone --branch v0.1.0-beta.1 --depth 1 https://github.com/CristianFPS101/RuntimeTriage.git
cd RuntimeTriage
go build ./cmd/runtimetriage
./runtimetriage version
./runtimetriage scan --path testdata/conflicts --summary --no-color
./runtimetriage explain JS003
```

Use `go install ./cmd/runtimetriage` to install into your Go binary directory. Make sure that directory is on PATH. The [mixed example](examples/mixed) has four compatible CI legs. Its environment check expects a nonempty `DEMO_ENDPOINT`.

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
