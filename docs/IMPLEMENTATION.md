# RuntimeTriage 0.1.0-beta.1 implementation checklist

Goal is a read-only Go CLI with safe, reproducible diagnostics. The [specification](ARCHITECTURE.md) defines package ownership and trust boundaries.

- [x] Check toolchain, name conflicts and competing tools. Record sources and distribution risks.
- [x] Test numeric constraints, malformed declarations and intentional CI matrices. Implement configuration readers and version comparisons.
- [x] Exercise bounded nested discovery, host inspection, untrusted input and privacy safeguards.
- [x] Register and test all rules. Run fixture scans and verify explanations, statuses, evidence and exit codes.
- [x] Test CLI, three output formats, Unicode paths and no writes. Review release and contributor documentation.
- [x] Run formatting, vet, tests, race detector, coverage and build. Verify six binaries, checksums and native Windows AMD64 smoke tests. Record verification limits.

See the [verification report](VERIFICATION.md) for measured results, the two skipped symlink tests and untested runtime targets.

Publishing, signing and package registry registration remain outside this local build.

## Public release preparation

- [x] Recheck RuntimeTriage across public registries, rename the command and set the canonical module and local origin.
- [x] Reproduce the baseline and audit each rule. Add and run regressions for confirmed defects.
- [x] Validate scope detection, timing and actionable findings against pinned public configurations.
- [x] Compare capabilities, refresh installation and examples, and define 20 contribution tasks.
- [x] Verify workflows locally, check build provenance, compare two release builds and review source-control exclusions.
- [x] Classify the 68 baseline CI unknowns, test improvements and record the remaining limits.
- [x] Draft the launch announcement, product demo and 20 independent contribution issues.
- [x] Verify [native source checks on three hosts](VERIFICATION.md) and the public repository.
- [x] Review all 20 proposed contributions and [shortlist six](ISSUES.md#first-contributions).
- [ ] Check the selected release revision, attestations and public downloads using the [launch checklist](LAUNCH.md).
