# EnvDrift

[![CI](https://github.com/dhjohan/EnvDrift/actions/workflows/ci.yml/badge.svg)](https://github.com/dhjohan/EnvDrift/actions/workflows/ci.yml)

EnvDrift compares how four pinned dotenv implementations parse the same file, exposing configuration drift before deployment — pure Go, no external runtimes.

## Why EnvDrift

Docker CLI `--env-file`, Compose, Node's `dotenv`, and Python's `python-dotenv` parse the same `.env` file differently: quoting, `$VAR` interpolation, escapes, and what counts as an error all vary. That drift usually surfaces at deploy time, when different tools disagree about the same file. EnvDrift runs one file through all four pinned implementations and reports exactly where they diverge — acceptance, key presence, nullness, and values.

## Overview

EnvDrift is a library-level dotenv compatibility tool. It loads a single .env file and runs it through four pinned, certified profiles — Docker CLI (pkg/kvfile), Compose (compose-go/dotenv.ParseWithLookup), Node (motdotla/dotenv), and Python (python-dotenv, interpolate=True) — then reports any divergence in acceptance, key presence, nullness, or values. It is a self-contained pure-Go binary that runs hermetically (no Node/Python at runtime, no network, no telemetry, no shell execution) and emits deterministic text, JSON, and SARIF output for CI and agent workflows.

**Status:** Phase 6. `envdrift check` compares all four certified profiles (`docker-cli`, `compose`, `node-dotenv`, `python-dotenv`) with deterministic **text, JSON (schema v1, validated in tests), and SARIF 2.1.0** output and contract exit codes; all four are differential-certified against the pinned upstream oracles (50-case corpus, 400 fixed-seed differential cases, and 5 public OSS `.env.example` files). Reports are redacted by default (`--show-values` opts in with a warning), diagnostics go to stderr, and `--out` writes atomically. Hardening includes fuzz targets, security fixtures, and a scheduled hardening workflow. `envdrift profiles` and `envdrift version` work today.

## Quickstart

```sh
go build -o bin/envdrift ./cmd/envdrift

./bin/envdrift version
./bin/envdrift profiles    # the four pinned profiles and their upstream versions
./bin/envdrift check .env   # Phase 0 stub: exits 3 (incomplete analysis) until the engine lands
```

## Exit codes

| Code | Meaning |
|---|---|
| `0` | complete comparison with no non-ignored drift |
| `1` | non-ignored drift found |
| `2` | execution, CLI, I/O, configuration, or internal error |
| `3` | incomplete or uncertified analysis |
| `4` | every selected reader rejected the input |

Precedence: `2 → 3 → 1 → 4 → 0`. `--fail-on never` suppresses only exit `1`. Full contract: [docs/behavior.md](docs/behavior.md).

## Certified profiles (pinned)

| Profile | Upstream | Release |
|---|---|---|
| `docker-cli` | docker/cli `pkg/kvfile` | v29.10.1 |
| `compose` | compose-spec/compose-go `dotenv` | v2.17.0 |
| `node-dotenv` | motdotla/dotenv (default `parse()`) | v18.0.10 |
| `python-dotenv` | theskumar/python-dotenv `dotenv_values(interpolate=True)` | v1.2.4 |

Exact commits, APIs, licenses, and known limitations: `profiles/manifest.json` and [docs/profiles.md](docs/profiles.md).

## Docs

- [docs/architecture.md](docs/architecture.md) — components and ADRs
- [docs/behavior.md](docs/behavior.md) — frozen behavioral contract (value states, finding IDs, exit codes, filtering, redaction)
- [docs/profiles.md](docs/profiles.md) — profile pins and limitations
- [docs/json-schema.md](docs/json-schema.md) — report schema v1
- [docs/security.md](docs/security.md) — hermeticity and secret safety
- [oracle/README.md](oracle/README.md) — pinned upstream oracle runners and golden outcomes (test tooling only)

## Build and test

```sh
go test ./...
go build -o bin/envdrift ./cmd/envdrift
```

Run the unified static verification gate (format + vet + compile + tests, fail-fast):
`make check` (Unix) or `scripts/check.ps1` (Windows PowerShell).

Run the end-to-end verification (builds the binary and exercises it):
`make verify` (Unix) or `scripts/verify.ps1` (Windows PowerShell).

The full README with installation options and usage examples is a Phase 7 deliverable.

## Contributing

See [AGENTS.md](AGENTS.md) for conventions: build/test commands, architectural invariants, testing rules, and the PR workflow (feature branches → PRs to `main`).

## Security

EnvDrift runs hermetically: no network, no telemetry, no host-environment inheritance, no shell execution. Reports are redacted by default — states and value lengths only, never raw values. Never attach real dotenv files or secrets to bug reports. Details: [docs/security.md](docs/security.md).

## License

MIT — see [LICENSE](LICENSE).
