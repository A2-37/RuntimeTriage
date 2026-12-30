# RuntimeTriage 0.1.0-beta.2 candidate

**Unreleased.** [Beta 1](https://github.com/CristianFPS101/RuntimeTriage/releases/tag/v0.1.0-beta.1) remains the published CLI. Its binaries, checksums and Git tag are unchanged.

## Release notes

This candidate introduces a [reusable GitHub Action](ACTION.md) for comparing project requirements, local tools and GitHub Actions runtime declarations. Choose a project directory, collect counts and reports, and decide whether warnings or insufficient evidence should block a job. Start with `mode: report`. Optional uploads run before the configured policy is applied.

The Action uses the signed beta 1 CLI. Each download must match a pinned SHA-256 and GitHub build attestation for the approved source and workflow. The beta 2 CLI keeps the existing rules, exit codes and supported configuration subset. This release does not add runtime or YAML syntax support.

The [review workflow](REVIEW.md) covers reproducible fixtures, untrusted contributions and privacy. The [community board](https://github.com/CristianFPS101/RuntimeTriage/discussions) accepts troubleshooting questions and suggestions.

## Local evidence

The Windows AMD64 candidate passed formatting, vet, standard Go tests, race detection and build. Total Go statement coverage was 89.0%, with 95.9% in the rules package. The Windows candidate reproduced JS003 and exit 1 on `testdata/conflicts`. Two local builds produced identical bytes for the six binaries, checksum file and build metadata. Verify the exact hosted release commit separately.

The Action’s Node suite passed on Windows AMD64, including a genuine CLI download, independent digest and attestation validation, malformed input, missing configuration, thresholds, a directory swap and command-shaped paths. The workflow files passed actionlint. The signed subject checks ran against all six beta 1 executables. Only the Windows AMD64 executable was run here.

## Publication checklist

- [ ] Obtain approval for the source push. Verify the remote commit, author privacy and changed files. Run the native Linux x64, Windows x64 and macOS ARM64 jobs on that exact commit. Check the composite’s outputs, intentional policy failure, summary and artifact contents.
- [ ] On the reviewed commit, run [Prepare beta artifacts](../.github/workflows/release.yml) with public attestations disabled for the dry run. Inspect six headers, the seven checksum entries, both builds and `PROVENANCE.json`. Compare with the local candidate using the same toolchain.
- [ ] After release approval, confirm the default branch SHA, then authorize the workflow’s public attestation step. Verify all eight subjects against that SHA, source ref and hosted workflow. Keep signed evidence and checksum verification results.
- [ ] Obtain explicit approval for tag `v0.1.0-beta.2` and the GitHub prerelease. Confirm the tag does not exist. Tag the exact verified commit and attach only the verified files. Preserve beta 1.
- [ ] Check all public downloads, attestations and a clean installation. Update default download links and examples only when they resolve. Smoke-test the published Action from a separate checkout. Keep distribution submissions, announcements and media publication separately approved.

## Marketplace checklist

Publishing a release and listing an Action are separate decisions. Review [GitHub’s requirements](https://docs.github.com/en/actions/how-tos/create-and-publish-actions/publish-in-github-marketplace) immediately before submission.

- [ ] Confirm a public repository, one root `action.yml`, MIT license, clear description, category, support links and valid branding. Confirm the name is available and complies with account, category and reserved-name rules.
- [ ] Verify immutable third-party Action pins, fine-grained permissions, trusted runner requirements, privacy notes, examples and all supported native checks. Review compiled artifacts and bundle origin.
- [ ] Confirm eligibility, repository permissions and any terms with the owner. Get separate approval for Marketplace listing and any agreement. Do not claim a verified creator badge.
- [ ] Preview the listing and release link. Confirm an external workflow can use the reviewed SHA. Check the listing after authorized publication. Keep older pins resolvable.
