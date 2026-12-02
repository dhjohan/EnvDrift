import json
import os

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
PUBLIC = os.path.join(ROOT, "fixtures", "public")
BASE_ENV = os.path.join(ROOT, "fixtures", "base-env.json")
OUT = os.path.join(ROOT, "oracle", "outcomes", "public.jsonl")

import sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from run_all import setup, runner_commands, run_one, sha256_file

PROFILES = ["docker-cli", "compose", "node-dotenv", "python-dotenv"]


def main() -> int:
    python_exe = setup()
    commands = runner_commands(python_exe)
    records = []
    for name in sorted(os.listdir(PUBLIC)):
        if not name.endswith(".env"):
            continue
        path = os.path.join(PUBLIC, name)
        for profile in PROFILES:
            raw = run_one(commands[profile], path, BASE_ENV)
            records.append({
                "fixture": "public/" + name,
                "fixture_sha256": sha256_file(path),
                "profile": profile,
                "accepted": raw.get("accepted", False),
                "error": raw.get("error"),
                "values": raw.get("values", {}),
            })
    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    with open(OUT, "w", encoding="utf-8", newline="") as fh:
        for r in records:
            fh.write(json.dumps(r, ensure_ascii=False) + "\n")
    print("wrote %d records to %s" % (len(records), OUT))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
