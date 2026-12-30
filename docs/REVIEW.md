# Reviewing a contribution

Start with the smallest observable claim. A wrong version finding needs the declarations and observed state. A documentation change needs a runnable command and its expected exit code.

## Intake

1. Search open and closed issues, pull requests and [Discussions](https://github.com/CristianFPS101/RuntimeTriage/discussions). Link a duplicate to the best existing evidence. Keep beginner issues available for volunteers.
2. Direct usage questions to [troubleshooting](https://github.com/CristianFPS101/RuntimeTriage/discussions/categories/questions-and-troubleshooting). For a proposal, ask for one concrete conflict, expected rule state and a counterexample. Move a confirmed problem to an issue with the reporter’s knowledge.
3. Ask for version, OS/CPU, command, rule ID, observed and expected states, exit status and a minimal synthetic fixture. Keep usernames, paths, secrets, environment values and raw logs out of public threads. Follow [SECURITY.md](../SECURITY.md) for sensitive reports.
4. Reproduce with the released CLI on synthetic data in a temporary directory. Record the exact version, test command, observed state and confidence. If reproduction fails, say what differed. Treat incomplete evidence as unresolved.

## Pull request checks

- Record the base and head SHAs. Inspect the diff before running code. Review workflows, scripts, fixtures, links, submodules, unusual file types and dependency changes. Never run an untrusted checkout with write credentials, deployment keys or host secrets. Use isolated disposable environments for external code.
- For a diagnostic change, reproduce the failing case on the base. Require tests for the fix, a compatible configuration and missing evidence. Check rule IDs, severity, confidence, evidence, remediation and JSON compatibility. Re-run the fixture on the proposed head.
- Review privacy and execution boundaries. Try a linked directory, an untrusted local executable, malicious configuration, a secret canary and a Unicode path as relevant. Check for unexpected writes or network calls.
- Follow [the contributor checks](../CONTRIBUTING.md#run-local-checks). For Action changes, run the [signed CLI integration](ACTION.md#recheck-or-update-the-pin) and review the exact external Action SHAs and job permissions. Require hosted evidence for the changed platforms. Record skipped checks explicitly.
- Test docs examples against the stated release. Check that links and quoted output are accurate. Prefer a focused change that a new contributor can maintain.

## Decision and follow-up

Draft the review with the observed behavior, reproduction, result, and any blocking concern tied to a file or line. Separate optional suggestions from required changes. Give credit only for real work. Request maintainer approval before posting a response, issuing a public review or merging. Recheck the head SHA after every update and require fresh green checks. Never merge solely to increase activity.

After an approved merge, link the regression test and document whether the fix is available in a release. Close a bug as resolved only with supporting evidence. If a report contains sensitive material, follow the private reporting process instead of quoting it back.
