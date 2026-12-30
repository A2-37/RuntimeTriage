# RuntimeTriage public beta launch checklist

Target repository is `CristianFPS101/RuntimeTriage`. Default branch is `main`. The prerelease tag is `v0.1.0-beta.1`. The executable is `runtimetriage` and the module is `github.com/CristianFPS101/RuntimeTriage`.

## GitHub metadata

**Description**

Read-only CLI for diagnosing Python, Node.js, PATH, package manager and GitHub Actions version conflicts. Runs locally with evidence for each finding.

**Topics**

`go` `cli` `developer-tools` `diagnostics` `local-first` `python` `nodejs` `typescript` `github-actions` `environment-variables` `monorepo`

**License** MIT. Confirm the license holder and maintainer details before publication.

## Local checks

- [x] Check the connected GitHub login, repository path and [name](NAMING.md).
- [x] Align the module, binary, version, generated names, templates and instructions.
- [x] Audit the [68 earlier CI unknowns](CI_AUDIT.md) and rerun pinned samples.
- [x] Run tests, race checks, vet, workflow lint and native Windows smoke checks.
- [x] Verify binary headers, source metadata, SHA-256 and a second same-host build.
- [x] Prepare [release notes](RELEASE_NOTES.md), [20 issue drafts](ISSUES.md), a [demo](DEMO.md) and an [announcement](ANNOUNCEMENT.md).
- [x] Check the staged source for secrets, machine-specific paths and generated files. Verify the release against an export of the index.

## GitHub checks

- [x] Verify public repository visibility, description, MIT license, 11 topics and noreply commit identity.
- [x] Clone the public repository, build, install and test the documented examples.
- [x] Confirm the [first native CI run](https://github.com/CristianFPS101/RuntimeTriage/actions/runs/52673658779) passed on three hosts.

## Prerelease checklist

Use the Actions run and release page as the record for the exact revision. Complete each check before moving to the next.

1. Confirm publication approval. Dispatch the artifact workflow on the reviewed main commit with public build attestations enabled.
2. Check the three native jobs, both builds, six executable headers, independent SHA-256 verification and all eight attestation subjects. Stop on failure.
3. Match the downloaded files to the reviewed source and the hosted manifest. Point the tag directly at that revision.
4. Publish a GitHub prerelease with the verified files, release notes, limitations and links to the run and commit. Leave announcements and issue posting separate.
5. Download the public assets. Compare hashes again, install on an available host, and record which packaged binaries ran.

Before inviting external reports, check private vulnerability reporting and repository policies separately. Keep the [announcement](ANNOUNCEMENT.md) and [issue drafts](ISSUES.md) unpublished until separately approved.
