# RuntimeTriage 0.1.0-beta.1 release notes

These notes describe the published first beta. See the separate [beta 2 candidate notes](BETA2.md) for the unreleased GitHub Action.

First public beta. The release tag is `v0.1.0-beta.1`. The executable is `runtimetriage`. The Go module path is `github.com/CristianFPS101/RuntimeTriage`.

## What you can use

- Scan mixed Python and JavaScript or TypeScript projects. Inspect numeric version disagreements, environment declarations, manager availability, lockfiles and GitHub Actions matrices.
- Start with `runtimetriage scan --summary`. Follow a result with `runtimetriage explain RULE_ID`. JSON now includes safe, numbered project scopes and detected types. Existing findings and exit codes remain available.
- Compare formal Python constraints with Poetry, uv and local pins using the applicable grammar. CI setup action versions use semver.
- Review ambiguous evidence without forcing a false error. Linked package-manager metadata can produce a warning. Unsupported project or workflow expressions can produce UNKNOWN.
- Check explicitly required dotenv assignments for presence. The scanner skips reading .env when no required keys have been declared.
- Diagnose supported workflow environment references and root version files. The [CI audit](CI_AUDIT.md) accounts for all 68 earlier unknowns. Two now pass, six have no applicable requirement, and 60 still lack sufficient evidence.

## Compatibility and limits

The CLI supports Windows, Linux and macOS builds for AMD64 and ARM64. Native source tests and CLI smoke checks passed on Windows AMD64, Linux AMD64 and macOS ARM64. Windows ARM64, Linux ARM64 and macOS AMD64 have cross-build verification only. The downloads include a SHA-256 manifest and build provenance. GitHub attestations cover all eight files. The executables have no platform code-signing certificate or macOS notarization. Check [verification evidence](VERIFICATION.md) and [release instructions](RELEASE.md).

The public sample contained 24 projects and 121 configuration files. [Sample results](VALIDATION.md) include unresolved cases and scope limitations. The scanner intentionally avoids evaluating arbitrary YAML, wrappers, shell code or user-managed interpreter installations. It cannot infer every workflow's intended monorepo project.

Start with the [30-second demo](DEMO.md). For feedback, include a rule ID, platform and minimal synthetic configuration. Review reports for private information before sharing.
