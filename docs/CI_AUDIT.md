# CI001 analysis for v0.1.0-beta.1

The preceding local release reported 68 unresolved CI findings out of 109. We reran its packaged Windows AMD64 binary and the beta on the same 121 configuration files from 24 pinned repositories. No downloaded repository scripts ran. All 109 results remained in the same repository and workflow order. All 41 previously resolved or inapplicable states stayed unchanged.

| State | Before | Beta |
| --- | ---: | ---: |
| PASS | 29 | 31 |
| SKIPPED | 12 | 18 |
| UNKNOWN | 68 | 60 |
| ERROR or WARNING | 0 | 0 |

## What changed

Each of the 68 original findings has one primary cause in the [row-level ledger](../tools/validation/ci-unknowns.csv). A line can have multiple obstacles. Conditional execution takes precedence over version parsing. A blank line number means the document could not be parsed safely. The source column links to the original public file and line when available. Some beta line numbers point more precisely to the version input.

| Primary cause | Count | Beta result and evidence |
| --- | ---: | --- |
| Conditional job or setup step | 19 | UNKNOWN. Event data, job outputs or conditions determine whether it runs. Three of the TypeScript cases also use a moving alias. |
| Moving Node release alias | 17 | UNKNOWN. An offline scan cannot assign a fixed version to `lts/*`. |
| Version file or checkout not verified | 7 | UNKNOWN. Five workflow setups lack an immediately preceding supported root checkout. Two reference pyproject.toml through setup-python. The scanner does not simulate the action’s TOML selection logic. |
| Direct literal workflow environment reference | 6 | SKIPPED. Six jQuery steps selected a literal version. The sampled package.json contained no applicable Node version requirement. This is not evidence of compatibility. |
| Matrix with unsupported expansion | 4 | UNKNOWN. Requests excludes combinations. ESLint adds combinations. Flask and Click use include-only rows with multiple Python variants. |
| Non-unique runtime scope | 4 | UNKNOWN. Multiple React package scopes make the intended runtime requirement ambiguous. |
| Unsupported workflow structure | 4 | UNKNOWN. Two Black workflows use multiline plain values. The pytest and React documents use multiline flow lists. The scanner avoids interpreting an incomplete document. |
| Reusable workflow | 3 | UNKNOWN. Job-level calls delegate configuration to another file or repository. Scans never fetch their targets. |
| No version selected | 2 | UNKNOWN. Two Prettier steps configure caching without setting a Node version. Runner defaults vary. |
| Supported root .python-version | 2 | PASS. Two FastAPI steps select Python 3.11 through the root pin. Both pyproject.toml and uv.lock allow that series. |

**Eight findings gained a supported classification.** Six had nothing to compare. Two passed. No result became an error because an input was unavailable.

## Reliability boundary

The [workflow reader](../internal/config/workflow.go) accepts a direct literal environment reference using the most specific supported step, job or workflow scope. It declines dynamic values, malformed scopes and possible earlier mutations. It never reads a process variable as a substitute for an Actions context. Generated findings omit the key and value.

For a supported root runtime file, the [engine](../internal/engine/scan.go) reuses an existing declaration under the selected scan root. It never follows a YAML-supplied path. The [comparison rule](../internal/rules/runtime.go) requires an independent project constraint and never compares a pin with itself. An ambiguous project or incomplete lookup stays unresolved.

Regression coverage includes [scope precedence and unknown causes](../internal/config/workflow_beta_test.go), [root file checks and redaction](../internal/engine/ci_beta_test.go), and [nested projects, aliases and reason text](../internal/engine/ci_scope_test.go).

## Reproduction

Use the [validation instructions](VALIDATION.md) to run the separately invoked online fixture harness. It validates each downloaded file against its recorded SHA-256 and runs only the supplied local CLI. Compare `ci_states` and `ci_unknown` in its JSON output with the [Windows observations](../tools/validation/windows-amd64.json). Recheck the ledger against the linked sources if a parser change alters the number of matrix legs. Timings and host diagnostics can vary.
