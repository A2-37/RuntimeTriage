# Preparing a release

The current source defaults to `0.1.0-beta.2`. See the [release notes](BETA2.md). Use a fresh output directory for each build. The download examples below use beta 2.

Beta 2 uses Git tag `v0.1.0-beta.2` and binary version `0.1.0-beta.2`. From the repository root, use Go 1.27.5 to reproduce the release workflow. Build from the same source revision and use the same version for both commands.

## Native checks and cross-compilation

The [CI workflow](../.github/workflows/ci.yml) verifies runner architecture, Go host and target before native tests, race detection and CLI execution. It checks the version string and deliberately failing JS003 fixture on each host. The manual artifact job depends on these checks for the triggering commit.

| Native runner | Expected Go target |
| --- | --- |
| ubuntu-24.04 | linux/amd64 |
| windows-2025 | windows/amd64 |
| macos-26 | darwin/arm64 |

The native checks build from source on each runner. A separate Linux job builds all six downloadable targets. Its header and digest checks do not execute those artifacts. See [runner labels](https://docs.github.com/en/actions/reference/runners/github-hosted-runners) and [local evidence](VERIFICATION.md).

## Rebuild locally

```sh
go run ./tools/release
go run ./tools/release -verify
```

The builder cross-compiles Windows, Linux and macOS for AMD64 and ARM64 with cgo disabled. It trims local paths, excludes VCS metadata and retains Go's content-based build ID. It sets the baseline architecture feature level and embeds the release version. It verifies binary formats, architectures and checksums before moving the verified files into `dist/`.

The output directory must be new. Use `-out dist-rebuild` to build again without overwriting an earlier set. Compare the two `SHA256SUMS` files byte for byte. To prepare a different version, use `-version 0.2.0` in both commands and update the documented default for the next release.

On Linux, verify independently with `sha256sum -c SHA256SUMS` from the artifact directory. On macOS, use `shasum -a 256 -c SHA256SUMS`. On Windows, compare the manifest entries with `Get-FileHash -Algorithm SHA256` or run the portable `-verify` command. Trust the manifest only when it comes from an authenticated release source. A checksum detects corruption and does not authenticate the publisher.

The release workflow runs on manual dispatch. It builds twice, compares manifests and uploads the six binaries, provenance and checksum manifest as the `runtimetriage-release` workflow artifact. Download the artifact before it expires. ZIP downloads may lose executable permissions. On Linux and macOS, restore the executable bit with `chmod +x <binary>`. [Release workflow](../.github/workflows/release.yml) · [GitHub artifact permissions](https://github.com/actions/upload-artifact#permission-loss)

## Build provenance

`PROVENANCE.json` contains the release version, toolchain, build settings, targets and SHA-256 of the source inventory. The inventory is the ordered list of SHA-256, two spaces, slash-relative filename and a newline for each input. The builder walks go.mod, cmd/runtimetriage, internal and tools/release in that order. It includes all non-test Go sources, including platform-specific files, in lexical order within each tree. Use LF line endings. Tests, documents and generated outputs do not affect the source digest. Update this inventory before introducing embedded assets or external modules.

`-verify` checks the seven SHA-256 entries, six architectures, embedded Go build information and local source digest. Run it from the matching source tree. For independent file integrity checks without source, use the OS commands above. A locally regenerated manifest cannot establish provenance against tampering by its author.

## Hosted signing

Default dispatch has read-only repository access. A separate job can request a public build attestation only on the default branch of a public repository when the maintainer explicitly enables `attest`. That job downloads and rechecks the artifact. It has restricted OIDC and attestation write permissions and runs no checkout or repository scripts. Storage records are disabled. Review the implications of sending public attestations before authorizing this step. This workflow does not publish a GitHub Release or registry package.

## Verify a download

Download `attestation.jsonl` and use a current GitHub CLI with attestation verification support. In a separate trusted checkout, resolve the release tag to its full commit. Set `file` to the exact filename you downloaded. The example uses Linux AMD64.

```sh
repo=CristianFPS101/RuntimeTriage
file=runtimetriage_0.1.0-beta.2_linux_amd64
commit=$(git rev-parse 'v0.1.0-beta.2^{commit}') || exit 1
awk -v file="$file" '$2 == file {print}' SHA256SUMS | sha256sum -c - || exit 1
gh attestation verify "$file" --bundle attestation.jsonl --repo "$repo" --deny-self-hosted-runners \
  --signer-workflow "$repo/.github/workflows/release.yml" \
  --source-ref refs/heads/main --source-digest "$commit" --signer-digest "$commit"
```

On macOS use `shasum -a 256 -c -` in the same pipeline. On Windows, run `Get-FileHash .\runtimetriage_0.1.0-beta.2_windows_amd64.exe -Algorithm SHA256` and compare the entire hash with the matching filename in `SHA256SUMS`. Run the same GitHub CLI verification using the chosen file and full commit ID. Stop on any mismatch or failed verification.

Keep `attestation.jsonl` outside the eight-file verification directory. The bundle is the proof for the signed subjects. It cannot be its own subject. Check all six Action pins with `node action/check-release.cjs DIR attestation.jsonl COMMIT_SHA`.

The signed workflow checks all eight files, including `SHA256SUMS` and `PROVENANCE.json`, against its signing bundle, workflow, branch and source commit. To check a full download independently, repeat the GitHub CLI command for each file. In a checkout at the release tag, run `go run ./tools/release -verify -out DIR` on a directory containing exactly the eight files. See [GitHub's attestation guide](https://docs.github.com/en/actions/how-tos/secure-your-work/use-artifact-attestations/use-artifact-attestations) and the [verification flags](https://cli.github.com/manual/gh_attestation_verify).

## Before publishing

- Confirm the target is [CristianFPS101/RuntimeTriage](https://github.com/CristianFPS101/RuntimeTriage) and review the [launch checklist](LAUNCH.md).
- Require all native tests, both builds and every attestation verification to pass for the same commit.
- Verify the downloaded files independently. Record which exact binaries ran on real hosts.
- Review release notes, license, checksums and installation instructions before tagging.
- Publish only the approved prerelease, then test the public downloads.
