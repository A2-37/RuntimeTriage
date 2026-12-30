# GitHub Actions workflow diagnostics

RuntimeTriage reads static runtime declarations from `jobs.<job>.steps` in GitHub Actions YAML. It recognizes `actions/setup-node@ref` with `with.node-version` and `actions/setup-python@ref` with `with.python-version`. Declarations can use literal versions accepted by the [version parser](VERSIONS.md) or a direct reference such as `${{ matrix.node-version }}` to the same job’s literal matrix axis.

Both flow lists such as `[20, '22']` and block lists are supported. RuntimeTriage keeps all versions from the axis together for comparison with the project constraint. Independent jobs and matrix legs can intentionally use different versions.

```yaml
jobs:
  test:
    strategy:
      matrix:
        python-version: ['3.11', '3.13']
    runs-on: ubuntu-latest
    steps:
      - uses: actions/setup-python@v6
        with:
          python-version: ${{ matrix.python-version }}
```

RuntimeTriage can resolve direct `${{ env.NODE_VERSION }}` style references to literal versions. It uses step, job and workflow scope in that order. It leaves earlier steps that might change the environment unresolved. It never substitutes the scanner's process environment. See [GitHub's environment context](https://docs.github.com/en/actions/reference/workflows-and-actions/contexts#env-context).

After a supported root checkout, a setup action can select `.python-version`, `.nvmrc` or `.node-version` from the root. The action must immediately follow the checkout. A different ref, repository, path or sparse checkout is unresolved. Only names already discovered by the scan are available. RuntimeTriage never opens a path supplied by workflow YAML. A file cannot confirm its own compatibility.

Conditional setup jobs or steps, reusable workflow calls, dynamic expressions and moving release aliases remain unresolved. Matrix `include` and `exclude` can change which legs run and stay unresolved. YAML aliases, merge keys, multiline version strings, general flow maps, YAML escapes in target declarations and multiple YAML documents are outside the supported subset. Runtime selection inside shell commands, third-party actions, Docker images or runner images is outside scan scope. See the [CI cause analysis](CI_AUDIT.md).

Quote Python versions such as `'3.10'`. YAML can coerce unquoted decimals and lose trailing zeros. Ambiguous versions stay unresolved. The parser supports direct and static bracket references such as `${{ matrix['python-version'] }}`. Both setup actions use semver for the requested runtime. PEP 440 and Poetry requirements still apply to the project's Python declarations. A local pin alone does not constrain every leg of an intentional matrix.

The parser caps input at 512 KiB, 10,000 lines, 128 spaces of indentation, 128 values per axis and 32 levels of nesting. Unsupported structures can make an entire workflow unresolved. Reports use the workflow source and line number. Job names and raw workflow content stay out of reports.

See the official documentation for [GitHub Actions matrices](https://docs.github.com/en/actions/using-jobs/using-a-matrix-for-your-jobs), [setup-node](https://github.com/actions/setup-node), and [setup-python](https://github.com/actions/setup-python).
