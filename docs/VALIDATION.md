# Public configuration validation

## Result

The Windows AMD64 release binary matched the expected project count and marker-based types in **24 of 24** sampled repositories. The sample contained 121 pinned configuration files and 36 project scopes. There were 10 Python scopes, 15 JavaScript scopes and 11 TypeScript scopes, including 12 nested packages from four monorepos. No downloaded scripts ran.

**Eight errors and one warning were independently checked.** All nine agreed with the available evidence. No confirmed false positives were found among those nine findings. This does not establish a zero false-positive rate. There were 89 unresolved findings. There is no complete ground truth for all possible conflicts in these projects.

- Seven JS005 errors matched explicit pnpm or Yarn declarations. Neither manager had a candidate on the controlled PATH.
- React's JS002 error compared a local pin of 26.15.1 with Node 26.15.0. This establishes a difference from the pin, not a claim that React fails on 26.15.0.
- Microsoft's TypeScript JS006 warning compared npm 11.21.1 with linked metadata for 11.21.3. A launcher can delegate elsewhere, so this indirect observation should not fail CI.
- Of 109 CI001 results, 31 overlapped a supported range, 18 had no applicable requirement and 60 remained unresolved. Other unresolved findings were 20 unverified Python versions, seven manager versions, and two Node comparisons involving Vue's `lts/*` alias.

The median of the 24 per-repository median elapsed times was **63.95 ms**. The lowest and highest repository medians were 22.79 ms and 130.31 ms. Figures include process startup, host probes and JSON serialization. They exclude downloads. These are Windows measurements of configuration subsets, not full-checkout performance claims.

## Method and limits

The sample is purposive. It covers Flask and other uv projects, Poetry, npm, pnpm, Yarn, Python applications, libraries, TypeScript markers and nested packages. For each repository, the harness used selected root markers, up to three test, check, CI, build or lint workflow files and, for four monorepos, selected child package manifests and configs. The GitHub tree response for Microsoft/TypeScript was truncated. All listed files were individually fetched at their pinned commit and SHA-256 checked. No completeness claim is made for omitted files, including additional workflows, source files or subprojects.

Expected scopes were derived independently from manifest locations and marker basenames. A tsconfig.json marks TypeScript, otherwise package.json marks JavaScript. This is **marker detection**, not classification of application source. For example, the sampled root of Microsoft/TypeScript contains package.json without a root tsconfig.json and therefore counts as JavaScript. This illustrates the limitation of marker-only classification. Python's standard-library TOML reader and JSON decoder separately checked project manifests. Host versions, PATH candidates and all emitted errors and warnings were compared with their sources. PASS and UNKNOWN results were not exhaustively adjudicated for missed conflicts.

The controlled child PATH included a user-managed Python 3.13.18 directory, the conventional Node.js Program Files directory and Windows System32. PATHEXT was .COM, .EXE, .BAT, .CMD. RuntimeTriage deliberately did not execute the per-user Python binary. Each repository was scanned three times in a temporary directory. All three JSON byte sequences matched for each repository. The release binary was also run against a second copy of the same hashed files to confirm the issue IDs and unresolved results.

The previous local candidate reported 68 unresolved CI checks. The beta identified two compatible runtime selections and six cases without an independent project constraint. It retained 60 unknowns. See the [cause analysis](CI_AUDIT.md) and [individual records](../tools/validation/ci-unknowns.csv).

## Replay

The packaged CLI was checked on two copies of the corpus. The pinned files matched their recorded hashes. Each repository’s CI states and unresolved causes matched between scans. Timings below come from three fresh runs per repository.

The optional validation harness is separate from the offline CLI. It uses Python 3.11+ standard-library modules, network access to raw.githubusercontent.com and a trusted, locally built RuntimeTriage binary. Run it from the repository root. It never clones repositories or installs project dependencies.

```sh
go build ./cmd/runtimetriage
python tools/validation/check.py ./runtimetriage
```

On Windows, pass `.\runtimetriage.exe`. Use `--path` on the harness to specify a controlled executable search path. The harness always supplies its own private scan directories. Check the [commit and file digest manifest](../tools/validation/sources.json) before replay. Timings, host findings and availability may differ. [Recorded results](../tools/validation/windows-amd64.json) include only public identifiers, broad types, timing and rule IDs.

## Results by repository

Each link pins the source commit. The last two columns separate actionable findings from unresolved evidence. JS006 is the sole warning in the issue column.

| Repository | Files | Detected scopes | Median ms | Issues | Unresolved |
| --- | ---: | --- | ---: | --- | --- |
| [pallets/flask](https://github.com/pallets/flask/tree/49943b5a94413a530761350f04e896f76e8d620e) | 3 | Python | 58.29 | — | PY002 × 2, CI001 × 2 |
| [pallets/click](https://github.com/pallets/click/tree/fb0a8e1a6283e5267478120a6cc0a01909fff3b0) | 3 | Python | 22.79 | — | PY002 × 2, CI001 × 2 |
| [psf/requests](https://github.com/psf/requests/tree/c184a0aa7339f34552864ca8adcd1b9b5191e9ea) | 4 | Python | 23.61 | — | PY002, CI001 |
| [pydantic/pydantic](https://github.com/pydantic/pydantic/tree/46d5cfee040fbf054d1cf761dc834b7c70bcdfbb) | 3 | Python | 25.88 | — | PY002 × 2 |
| [fastapi/fastapi](https://github.com/fastapi/fastapi/tree/a9b888c8782b3b55113fabda9f56534857a81a05) | 6 | Python | 27.14 | — | PY002 × 3, CI001 × 6 |
| [psf/black](https://github.com/psf/black/tree/29cc28b5ff7a4821e2cf6decbb143bbc3adc8ade) | 4 | Python | 23.04 | — | PY002, CI001 × 2 |
| [encode/httpx](https://github.com/encode/httpx/tree/e347fb5e93b91f7cf63a575f595f33db8d90fe20) | 3 | Python | 22.98 | — | PY002 |
| [python-poetry/poetry](https://github.com/python-poetry/poetry/tree/1d651622f7e45a3e446c5034d4bb3021d9676183) | 4 | Python | 24.90 | — | PY002 × 3, CI001 |
| [Textualize/rich](https://github.com/Textualize/rich/tree/7d1483398facc2a90e7dd247cf5a355980fb2d97) | 3 | Python | 23.04 | — | PY002 × 3 |
| [pytest-dev/pytest](https://github.com/pytest-dev/pytest/tree/653e9c293291b41b9681f814cdfd15bae43b9cfa) | 4 | Python | 27.07 | — | PY002 × 2, CI001 |
| [expressjs/express](https://github.com/expressjs/express/tree/2b40687138943154feb41dbf378b3c795db54c72) | 2 | JavaScript | 66.88 | — | CI001 |
| [jquery/jquery](https://github.com/jquery/jquery/tree/1bb74a971d615351d3b9af62ef8a0f0e4b1a6286) | 4 | JavaScript | 63.32 | — | — |
| [eslint/eslint](https://github.com/eslint/eslint/tree/2fd4ebcd56af510419c40eb67859bc0bc4e234d4) | 4 | JavaScript | 67.94 | — | CI001 × 6 |
| [prettier/prettier](https://github.com/prettier/prettier/tree/3a60c0aeb7a8cf76982be21a80daa94b735fccc7) | 6 | TypeScript | 64.29 | JS005 | JS006, CI001 × 3 |
| [npm/cli](https://github.com/npm/cli/tree/7acc37758c66bd6c7fb04d80e21b61c2e886a71a) | 5 | JavaScript | 63.61 | — | CI001 × 6 |
| [sindresorhus/got](https://github.com/sindresorhus/got/tree/4167819633e1f340d1279e35a9996676dcbbc35f) | 3 | TypeScript | 64.72 | — | — |
| [microsoft/TypeScript](https://github.com/microsoft/TypeScript/tree/89f33179f4362995cc4a9d523e49493f52127b31) | 5 | JavaScript | 66.25 | JS006 | CI001 × 15 |
| [vitejs/vite](https://github.com/vitejs/vite/tree/744c1c3c6a98234674b51a081467c4c17e16337f) | 10 | JavaScript, TypeScript × 3 | 70.36 | JS005 | JS006 |
| [vuejs/core](https://github.com/vuejs/core/tree/c1031d139e39c0fded91ce4a8bb71c7d2b07c5ae) | 10 | TypeScript, JavaScript × 3 | 76.45 | JS005 | JS002, JS003, JS006, CI001 × 6 |
| [pnpm/pnpm](https://github.com/pnpm/pnpm/tree/baa565896e3058d048d5dc0473443af2bd45a060) | 5 | JavaScript | 67.87 | JS005 | JS006, CI001 |
| [yarnpkg/berry](https://github.com/yarnpkg/berry/tree/195744d1cae6ff97a12374f0d8c1694f6b7ef8a5) | 10 | TypeScript × 2, JavaScript × 2 | 83.98 | JS005 | JS006 |
| [reduxjs/redux](https://github.com/reduxjs/redux/tree/2352ab0312d0c31808204757b9e874ad399657fc) | 4 | TypeScript | 88.20 | JS005 | JS006, CI001 |
| [axios/axios](https://github.com/axios/axios/tree/e9c14fc86c19d0ae803f6b4f0cb318e6c94b1787) | 6 | TypeScript | 93.35 | — | — |
| [facebook/react](https://github.com/facebook/react/tree/599f5cd016e136d27f191af4312be13d20284397) | 10 | JavaScript × 3, TypeScript | 130.31 | JS002, JS005 | JS006, CI001 × 6 |
