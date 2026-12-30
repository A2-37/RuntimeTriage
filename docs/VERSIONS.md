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
