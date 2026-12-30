# Check runtime requirements in GitHub Actions

The beta 2 candidate includes a composite Action. **Until the candidate is pushed, its commit is available only in the local checkout.** The [published beta 1](https://github.com/CristianFPS101/RuntimeTriage/releases/tag/v0.1.0-beta.1) contains the CLI only. The current Action intentionally runs that signed CLI. There is no dependency on an unpublished beta 2 binary or tag.

## Install

Once the Action commit is available on GitHub, copy one of the workflows below into your repository’s `.github/workflows/`. Add any runtime setup your project needs before the scan. Start in report mode. Change to enforcement after reviewing a run. No Go toolchain, separate token or package installation is required. The Action downloads a verified binary into runner temporary storage.

The examples pin [checkout v7.0.1](https://github.com/actions/checkout/tree/3d3c42e5aac5ba805825da76410c181273ba90b1) and the reviewed Action source commit. Verify both references before use. This candidate’s own [CI](../.github/workflows/ci.yml) uses `./` to exercise the checked-out source. For downstream checks use the external pinned Action. Running `./` from an unrelated or untrusted checkout would execute that repository’s code.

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
      - uses: CristianFPS101/RuntimeTriage@967428f7644f8ca13b822f56494e7bfa8c95d19c
        id: runtime
        with:
          path: '.'
          mode: report
          version: v0.1.0-beta.1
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
        os: [ubuntu-24.04, windows-2025, macos-15]
    runs-on: ${{ matrix.os }}
    timeout-minutes: 10
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1
        with:
          persist-credentials: false
      - uses: CristianFPS101/RuntimeTriage@967428f7644f8ca13b822f56494e7bfa8c95d19c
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
| `version` | `v0.1.0-beta.1` | Only this reviewed CLI release is accepted. Mutable refs, other versions and arbitrary URLs fail before download. |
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

Use GitHub.com-hosted runners with trusted Node.js 22+ and a current GitHub CLI supporting `gh attestation verify` with the flags in [the verifier](../action/scan.cjs). The Windows integration used Node 26.15.0 and gh 2.108.0. The runner image, temporary directory, environment, PATH and preceding steps must be trusted. Keep the checkout unchanged during the scan. Do not run dependency scripts or add project directories to PATH first.

The Action selects Windows, Linux or macOS and x64 or ARM64 using the runner OS and architecture. It checks the pinned SHA-256 and uses the signed [bundle](../action/beta1.jsonl) from [the release run](https://github.com/CristianFPS101/RuntimeTriage/actions/runs/52676035146) to check repository, signer workflow, source and signer commit, main ref and hosted builder. A failed check stops execution. Verification can require network access to trust roots. Downloads are limited to 32 MiB and 90 seconds. Verification and scanning have 60 and 120 second limits. The CLI JSON output limit is 32 MiB.

The Action needs GitHub release and asset endpoints. It requests no GitHub token. The optional upload uses [upload-artifact v7.0.2](https://github.com/actions/upload-artifact/tree/cf430e030ddbb5b0abf93d22962f4752f3646cd9). Enterprise Server, containers and self-hosted runners are unverified. Native candidate jobs target Linux x64, Windows x64 and macOS ARM64. Only the Windows x64 Action implementation has run locally. Target selection tests and binary attestations do not run other architectures.

## Recheck or update the pin

Run `node --test action/scan.test.cjs` for local unit tests. Set `RT_TEST_BINARY` to the absolute path of the matching published binary for real integration checks, or `RT_TEST_LIVE=1` for a release download. Without either setting the signed CLI integration test is explicitly skipped.

For a new CLI, verify a published release independently first. Check the immutable source commit, hosted workflow identity, all six subject digests and attestations against GitHub. Replace the bundle with the public signed bundle only. Update the constants, hashes, bundle filename, tests, metadata default and documentation together. Rerun the native matrix. Do not point the Action at the binary built by its own pending release.

See [GitHub’s composite metadata reference](https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax), [workflow commands](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands) and [attestation verification flags](https://cli.github.com/manual/gh_attestation_verify).
