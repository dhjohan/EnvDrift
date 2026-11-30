# EnvDrift
EnvDrift compares how four pinned dotenv implementations parse the same file, exposing configuration drift before deployment — pure Go, no external runtimes.

EnvDrift is a library-level dotenv compatibility tool. It loads a single .env file and runs it through four pinned, certified profiles — Docker CLI (pkg/kvfile), Compose (compose-go/dotenv.ParseWithLookup), Node (motdotla/dotenv), and Python (python-dotenv, interpolate=True) — then reports any divergence in acceptance, key presence, nullness, or values. It is a self-contained pure-Go binary that runs hermetically (no Node/Python at runtime, no network, no telemetry, no shell execution) and emits deterministic text, JSON, and SARIF output for CI and agent workflows.
