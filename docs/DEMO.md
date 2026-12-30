# A version conflict in 30 seconds

From a trusted checkout, run `go build ./cmd/runtimetriage`. In PowerShell, use `.\runtimetriage.exe` in place of `./runtimetriage`.

### 1. Find the disagreement

```sh
./runtimetriage scan --path testdata/conflicts --summary --no-color
```

Two rows from the verified Windows AMD64 run follow. The fixture deliberately exits 1. Local tools can change the other rows.

```text
ERROR  JS003  Node.js declaration agreement  |  root / .nvmrc, package.json engines.node  |  .nvmrc >=18.0.0 <19.0.0. package.json engines.node >=20.0.0 <23.0.0
ERROR  CI001  CI runtime compatibility  |  workflow #1 line 12  |  node >=18.0.0 <19.0.0 compared with package.json engines.node >=20.0.0 <23.0.0
```

### 2. Check the evidence

[.nvmrc](../testdata/conflicts/.nvmrc) selects Node 18. [package.json](../testdata/conflicts/package.json) requires at least Node 20 and less than 23. The [workflow matrix](../testdata/conflicts/.github/workflows/test.yml) tries 18, 20 and 22. The last two legs satisfy the range.

### 3. Explain the rule

```sh
./runtimetriage explain JS003
```

```text
JS003 · Node.js declaration agreement

A runtime pin can disagree with engines.node.

Expected: All Node.js declarations share a possible release.
Limitations: Only supported numeric ranges are compared.
Remediation: Align .nvmrc, .node-version and package.json.
```

Decide which runtime versions the project intends to support before changing the pin or matrix. RuntimeTriage leaves the files untouched.
