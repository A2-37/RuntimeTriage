# Check runtime requirements in GitHub Actions

The composite Action runs one signed CLI scan and produces a job summary, JSON and Markdown. The default CLI is `v0.1.0-beta.2`. To use the previous engine with the same Action, select `version: v0.1.0-beta.1`. The old beta 1 Git tag has no Action metadata.

## Install

Copy one of the workflows below into your repository’s `.github/workflows/`. Add any runtime setup your project needs before the scan. Start in report mode. Change to enforcement after reviewing a run. No Go toolchain, separate token or package installation is required. The Action downloads a verified binary into runner temporary storage.

The examples pin [checkout v7.0.1](https://github.com/actions/checkout/tree/3d3c42e5aac5ba805825da76410c181273ba90b1) and the reviewed Action source commit. Verify both references before use. The repository’s [CI](../.github/workflows/ci.yml) uses `./` to exercise the checked-out source. For downstream checks use the external pinned Action. Running `./` from an unrelated or untrusted checkout would execute that repository’s code.

### Pull request report

```yaml
name: Runtime requirements
on: [pull_request]
permissions:
  contents: read
jobs:
  diagnose:
    runs-on: ubuntu-24.04
    timeout-minutes: 10
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1
        with:
          persist-credentials: false
      - uses: CristianFPS101/RuntimeTriage@0988dae1605e5d1821d486d7d3f6546ebddd9efb
        id: runtime
        with:
          path: '.'
          mode: report
          version: v0.1.0-beta.2
      - name: Require a recognized project
        if: steps.runtime.outputs.projects == '0'
        shell: bash
        run: exit 1
```

### Enforce on three hosts and keep reports

Use a real project directory in place of `apps/web`. Report uploads are optional. Review the [privacy guidance](PRIVACY.md) first.

```yaml
name: Runtime compatibility
on: [workflow_dispatch]
permissions:
  contents: read
jobs:
  check:
    strategy:
      fail-fast: false
      matrix:
        os: [ubuntu-24.04, windows-2025, macos-26]
    runs-on: ${{ matrix.os }}
    timeout-minutes: 10
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1
        with:
          persist-credentials: false
      - uses: CristianFPS101/RuntimeTriage@0988dae1605e5d1821d486d7d3f6546ebddd9efb
        with:
          path: 'apps/web'
          fail-on: error
          mode: enforce
          upload-artifact: 'true'
```

## Inputs

| Input | Default | Meaning |
| --- | --- | --- |
| `path` | `.` | Existing directory under the checkout. Spaces and Unicode work. Absolute paths, links, traversal segments and control characters fail. |
| `version` | `v0.1.0-beta.2` | Both beta 2 and `v0.1.0-beta.1` are pinned. Mutable refs, other versions and arbitrary URLs fail before download. |
| `mode` | `enforce` | `report` permits completed scans regardless of findings. `enforce` applies the selected threshold after optional upload. |
| `fail-on` | `error` | `error` blocks ERROR. `warning` adds WARNING. `unknown` adds UNKNOWN to both. `never` permits every diagnostic state. |
| `upload-artifact` | `'false'` | Set to `'true'` to retain report.json and report.md in a uniquely named GitHub artifact for seven days, subject to repository policy. |

Use lowercase values. PASS and SKIPPED never count against a threshold. UNKNOWN means the available evidence cannot settle the question. For example, a malformed manifest can produce CFG001 UNKNOWN. A missing directory is an input failure. An existing directory without a recognized project reports zero projects and can still have host findings.

The CLI uses exit 1 for confirmed errors. The Action reads that report before deciding whether to block. Invalid inputs, download or verification failure, unsuccessful scans with no valid report, report write errors and requested upload failures fail in both modes. A passing job alone cannot establish that every check was resolved.

## Outputs and data handling

All outputs are strings. Read `steps.runtime.outputs.errors` when the step ID is `runtime`. Use environment variables when passing outputs to a shell. The files exist only on that runner unless uploaded. Read completed reports after a policy failure with a subsequent `if: always()` step and check that the path is nonempty.

| Output | Value |
| --- | --- |
| `projects` | Detected project scopes |
| `errors`, `warnings`, `unknown`, `passed`, `skipped` | Finding counts by state |
| `blocked` | `true` when the diagnostic policy blocks a completed scan, otherwise `false` |
| `json-path`, `markdown-path` | Runner-local paths to the two reports derived from one scan |
| `artifact-id` | GitHub’s upload ID when enabled and successful, otherwise empty |

The job summary lists counts and up to 20 validated rule IDs and states. Full reports include evidence and remediation. The Action does not print raw scan output or signed URLs. Treat artifacts as potentially sensitive. Do not expose production secrets to jobs inspecting untrusted pull requests. Use `pull_request` and read-only permissions. Avoid privileged checkouts or `pull_request_target` for this use.

## Trust and platform limits

Use GitHub.com-hosted runners with trusted Git, Node.js 22+ and a current GitHub CLI supporting `gh attestation verify` with the flags in [the verifier](../action/scan.cjs). The Windows integration used Node 26.15.0 and gh 2.108.0. The runner image, temporary directory, environment, PATH and preceding steps must be trusted. Keep the checkout unchanged during the scan. Do not run dependency scripts or add project directories to PATH first.

The Action selects Windows, Linux or macOS on x64 or ARM64. It checks an embedded SHA-256 for the binary. For beta 2, Git resolves the public release tag independently of the downloaded `attestation.jsonl`. GitHub CLI verifies the signed subject, repository, release workflow, hosted builder and main ref. Both signer and source must match the tag commit. Beta 1 uses its [archived bundle](../action/beta1.jsonl) and fixed commit. A failed check stops execution.

Network access is required for the release, GitHub asset CDN, Git tag lookup and possibly trust roots. The limits are 32 MiB per executable, 256 KiB per downloaded bundle, 90 seconds per download, 30 seconds for Git, 60 seconds for attestation verification, 120 seconds for scanning and 32 MiB for JSON.

The Action needs GitHub release and asset endpoints. It requests no GitHub token. The optional upload uses [upload-artifact v7.0.2](https://github.com/actions/upload-artifact/tree/cf430e030ddbb5b0abf93d22962f4752f3646cd9). Enterprise Server, containers and self-hosted runners are unverified. Native jobs target Linux x64, Windows x64 and macOS ARM64. Target selection tests and binary attestations do not run other architectures.

## Recheck or update the pin

Run `node --test action/scan.test.cjs` for the offline unit tests. For live integration set `RT_TEST_LIVE=1` and `RT_TEST_VERSION=v0.1.0-beta.2`. To test a downloaded executable, set `RT_TEST_BINARY` to its absolute path instead of enabling live downloads. Without either switch the integration test is skipped. The test harness defaults to the earlier beta 1 when no test version is set. Beta 2 still needs its public tag and signed bundle even with a local executable.

Before publishing a new CLI, build twice from a clean source, inspect all targets and review the digest pins. Run `node action/check-release.cjs dist`. The release workflow must reject any mismatch and independently verify all subjects. Prepublication CI explicitly selects the prior signed CLI while the new tag is absent. After publication dispatch CI with `require_published` enabled to verify the default pin and all three internal [examples](../examples/action/README.md). Never infer external users from these tests.

See [GitHub’s composite metadata reference](https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax), [workflow commands](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands) and [attestation verification flags](https://cli.github.com/manual/gh_attestation_verify).
