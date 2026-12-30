# Reproduce the terminal recording

[Watch or download the MP4](media/runtimetriage.mp4) · [GIF preview](media/runtimetriage.gif)

The 30-second silent terminal recording shows the Windows AMD64 beta 1 CLI with Node 26.15.0. It captures real command output inside an isolated terminal renderer. The captions and exit indicators were added for readability. The final PASS indicator comes from the JSON report, because summary mode omits individual passing checks.

In a new, empty scratch directory with Node 26 and RuntimeTriage on PATH, use PowerShell 7.

```powershell
Set-Content package.json '{"engines":{"node":">=24 <27"}}'
Set-Content .nvmrc 18
node --version
runtimetriage scan --summary
Set-Content .nvmrc 26
runtimetriage scan --summary
(runtimetriage scan --json | ConvertFrom-Json).findings | Where-Object id -eq 'JS003'
```

Before the change, the pin and engine range cannot agree. Afterward JS003 passes. Local version checks depend on the executable that can be verified on the host. Other host findings can still affect the exit status.

## Separate CI matrix example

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
