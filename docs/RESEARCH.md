# Prior art and name review

The original working name conflicted with [another diagnostics CLI](https://github.com/BiswajitP08/devtrace/blob/8999a27aecf7c9efd385c8b9fa7ce77a9069deb5/README.md). The [RuntimeTriage name review](NAMING.md) covers the replacement command.

[envinfo](https://github.com/tabrindle/envinfo) and [asdf info](https://asdf-vm.com/manage/commands.html) gather environment details. [mise doctor](https://mise.jdx.dev/cli/doctor.html) diagnoses mise setup, shims and tool configurations. [npm doctor](https://docs.npmjs.com/cli/v11/commands/npm-doctor) focuses on npm health.

This implementation focuses on one question per finding. Which declaration disagrees with PATH, another project file, a lockfile, an explicit environment requirement or a CI test version? A one-shot scan keeps no history. The same rule metadata powers offline explanations. No telemetry, package fetches, AI, remediation or account setup are needed.

## Competitive comparison

The comparison uses published capability descriptions. Competing binaries were not benchmarked. The measured results below apply only to this implementation.

| Tool | Documented strength | RuntimeTriage trade-off |
| --- | --- | --- |
| [mise doctor](https://mise.jdx.dev/cli/doctor.html) | Reports mise activation, tools, settings and shims. Offers JSON and suggested fixes. | RuntimeTriage compares version declarations and CI without requiring mise. It cannot establish which version an arbitrary mise shim selects. |
| [npm doctor](https://docs.npmjs.com/cli/v11/commands/npm-doctor) | Tests registry connectivity, permissions and cache checksums. | RuntimeTriage operates offline across Node and Python. It cannot diagnose a registry outage, cache corruption or authorization failure. |
| [envinfo](https://github.com/tabrindle/envinfo) | Collects broad environment inventories for bug reports in text, Markdown and JSON. | RuntimeTriage has narrower inventory coverage. It attaches a stable rule and expected condition to evidence and avoids printing private paths or variable names. |
| [Existing DevTrace CLI](https://github.com/BiswajitP08/devtrace/blob/8999a27aecf7c9efd385c8b9fa7ce77a9069deb5/README.md) | Snapshots, comparisons, log analysis and optional AI or repair functions. | This CLI focuses on current declarations, matrix compatibility and no stored history. It cannot compare yesterday's machine or interpret arbitrary stack traces. The two commands now have distinct names. |

## Evidence for product decisions

- The conflict fixture produced 231 lines in full terminal mode and 13 in summary mode on the same Windows host. The summary retained all errors, warnings and unknowns with source and evidence. Use `explain` for detailed remediation.
- The mixed project fixture has four compatible matrix legs. In the conflict fixture, only the Node 18 leg violates the declared range. The beta left 60 of 109 CI findings unresolved on public samples. See [the cause breakdown](CI_AUDIT.md).
- The [sample](VALIDATION.md) exposed an unreadable Python requirement in Black and a package-manager severity problem in TypeScript. Both cases informed regression tests. Seven missing-manager errors were host-specific. No repository defect is implied.
- A user-managed Python interpreter on PATH remained unverified in all ten Python projects. Safer static metadata lookup is an important next step. Avoid treating unverified versions as matches.
