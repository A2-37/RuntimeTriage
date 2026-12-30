# RuntimeTriage name review

Checked 2026-12-30 UTC. The project uses **RuntimeTriage**, command `runtimetriage`, and Go module `github.com/CristianFPS101/RuntimeTriage`. The authenticated GitHub login was `CristianFPS101`. Both the connected account lookup and the [public repository API](https://api.github.com/repos/CristianFPS101/RuntimeTriage) returned 404 for the proposed repository. No repository or package was created.

## Similar projects

[GitHub's compact name search](https://github.com/search?q=RuntimeTriage+in%3Aname&type=repositories) returned zero results. The [hyphenated search](https://github.com/search?q=runtime-triage+in%3Aname&type=repositories) turned up two related names. The [OpenCode plugin](https://github.com/EL-File4138/opencode-runtime-triage/blob/e9162cffd3210af7c95d43b5eef7cb3158a756c6/package.json#L2-L4) is an agent routing plugin. [Grok Runtime Triager](https://github.com/revanluve-tech/grok-runtime-triager/blob/e90d7b199e4756d497d9d51cdd93548f5a480c21/README.md#L1-L6) analyzes runtime logs. Neither identified a competing command named `runtimetriage`.

The [original working name](RESEARCH.md) overlapped another developer diagnostic CLI. StackTriage overlapped both a [log triage project](https://github.com/tanmay-alpha/StackTriage) and a [consulting site](https://github.com/savco2000/stacktriage). The earlier shortlist also included ToolchainVerdict and ToolchainReconcile. RuntimeTriage was the preferred candidate.

## Exact registry checks

The package endpoints below returned 404 for both spellings. The Go package searches returned zero indexed results. The [canonical Go package](https://pkg.go.dev/github.com/CristianFPS101/RuntimeTriage) and [module proxy](https://proxy.golang.org/github.com/!cristian!f!p!s101/!runtime!triage/@v/list) also returned 404.

| Registry | Compact | Hyphenated |
| --- | --- | --- |
| npm | [runtimetriage](https://registry.npmjs.org/runtimetriage) | [runtime-triage](https://registry.npmjs.org/runtime-triage) |
| PyPI | [runtimetriage](https://pypi.org/pypi/runtimetriage/json) | [runtime-triage](https://pypi.org/pypi/runtime-triage/json) |
| crates.io | [runtimetriage](https://crates.io/api/v1/crates/runtimetriage) | [runtime-triage](https://crates.io/api/v1/crates/runtime-triage) |
| Homebrew | [Formula](https://formulae.brew.sh/api/formula/runtimetriage.json) · [Cask](https://formulae.brew.sh/api/cask/runtimetriage.json) | [Formula](https://formulae.brew.sh/api/formula/runtime-triage.json) · [Cask](https://formulae.brew.sh/api/cask/runtime-triage.json) |
| Go Packages | [runtimetriage](https://pkg.go.dev/v1/search?q=runtimetriage) | [runtime-triage](https://pkg.go.dev/v1/search?q=runtime-triage) |

These public lookups cannot guarantee registration rights, cover private or unlisted projects, or establish trademark clearance. Recheck the chosen owner and repository immediately before [publication](LAUNCH.md).
