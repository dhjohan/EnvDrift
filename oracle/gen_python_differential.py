import base64
import json
import os
import random
import subprocess
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
RUNNER = os.path.join(ROOT, "oracle", "python", "runner.py")
BASE_ENV = os.path.join(ROOT, "fixtures", "base-env.json")
OUT = os.path.join(ROOT, "fixtures", "differential", "python-seeded.jsonl")

KEYS = ["A", "FOO", "A.B-C_D", "export", "K1", "x", "LONG_KEY_NAME_123"]
VALUES = [
    "bar", "", " ", "va=lue", "val#ue", "value # comment", "$VAR", "${VAR}",
    "${VAR:-default}", "$$", "\\$VAR", "héllo 🌍", "  padded  ", "line1\\nline2",
    "'single'", '"double"', "`tick`", '"unterminated', "'unterminated",
    '"say \\"hi\\""', "'it\\'s'", '"a#b"', '"multi\nline"', "x" * 40,
    "${UNDEFINED:-def}", "${EMPTY:-def}", "${OTHER}", "${VAR:-${OTHER}}",
]
SEPARATORS = ["=", " = ", " =", "= ", ":", ": ", " : ", "\t=\t"]
PREFIXES = ["", "export ", "  ", "\t"]
COMMENTS = ["", " # trailing", "\n# next line comment", "\nA=1", "\nB=2"]
ENDINGS = ["\n", "\r\n", ""]


def make_case(rng):
    parts = []
    for _ in range(rng.randint(1, 4)):
        key = rng.choice(KEYS)
        sep = rng.choice(SEPARATORS)
        val = rng.choice(VALUES)
        pre = rng.choice(PREFIXES)
        if rng.random() < 0.15:
            key = rng.choice(["", "KEY NAME", '"KEY"', "KE\tY", "'quoted'"])
        stmt = pre + key + sep + val + rng.choice(COMMENTS)
        parts.append(stmt)
    body = rng.choice(ENDINGS).join(parts) + rng.choice(ENDINGS)
    if rng.random() < 0.1:
        body = body.replace("\n", "\r\n")
    if rng.random() < 0.05:
        body = "﻿" + body
    if rng.random() < 0.05:
        body = body.replace("\n", "\r")
    return body


def python_exe():
    if os.name == "nt":
        return os.path.join(ROOT, "oracle", ".venv", "Scripts", "python.exe")
    return os.path.join(ROOT, "oracle", ".venv", "bin", "python")


def run_oracle(content):
    tmp = os.path.join(ROOT, "oracle", "bin", "seed-case.env")
    os.makedirs(os.path.dirname(tmp), exist_ok=True)
    with open(tmp, "wb") as fh:
        fh.write(content.encode("utf-8"))
    proc = subprocess.run([python_exe(), RUNNER, tmp, BASE_ENV], capture_output=True)
    if proc.returncode != 0:
        raise RuntimeError(proc.stderr.decode("utf-8", "replace"))
    os.remove(tmp)
    return json.loads(proc.stdout.decode("utf-8"))


def main() -> int:
    seed = 42
    count = 200
    if len(sys.argv) > 1:
        count = int(sys.argv[1])
    rng = random.Random(seed)
    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    records = []
    for i in range(count):
        content = make_case(rng)
        outcome = run_oracle(content)
        records.append({
            "name": "seed-%03d" % i,
            "content_b64": base64.b64encode(content.encode("utf-8")).decode("ascii"),
            "accepted": outcome["accepted"],
            "values": outcome["values"],
        })
    with open(OUT, "w", encoding="utf-8", newline="") as fh:
        for r in records:
            fh.write(json.dumps(r, ensure_ascii=False) + "\n")
    print("wrote %d seeded python cases to %s" % (len(records), OUT))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
