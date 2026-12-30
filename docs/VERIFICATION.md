# RuntimeTriage 0.1.0-beta.1 implementation and verification report

## Native GitHub Actions checks

[Run 52673658779](https://github.com/CristianFPS101/RuntimeTriage/actions/runs/52673658779) passed on [commit f8625d2](https://github.com/CristianFPS101/RuntimeTriage/commit/f8625d21bb0307c86f47e81f276e9e5a4a1f5c74). Each job checked its host and target, formatting, vet, uncached tests and race tests. Each built its own executable and ran the version command, JS003 explanation and deliberate conflict scan.

| Native host | Source verification | Other architecture |
| --- | --- | --- |
| Windows AMD64 | [Passed](https://github.com/CristianFPS101/RuntimeTriage/actions/runs/52673658779/job/163010664818) | Windows ARM64 cross-compiled |
| Linux AMD64 | [Passed](https://github.com/CristianFPS101/RuntimeTriage/actions/runs/52673658779/job/163010664465) | Linux ARM64 cross-compiled |
| macOS ARM64 | [Passed](https://github.com/CristianFPS101/RuntimeTriage/actions/runs/52673658779/job/163010664798) | macOS AMD64 cross-compiled |

The [release workflow](https://github.com/CristianFPS101/RuntimeTriage/actions/workflows/release.yml) repeats those checks at the selected revision. It builds the downloadable binaries separately on Linux. The local observations below describe the original Windows verification run. The published manifest and GitHub attestations identify the release artifacts.

## Independent audit

The original CLI was built and tested before changes. All ten packages passed. That baseline still accepted invalid pins, misjudged one class of matrix versions, interpreted static launcher metadata too strongly and missed supported declarations. Each correction used a focused reproduction or a fixture. The implementation remains a standard-library Go CLI. The optional public-sample harness uses Python's standard library.

| Rules | Confirmed problems and corrections | Remaining uncertainty |
| --- | --- | --- |
| SCAN001 | A project count alone could not identify the ecosystem or scope behind a finding. Reports now include numbered, non-identifying types. Nested and generated-folder fixtures passed. | Detection describes markers. Missing tsconfig.json means a TypeScript project can appear as JavaScript. Hidden folders and scope limits exclude projects. |
| CFG001 | Unsupported sibling fields, unrelated TOML multiline strings and comments could suppress valid declarations. Parsing now preserves independent facts and rejects malformed transactional input. | The bounded readers cover selected syntax. They do not validate an entire document. |
| SYS001–SYS005 | Reviewed duplicate, missing, unsafe and broken PATH entries. Fixed Windows lookup order and ambiguous launcher handling. | Shell aliases, mapped volumes and executable permissions can change effective behavior. |
| PY001–PY006 | Fixed alias double-counting, invalid active-environment metadata, pin versus PEP 440 semantics and Poetry comparisons. Reviewed pip shebang evidence separately from runtime identity. | Unsupported user installations, pip wrappers and stale activation markers cannot establish the running interpreter. |
| JS001–JS006 | Corrected Bun-only Node inference, mixed metadata parsing, unsupported pins, competing Bun lockfiles and package-manager evidence. Static discrepancies now warn. | Multiple lockfiles can be intentional. Shim metadata does not establish effective runtime behavior. |
| ENV001 | The engine read .env without explicit requirements. An oversized unused file could even mark discovery incomplete. It now skips the read. Malformed assignments no longer contribute partial values. | The application decides precedence, interpolation and whether .env is loaded. |
| CI001 | Fixed direct bracket references, YAML decimal ambiguity, local-only matrix defaults and Python setup action version semantics. The old comparison incorrectly passed setup-python `>3.11` against project `==3.11.*`. | Unsupported YAML, conditionals, reusable workflows and ambiguous job-to-project mappings can remain UNKNOWN. |

The [host audit](AUDIT-HOST.md) and [input audit](AUDIT-INPUTS.md) detail individual rules. [Real configuration validation](VALIDATION.md) records all 24 pinned samples, per-sample times and unsupported results. [Competitive research](RESEARCH.md) distinguishes measured behavior from documented third-party features.

## Implementation

The CLI provides read-only nested scans, project and host comparisons, explicit environment presence checks, GitHub Actions runtime checks, offline explanations and terminal, Markdown and JSON output. The [README](../README.md) contains installation instructions, command examples, exit codes and diagnostic limits.

| Location | Responsibility |
| --- | --- |
| cmd/runtimetriage | Commands, flags, terminal detection and process exit codes |
| internal/engine | One host snapshot, scope selection, scan budgets and result order |
| internal/detect, internal/config | Project discovery, supported configuration and workflow parsing |
| internal/version, internal/rules | Numeric range intersections, 21 diagnostic definitions and independent checks |
| internal/probe, internal/security | PATH facts, bounded reads and constrained version queries |
| internal/report | Full and summary terminal reports, Markdown and JSON rendering |
| examples/mixed, testdata/conflicts | Compatible workflow matrix and reproducible conflicts |
| tools/release, .github | Release generation, architecture verification, CI and contribution workflows |
| docs | Technical specification, privacy boundaries, supported subsets and contributor instructions |

## Results on Windows AMD64

Go 1.27.5 ran from a checksum-verified portable archive. The race build used GCC 16.2.0 with MinGW-w64 14.0.0. The normal build and release binaries used CGO_ENABLED=0. No third-party Go modules were required.

| Gate | Result |
| --- | --- |
| `go fmt ./...` and `gofmt -l .` | Passed, no remaining formatting differences |
| `go vet ./...` | Passed |
| `go test ./...` | Passed, ten packages |
| `go test -race ./...` with CGO_ENABLED=1 | Passed, ten packages |
| `go build ./cmd/runtimetriage` | Passed |
| `go test -count=1 -json -coverprofile=final.cover ./...` | 205 passing tests and subtests, two skips, no failures |
| `go test -c` for Linux AMD64, macOS ARM64 and Windows ARM64 | Ten test executables per target compiled. No non-host suite was executed |
| GitHub configuration | actionlint 1.7.12 accepted both updated workflows. All five external actions are pinned to full commit IDs verified against upstream refs. See native results above. Issue form rendering was outside the CLI test suite |

TestDiscoverSymlinks and TestBrokenLink skipped because this Windows account could not create ordinary symbolic links. TestDiscoverWindowsJunction passed, including a junction to a directory outside the checkout. A passing hosted job does not establish that every platform-specific test ran. Terminal ANSI generation and redirected output were tested. Interactive Windows console colors were not manually verified.

## Statement coverage

Core packages under internal covered 1,494 of 1,607 statements, **92.97%**. Across all packages, 1,670 of 1,877 statements were covered, **88.97%**. The release builder also ran end to end outside the unit coverage profile.

| Package | Statements covered |
| --- | ---: |
| internal/version | 99.0% |
| internal/rules | 95.9% |
| internal/report | 100.0% |
| internal/config | 93.5% |
| internal/detect | 92.1% |
| internal/engine | 91.0% |
| internal/probe | 86.9% |
| internal/security | 85.2% |
| cmd/runtimetriage | 86.9% |
| tools/release | 52.6% |

## Security and behavior

- Compared names, file contents, permissions and modification times before and after scanning a synthetic Unicode project. No changes were observed. Repository command stubs did not produce their sentinel files.
- Verified that seeded secrets, usernames, private path components, arbitrary workflow expressions and environment keys did not appear in the tested reports. Release smoke tests independently checked all four report modes for seeded values and private path fragments.
- Exercised malformed inputs, oversized files, an oversized matrix, discovery limits, constrained native child output and a hanging child. The scanner rejected unsupported evidence or reported it as unresolved.
- Verified the packaged Windows AMD64 executable's version, catalog, all 21 explanations, default directory scan, explicit path, four report modes and exit codes 0, 1 and 2. Repeated JSON output matched. The conflict fixture reported ERROR, PASS and PASS for Node 18, 20 and 22 respectively.
- Gitleaks 8.30.1 flagged a synthetic test sentinel and one public GitHub workflow digest. The test now generates its sentinel. All 121 public file hashes were independently checked and explicitly labeled with the algorithm. Fresh scans of the working tree and an export of the Git index found no leaks without suppressions. The index contained 111 source and documentation files. A local identifier check also examined all eight release files. There was no commit history to scan. These checks cannot detect every possible secret.
- A separate check examined the source snapshot and eight release files for private identifiers, home directories, machine names, workspace paths and temporary SDK names. No matches were found. Generated binaries and private dotenv files are excluded. Synthetic dotenv templates remain eligible for version control.
- These tests cover particular inputs and trust assumptions. They do not certify the host or rule out all disclosure. See [privacy and execution boundaries](PRIVACY.md).

## Local release artifacts

Run `go run ./tools/release -verify` from the matching repository root. The local `dist/` directory contains six unsigned executables, `PROVENANCE.json` and `SHA256SUMS`. The directory and development binaries are ignored by Git. Two builds in separate output directories on the same host produced identical manifests. The builder verified each format, architecture, source digest and embedded Go build settings. PowerShell Get-FileHash independently matched all seven SHA-256 entries. The SHA-256 of the manifest is `1a0535e8356c16f00c894765f3a26122dbc5f511d4ce750c14d1d16baf7e2dce`. This local record is unsigned.

| File in dist | Bytes | Runtime evidence |
| --- | ---: | --- |
| runtimetriage_0.1.0-beta.1_windows_amd64.exe | 5,373,952 | Windows AMD64 smoke tests passed |
| runtimetriage_0.1.0-beta.1_windows_arm64.exe | 4,953,600 | Cross-compiled only |
| runtimetriage_0.1.0-beta.1_linux_amd64 | 5,244,996 | Cross-compiled only |
| runtimetriage_0.1.0-beta.1_linux_arm64 | 4,957,773 | Cross-compiled only |
| runtimetriage_0.1.0-beta.1_darwin_amd64 | 5,214,368 | Cross-compiled only |
| runtimetriage_0.1.0-beta.1_darwin_arm64 | 4,937,586 | Cross-compiled only |

## Verify a particular build

Use the [download checks](RELEASE.md#verify-a-download) to match the artifact to its tag and workflow. A matching digest alone cannot establish who built it. The source inventory covers Go build inputs. The attestation binds the full revision, including workflow and documentation changes.
