#!/usr/bin/env python3
"""Generate the fixed-seed differential corpus for one reader runtime.

Replaces the previously separate gen_node_differential.py and
gen_python_differential.py, which duplicated the generator logic and differed
only in the runner command and a few runtime-specific value/key entries.

Output is byte-for-byte identical to the former per-runtime scripts:

    python oracle/gen_differential.py --runtime node
    python oracle/gen_differential.py --runtime python
"""
import argparse
import base64
import json
import os
import random
import subprocess

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
BASE_ENV = os.path.join(ROOT, "fixtures", "base-env.json")
DIFF_DIR = os.path.join(ROOT, "fixtures", "differential")

BASE_VALUES = [
    "bar", "", " ", "va=lue", "val#ue", "value # comment", "$VAR", "${VAR}",
    "${VAR:-default}", "$$", "\\$VAR", "h\u00e9llo \U0001f30d", "  padded  ",
    "line1\\nline2", "'single'", '"double"', "`tick`", '"unterminated',
    "'unterminated", '"say \\"hi\\""', "'it\\'s'", '"a#b"', '"multi\nline"',
    "x" * 40,
]
KEYS = ["A", "FOO", "A.B-C_D", "export", "K1", "x", "LONG_KEY_NAME_123"]
SEPARATORS = ["=", " = ", " =", "= ", ":", ": ", " : ", "\t=\t"]
PREFIXES = ["", "export ", "  ", "\t"]
COMMENTS = ["", " # trailing", "\n# next line comment", "\nA=1", "\nB=2"]
ENDINGS = ["\n", "\r\n", ""]
BASE_WEIRD_KEYS = ["", "KEY NAME", '"KEY"', "KE\tY"]

CONFIGS = {
    "node": {
        "out": os.path.join(DIFF_DIR, "node-seeded.jsonl"),
        "runner": os.path.join(ROOT, "oracle", "node", "runner.cjs"),
        "extra_values": [],
        "extra_weird_keys": [],
    },
    "python": {
        "out": os.path.join(DIFF_DIR, "python-seeded.jsonl"),
        "runner": os.path.join(ROOT, "oracle", "python", "runner.py"),
        "extra_values": ["${UNDEFINED:-def}", "${EMPTY:-def}", "${OTHER}", "${VAR:-${OTHER}}"],
        "extra_weird_keys": ["'quoted'"],
    },
}


def venv_python():
    if os.name == "nt":
        return os.path.join(ROOT, "oracle", ".venv", "Scripts", "python.exe")
    return os.path.join(ROOT, "oracle", ".venv", "bin", "python")


def runner_cmd(runtime, runner):
    if runtime == "node":
        return ["node", runner]
    return [venv_python(), runner]


def make_case(rng, values, weird_keys):
    parts = []
    for _ in range(rng.randint(1, 4)):
        key = rng.choice(KEYS)
        sep = rng.choice(SEPARATORS)
        val = rng.choice(values)
        pre = rng.choice(PREFIXES)
        if rng.random() < 0.15:
            key = rng.choice(weird_keys)
        stmt = pre + key + sep + val + rng.choice(COMMENTS)
        parts.append(stmt)
    body = rng.choice(ENDINGS).join(parts) + rng.choice(ENDINGS)
    if rng.random() < 0.1:
        body = body.replace("\n", "\r\n")
    if rng.random() < 0.05:
        body = "\ufeff" + body
    if rng.random() < 0.05:
        body = body.replace("\n", "\r")
    return body


def run_oracle(cmd, content):
    tmp = os.path.join(ROOT, "oracle", "bin", "seed-case.env")
    os.makedirs(os.path.dirname(tmp), exist_ok=True)
    with open(tmp, "wb") as fh:
        fh.write(content.encode("utf-8"))
    proc = subprocess.run(cmd + [tmp, BASE_ENV], capture_output=True)
    if proc.returncode != 0:
        raise RuntimeError(proc.stderr.decode("utf-8", "replace"))
    os.remove(tmp)
    return json.loads(proc.stdout.decode("utf-8"))


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--runtime", choices=sorted(CONFIGS), required=True)
    ap.add_argument("count", nargs="?", type=int, default=200)
    args = ap.parse_args()

    cfg = CONFIGS[args.runtime]
    values = BASE_VALUES + cfg["extra_values"]
    weird_keys = BASE_WEIRD_KEYS + cfg["extra_weird_keys"]
    cmd = runner_cmd(args.runtime, cfg["runner"])

    rng = random.Random(42)
    os.makedirs(os.path.dirname(cfg["out"]), exist_ok=True)
    records = []
    for i in range(args.count):
        content = make_case(rng, values, weird_keys)
        outcome = run_oracle(cmd, content)
        records.append({
            "name": "seed-%03d" % i,
            "content_b64": base64.b64encode(content.encode("utf-8")).decode("ascii"),
            "accepted": outcome["accepted"],
            "values": outcome["values"],
        })
    with open(cfg["out"], "w", encoding="utf-8", newline="") as fh:
        for r in records:
            fh.write(json.dumps(r, ensure_ascii=False) + "\n")
    print("wrote %d seeded %s cases to %s" % (len(records), args.runtime, cfg["out"]))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())