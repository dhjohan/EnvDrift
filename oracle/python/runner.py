#!/usr/bin/env python3
import json
import os
import sys


def emit(obj) -> None:
    sys.stdout.buffer.write((json.dumps(obj, ensure_ascii=False) + "\n").encode("utf-8"))
    sys.stdout.buffer.flush()


def main() -> int:
    if len(sys.argv) != 3:
        sys.stderr.write("usage: python runner.py <fixture-file> <base-env.json>\n")
        return 2
    fixture, base_env_path = sys.argv[1], sys.argv[2]

    with open(base_env_path, encoding="utf-8") as fh:
        base = json.load(fh)
    os.environ.clear()
    for k, v in base.items():
        os.environ[k] = v

    from dotenv import dotenv_values

    try:
        values = dotenv_values(fixture, interpolate=True)
    except Exception as exc:
        emit({"accepted": False, "error": f"{type(exc).__name__}: {exc}", "values": {}})
        return 0

    out_values = {}
    for k, v in values.items():
        if v is None:
            out_values[k] = {"state": "null"}
        elif v == "":
            out_values[k] = {"state": "empty", "value": ""}
        else:
            out_values[k] = {"state": "string", "value": v}
    emit({"accepted": True, "values": out_values})
    return 0


if __name__ == "__main__":
    sys.exit(main())
