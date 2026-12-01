#!/usr/bin/env python3
import argparse
import hashlib
import json
import os
import subprocess
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
ORACLE = os.path.join(ROOT, "oracle")
FIXTURES = os.path.join(ROOT, "fixtures")
CASES_DIR = os.path.join(FIXTURES, "cases")
BASE_ENV = os.path.join(FIXTURES, "base-env.json")
GOLDEN = os.path.join(ORACLE, "outcomes", "golden.jsonl")
MANIFEST = os.path.join(ROOT, "profiles", "manifest.json")

PROFILE_ORDER = ["docker-cli", "compose", "node-dotenv", "python-dotenv"]


def exe(name: str) -> str:
    return name + (".exe" if os.name == "nt" else "")


def sha256_file(path: str) -> str:
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(65536), b""):
            h.update(chunk)
    return h.hexdigest()


def venv_bin(name: str) -> str:
    return os.path.join(ORACLE, ".venv", "Scripts" if os.name == "nt" else "bin", exe(name))


def setup() -> str:
    os.makedirs(os.path.join(ORACLE, "bin"), exist_ok=True)
    subprocess.run(
        ["go", "build", "-o", os.path.join("bin", exe("goracle")), "./cmd/goracle"],
        cwd=ORACLE,
        check=True,
    )
    npm_cmd = ["cmd", "/c", "npm"] if os.name == "nt" else ["npm"]
    subprocess.run(
        npm_cmd + ["ci", "--no-audit", "--no-fund"],
        cwd=os.path.join(ORACLE, "node"),
        check=True,
    )
    venv = os.path.join(ORACLE, ".venv")
    if not os.path.isdir(venv):
        subprocess.run([sys.executable, "-m", "venv", venv], check=True)
    subprocess.run(
        [venv_bin("pip"), "install", "--require-hashes", "-r", os.path.join("python", "requirements.txt")],
        cwd=ORACLE,
        check=True,
    )
    return venv_bin("python")


def runner_commands(python_exe: str):
    goracle = os.path.join(ORACLE, "bin", exe("goracle"))
    return {
        "docker-cli": [goracle, "docker-cli"],
        "compose": [goracle, "compose"],
        "node-dotenv": ["node", os.path.join(ORACLE, "node", "runner.cjs")],
        "python-dotenv": [python_exe, os.path.join(ORACLE, "python", "runner.py")],
    }


def run_one(cmd, fixture: str, base_env: str):
    proc = subprocess.run(cmd + [fixture, base_env], capture_output=True)
    if proc.returncode != 0:
        raise RuntimeError(
            "runner exited %d: %s" % (proc.returncode, proc.stderr.decode("utf-8", "replace").strip())
        )
    return json.loads(proc.stdout.decode("utf-8"))


def collect(python_exe: str):
    with open(MANIFEST, encoding="utf-8") as fh:
        manifest = {p["id"]: p for p in json.load(fh)["profiles"]}
    commands = runner_commands(python_exe)
    base_sha = sha256_file(BASE_ENV)
    records = []
    for case in sorted(os.listdir(CASES_DIR)):
        if not case.endswith(".env"):
            continue
        fixture = os.path.join(CASES_DIR, case)
        rel = "cases/" + case
        fix_sha = sha256_file(fixture)
        for profile in PROFILE_ORDER:
            up = manifest[profile]["upstream"]
            raw = run_one(commands[profile], fixture, BASE_ENV)
            values = raw.get("values", {})
            records.append(
                {
                    "fixture": rel,
                    "fixture_sha256": fix_sha,
                    "profile": profile,
                    "upstream": {
                        "repository": up["repository"],
                        "release": up["release"],
                        "commit": up["commit"],
                    },
                    "base_env_sha256": base_sha,
                    "accepted": raw.get("accepted", False),
                    "error": raw.get("error"),
                    "values": {k: values[k] for k in sorted(values)},
                }
            )
    return records


def serialize(records) -> str:
    return "".join(json.dumps(r, ensure_ascii=False) + "\n" for r in records)


def signature(rec):
    if not rec["accepted"]:
        return "REJECTED"
    return json.dumps(rec["values"], sort_keys=True, ensure_ascii=False)


def summarize(records):
    by_fixture = {}
    for r in records:
        by_fixture.setdefault(r["fixture"], {})[r["profile"]] = signature(r)
    drift = 0
    lines = []
    for fixture in sorted(by_fixture):
        sigs = by_fixture[fixture]
        if len(set(sigs.values())) > 1:
            drift += 1
            detail = "; ".join("%s=%s" % (p, s if s == "REJECTED" else "ok") for p, s in sorted(sigs.items()))
            lines.append("DRIFT %s (%s)" % (fixture, detail))
        else:
            lines.append("same  %s" % fixture)
    return drift, lines


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--setup", action="store_true")
    ap.add_argument("--write", action="store_true")
    ap.add_argument("--check", action="store_true")
    args = ap.parse_args()
    if not (args.setup or args.write or args.check):
        ap.error("one of --setup / --write / --check is required")

    python_exe = setup()
    if args.setup and not (args.write or args.check):
        print("oracle environments provisioned")
        return 0

    records = collect(python_exe)
    blob = serialize(records)
    drift, lines = summarize(records)
    print("cases=%d records=%d cross-reader-drift-cases=%d" % (len(lines), len(records), drift))
    for line in lines:
        print(line)

    if args.write:
        os.makedirs(os.path.dirname(GOLDEN), exist_ok=True)
        with open(GOLDEN, "w", encoding="utf-8", newline="") as fh:
            fh.write(blob)
        print("wrote %s" % GOLDEN)
        return 0

    if args.check:
        again = serialize(collect(python_exe))
        if again != blob:
            print("FAIL: oracle outcomes are not deterministic across runs")
            return 1
        if not os.path.exists(GOLDEN):
            print("FAIL: %s is missing; run --write first" % GOLDEN)
            return 1
        with open(GOLDEN, encoding="utf-8") as fh:
            committed = fh.read()
        if committed != blob:
            print("FAIL: regenerated outcomes differ from committed golden.jsonl")
            return 1
        print("OK: outcomes deterministic and identical to committed golden.jsonl")
        return 0

    return 0


if __name__ == "__main__":
    raise SystemExit(main())
