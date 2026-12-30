# RuntimeTriage 0.1.0-beta.2

## A reusable check for Python, JavaScript and TypeScript projects

Beta 2 adds a [GitHub Action](ACTION.md) that downloads the CLI, verifies its checksum and GitHub build attestation, then scans one workspace directory. No separate RuntimeTriage installation or Go toolchain is required on the runner. The command-line diagnostic rules and exit codes remain compatible with [beta 1](https://github.com/CristianFPS101/RuntimeTriage/releases/tag/v0.1.0-beta.1).

```yaml
permissions:
  contents: read
jobs:
  diagnose:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1
        with:
          persist-credentials: false
      - uses: CristianFPS101/RuntimeTriage@0988dae1605e5d1821d486d7d3f6546ebddd9efb
        with:
          path: '.'
          mode: report
```

Add these jobs to a workflow with an appropriate trigger. The immutable Action pin defaults to the published beta 2 assets. Before publication, explicitly select `version: v0.1.0-beta.1` to test against the previous signed CLI.

- Start in report mode to review findings. Enforcement defaults to blocking confirmed errors. Configure `fail-on` to include warnings or unresolved results.
- Get per-state counts, a job summary, JSON and Markdown from the same scan. Report artifact uploads are disabled by default.
- Try the [three synthetic projects](../examples/action/README.md) to see a compatible Python pin, a conflicting Node matrix and an unresolved TypeScript workflow. These are internal test inputs.
- Watch the [30-second diagnostic walkthrough](DEMO.md) or join [Discussions](https://github.com/CristianFPS101/RuntimeTriage/discussions/7).

## Verification and limitations

The release process builds six executables twice and checks binary headers, Go metadata and SHA-256. A separate signing job verifies eight subjects against the same workflow and commit. Use [the verification instructions](RELEASE.md#verify-a-download) before running downloaded files. Keep the attestation bundle separate from the six binaries, `PROVENANCE.json` and `SHA256SUMS`.

Native checks target Linux AMD64, Windows AMD64 and macOS ARM64. Linux ARM64, Windows ARM64 and macOS AMD64 receive cross-build checks only. Native CI tests before the tag exists exercise the signed beta 1 CLI in the composite and run the new CLI directly. The postpublication matrix requires the beta 2 downloads and default Action input.

The Action requires Git, Node.js, GitHub CLI and network access. The scan itself stays local. An unsupported expression or unverified launcher can produce `UNKNOWN`. A successful report-mode job does not establish compatibility. RuntimeTriage does not run project scripts or change configuration. Review reports before sharing.
