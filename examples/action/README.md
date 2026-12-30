# RuntimeTriage Action examples

Each directory is an internal integration fixture with one project's declarations and a sample workflow. The nested workflows are scan inputs. They do not run as RuntimeTriage repository workflows. None of the fixtures requires dependencies or contains project scripts.

| Fixture | Configuration | Expected project findings |
| --- | --- | --- |
| [Python](python) | `requires-python` allows Python 3.11 and 3.12. The local pin and the CI version both select 3.12. | `PY006 PASS`, `CI001 PASS` |
| [JavaScript](javascript) | `.nvmrc` selects 18. The package requires Node 20 through 22. The CI matrix includes 18 and 20. | `JS003 ERROR`, `CI001 ERROR` for 18, `CI001 PASS` for 20 |
| [TypeScript](typescript) | The compiler config identifies a TypeScript project. The CI workflow reads its Node version from a repository variable. | `CI001 UNKNOWN` because the scan cannot resolve the variable from the files |

To exercise one of these configurations in your own repository, copy the contents of its directory into a test branch. Follow the [Action guide](../../docs/ACTION.md) to add the scan to a workflow. Pick a reviewed, published Action commit. Use `path: '.'` for the repository root or the relative path to a project directory. The Action fetches and verifies its pinned RuntimeTriage executable. Start with `mode: report` to review the findings before enforcing a threshold.

## Reproduce the findings locally

From the RuntimeTriage repository root, set `RT_TEST_BINARY` to the full path of a verified native executable. Run:

```sh
node examples/action/verify.cjs
```

The verifier checks project detection and specific diagnostic states. Other findings can vary with the local runtime and PATH. A passing CI version comparison indicates that the declared ranges overlap. Application tests still need to run.
