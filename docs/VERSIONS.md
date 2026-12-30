# Version comparisons

RuntimeTriage compares stable numeric releases. A bare partial declaration such as
`20` or `3.11` selects that release series. A complete declaration such as
`22.14.0` selects one release. Comparisons against the installed version
require a complete numeric observation such as `20.19.0` or `v20.19.0`.

## Node.js and package managers

The supported subset includes `=`, `<`, `<=`, `>`, `>=`, `~`, `^`, numeric
prefix wildcards such as `20.x`, and space-separated hyphen ranges such as
`18.20 - 20.19`. Spaces join constraints and `||` separates alternatives.

For example, `^20.19.0 || >=22.12.0 <23` permits a 20.x release at or above
20.19.0 or a 22.x release at or above 22.12.0.

See [node-semver range grammar](https://github.com/npm/node-semver#range-grammar).

## Python

The supported subset includes `==`, `!=`, `<`, `<=`, `>`, `>=`, `~=`, and
release prefixes ending in `.*` with `==` or `!=`. Commas join constraints.
Python's explicit equality operator pads omitted components with zeros.
For example, `==3.11` matches `3.11.0`, while `==3.11.*` matches any 3.11
patch release. A bare `3.11` pin also matches the series.

See [PEP 440 version specifiers](https://peps.python.org/pep-0440/#version-specifiers).

### Which Python does pip use?

A `pip` command on PATH can belong to a different Python than the `python` command next to it. `PY004` reads the first line of the `pip` launcher, or the same line stored inside a Windows `pip.exe`, and compares it with the selected Python. It never runs `pip`.

The paths below are invented. `/opt/a/bin/python` is the first Python on PATH.

| Case | First line of the `pip` launcher | `PY004` | Evidence in the report |
| --- | --- | --- | --- |
| Direct match | `#!/opt/a/bin/python` | `PASS` | Launcher references selected Python |
| Direct mismatch | `#!/opt/b/bin/python3` | `WARNING` | Launcher references a different interpreter path |
| Dynamic wrapper | `#!/usr/bin/env python` | `UNKNOWN` | No comparable direct reference |

The report shows only the evidence text, never the paths.

- **`WARNING` is not an error.** The launcher names another path. That can be intended, and two paths can still lead to the same installation.
- **`UNKNOWN` is not a failure.** `env` picks a Python only when `pip` starts, so the file does not say which one. Version managers and shell wrappers are in the same position.
- **`SKIPPED`** means that no `pip` was found.

To check it yourself, ask the Python you intend to use. Do this only with an interpreter you installed and trust:

```sh
python -m pip --version
```

The answer names the `pip` in use, its folder and its Python version. The folder can contain your user name, so remove it before you share the output. If this is the Python you want, use `python -m pip` in place of `pip`. You do not need to install or change anything.

The three cases come from `TestPipLinkAndMultiplePython` in [probe_test.go](../internal/probe/probe_test.go), and the states from `TestPythonTools` in [rules_test.go](../internal/rules/rules_test.go). `runtimetriage explain PY004` prints the short version.

## Limits and evidence

Numeric pins in `.python-version`, `.nvmrc` and `.node-version` accept full or partial releases. A range in one of those files stays unresolved. PEP 440 declarations in pyproject.toml and uv.lock need an operator. Poetry's project and lockfile constraints also support numeric caret, tilde, wildcard and alternative expressions. See the [Poetry constraint syntax](https://python-poetry.org/docs/dependency-specification/). The [setup-python action](https://github.com/actions/setup-python/blob/main/docs/advanced-usage.md) accepts semver syntax, including x-ranges.

The parser leaves prereleases, build or local suffixes, epochs, post releases,
dynamic expressions, aliases such as `lts/*`, and unsupported syntax unresolved.
Limits are 1,024 bytes per declaration, 32 terms or alternatives per group,
and nine decimal digits per numeric component. RuntimeTriage displays normalized
numeric bounds from its parsed representation.

Version declarations conflict when their supported constraints have no stable
numeric release in common. The result describes the declarations. Availability
of any matching version is a separate question.
