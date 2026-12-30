"""Replay selected public configuration snapshots. Requires Python 3.11+ and a locally built CLI."""
import argparse
import concurrent.futures
import hashlib
import json
import os
from pathlib import Path
import re
import statistics
import subprocess
import tempfile
import time
import urllib.request

HERE = Path(__file__).resolve().parent
MARKER = re.compile(
    r"(?:packages/[A-Za-z0-9_-]+/)?(?:package\.json|tsconfig\.json|pyproject\.toml|"
    r"requirements\.txt|uv\.lock|poetry\.lock|\.python-version|\.node-version|\.nvmrc|"
    r"package-lock\.json|pnpm-lock\.yaml|yarn\.lock)|\.github/workflows/[A-Za-z0-9_.-]+\.ya?ml"
)


def require(ok, message):
    if not ok:
        raise ValueError(message)


def fetch(entry):
    repo, rev, name, digest, directory = entry
    require(MARKER.fullmatch(name) and all(not p.endswith(".") for p in name.split("/")), "unexpected file")
    url = f"https://raw.githubusercontent.com/{repo}/{rev}/{name}"
    with urllib.request.urlopen(url, timeout=30) as response:
        data = response.read((4 << 20) + 1)
    require(len(data) <= 4 << 20 and "sha256:" + hashlib.sha256(data).hexdigest() == digest, "unexpected configuration bytes")
    path = directory / name
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("xb") as output:
        output.write(data)


def expected_types(files):
    scopes = {}
    for name in files:
        if name.endswith(("package.json", "pyproject.toml", "tsconfig.json")):
            parent = name.rpartition("/")[0]
            if name.endswith("pyproject.toml"):
                scopes[parent] = "Python"
            elif name.endswith("tsconfig.json"):
                scopes[parent] = "TypeScript"
            else:
                scopes.setdefault(parent, "JavaScript")
    return [[scopes[path]] for path in sorted(scopes)]


def measure(exe, directory, files, env):
    samples = []
    first = None
    for _ in range(3):
        start = time.perf_counter_ns()
        run = subprocess.run([exe, "scan", "--json", "--path", directory],
                             env=env, capture_output=True, timeout=20, check=False)
        samples.append((time.perf_counter_ns() - start) / 1e6)
        require(run.returncode in (0, 1), "scan failed")
        require(first is None or first == run.stdout, "nondeterministic report")
        first = run.stdout
    data = json.loads(first)
    actual = [s["types"] for s in data["scopes"]]
    expected = expected_types(files)
    findings = data["findings"]
    issues = [f["id"] for f in findings if f["state"] in ("ERROR", "WARNING")]
    unknown = [f["id"] for f in findings if f["state"] == "UNKNOWN"]
    ci = [f for f in findings if f["id"] == "CI001"]
    ci_states = [f["state"] for f in ci]
    ci_unknown = [f["evidence"] for f in ci if f["state"] == "UNKNOWN"]
    require(run.returncode == int(any(f["state"] == "ERROR" for f in findings)), "exit code mismatch")
    return {"expected": expected, "observed": actual, "match": actual == expected and data["projects"] == len(expected),
            "issues": issues, "unresolved": unknown, "ci_states": ci_states, "ci_unknown": ci_unknown,
            "milliseconds": round(statistics.median(samples), 2)}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary", type=Path, help="path to a trusted local build")
    parser.add_argument("--path", default=os.environ.get("PATH", ""), help="controlled PATH for CLI subprocesses")
    args = parser.parse_args()
    exe = args.binary.resolve(strict=True)
    env = {k: os.environ[k] for k in ("SystemRoot", "ProgramFiles", "ProgramFiles(x86)", "PATHEXT") if k in os.environ}
    env["PATH"] = args.path
    manifest = json.loads((HERE / "sources.json").read_text(encoding="utf-8"))
    results = {}
    with tempfile.TemporaryDirectory(prefix="diagnostic validation ") as temp:
        for index, (repo, item) in enumerate(manifest.items()):
            revision, files = item["commit"], item["files"]
            require(re.fullmatch(r"[\w-]+/[\w.-]+", repo) and re.fullmatch("[0-9a-f]{40}", revision), "invalid source")
            directory = Path(temp) / str(index)
            entries = [(repo, revision, name, digest, directory) for name, digest in files.items()]
            with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:
                list(pool.map(fetch, entries))
            results[repo] = measure(exe, directory, files, env)
    print(json.dumps(results, indent=2))
    if any(not r["match"] for r in results.values()):
        raise SystemExit(1)


if __name__ == "__main__":
    main()
