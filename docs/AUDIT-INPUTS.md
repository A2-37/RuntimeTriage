# Configuration and version audit

Reviewed the existing input readers and numeric range engine independently. Rule-level callers and platform execution are covered in the accompanying release audit. Tests here use synthetic fixtures and standard Go tooling.

| Rules | Confirmed behavior | Correction and evidence |
| --- | --- | --- |
| CFG001, JS002, JS003 | A comment-only line or an inline comment in a valid `.nvmrc` discarded the version. Ignorable reserved settings also hid the pin. | Read the one non-comment selection. Accept inert key/value settings with unique keys. Reject multiple selections and duplicate reserved keys. |
| CFG001, JS002, JS003, JS005, JS006 | An unsupported package manager field or a non-string sibling in `engines` discarded valid Node or manager metadata. | Retain independent valid settings and report `CFG001` for the unsupported field. Invalid JSON and duplicate object keys still invalidate that object. |
| CFG001, PY002, PY006, CI001 | An unrelated TOML multiline string hid a valid Python requirement. `psf/black` in the public validation sample uses multiline values. Valid quoted keys and simple dotted keys also escaped detection. | Skip unrelated quoted bodies and container values. Canonicalize the recognized simple dotted and quoted names. Regression tests include fake table headers inside multiline strings and an unclosed string. |
| PY002, PY006, CI001 | Poetry's `^3.9`, `~3.11`, wildcard and alternative constraints could not be compared. A formal PEP 440 requirement and a pin file need different grammars. | Added source-specific numeric parsers for Poetry, PEP 440 and pins. Poetry's lock metadata repeats the root requirement. Version tests cover range endpoints, alternatives, exact Poetry versions and unsupported input. |
| JS004 | Lockfile discovery classified both Bun lockfile formats by the same manager. | Keep the names distinct for presentation and retain the manager compatibility information. The rule audit covers whether the coexistence of these files merits a warning. |
| CFG001, ENV001 | The dotenv reader rejected commonplace escaped or multiline quotes. A malformed file could retain already-parsed required names or values. | Parse quoted values with small bounded state and commit each environment file only after successful parsing. Embedded lines cannot create other required keys. Empty, present and missing stay distinct. |
| CI001 | Unquoted decimals can lose trailing zeroes under YAML numeric coercion. Static matrix bracket references were unresolved. `setup-python` action inputs use semver, as do `setup-node` inputs. | Report ambiguous numeric scalars as unresolved and accept static `matrix['key']` references. Dynamic indexes stay unresolved. Use semver action constraints against language-specific project ranges in the CI rule. |

## Verification

`go fmt`, `go vet`, fresh coverage tests and Windows AMD64 race tests passed for `internal/config` and `internal/version`. The fresh run recorded 96 passing tests and subtests across those packages. Statement coverage was 93.4% for configuration and 99.0% for version parsing.

Config-only scans with an isolated PATH reported `CFG001 PASS` for Black and Poetry. Black recovered `requires-python >=3.11`. Poetry's project, Poetry dependency and lockfile constraints intersected, giving `PY006 PASS`. No repository scripts ran.

## Remaining limits

- TOML is a selected-field reader. It does not model all inline tables, escaped keys, dynamically generated requirements or every malformed document. `CFG001` cannot establish full file validity.
- An otherwise valid package manager declaration may use a URL, build-suffixed version or an unsupported manager. Nearby package metadata and a stable numeric observation are separate evidence.
- Dotenv checks syntactic presence. Expansion, shell code, load order and other environment files remain outside the comparison. Applications select their own precedence when both sources exist.
- Prereleases, epochs, implementation-specific versions, aliases and nonnumeric declarations remain unresolved. The range model compares stable three-component releases.
- Dynamic matrices, matrix includes and excludes, version files, runtime selection inside scripts, YAML merge keys and reusable workflows remain unresolved. GitHub Actions runtime behavior still needs hosted validation.

## References

- nvm documents comments and reserved key/value syntax in `.nvmrc`. [nvm README](https://github.com/nvm-sh/nvm#nvmrc)
- TOML specifies dotted keys, quoted keys and multiline strings. [TOML 1.0.0 specification](https://toml.io/en/v1.0.0)
- Poetry documents caret, tilde and other dependency constraints. Its locker writes the root Python constraint into metadata. [Dependency specification](https://python-poetry.org/docs/dependency-specification/) · [Poetry locker](https://github.com/python-poetry/poetry/blob/main/src/poetry/packages/locker.py)
- Dotenv documents comments, quoting and multiline values. [dotenv rules](https://github.com/motdotla/dotenv#rules) · [dotenv multiline values](https://github.com/motdotla/dotenv#multiline-values)
- The Python setup action documents semver range syntax and the workflow documentation shows GitHub expression indexing. [setup-python advanced usage](https://github.com/actions/setup-python/blob/main/docs/advanced-usage.md#using-the-python-version-input) · [GitHub Actions expressions](https://docs.github.com/en/actions/learn-github-actions/expressions)
