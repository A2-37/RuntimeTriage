# Launch announcement draft

Use this text after the repository and prerelease links have been verified.

---

**RuntimeTriage v0.1.0-beta.1 is open for testing.**

When a project runs locally but fails in CI, which version is each side asking for? RuntimeTriage compares Python and Node requirements, PATH candidates, package managers, environment declarations and GitHub Actions jobs. Each finding points to the evidence behind it.

From a checkout with Go installed, try this deliberate conflict.

```sh
go build ./cmd/runtimetriage
./runtimetriage scan --path testdata/conflicts --summary
./runtimetriage explain JS003
```

The sample pins Node 18 while package.json requires Node 20 through 22. The scan also singles out the incompatible matrix entry. No project scripts run and no scan data is uploaded.

The beta needs feedback on Windows launchers, monorepo layouts and workflow inputs that return UNKNOWN. Please share a small synthetic example, your platform and the rule ID. Keep environment values, private paths and credentials out of issues.

[Source and installation](https://github.com/CristianFPS101/RuntimeTriage) · [Beta downloads](https://github.com/CristianFPS101/RuntimeTriage/releases/tag/v0.1.0-beta.1) · [Contribution ideas](https://github.com/CristianFPS101/RuntimeTriage/blob/main/docs/ISSUES.md)
