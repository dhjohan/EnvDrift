# EnvDrift

[![CI](https://github.com/dhjohan/EnvDrift/actions/workflows/ci.yml/badge.svg)](https://github.com/dhjohan/EnvDrift/actions/workflows/ci.yml)

EnvDrift compares how four pinned dotenv implementations parse the same file, exposing configuration drift before deployment — pure Go, no external runtimes.

## Why EnvDrift

Docker CLI `--env-file`, Compose, Node's `dotenv`, and Python's `python-dotenv` parse the same `.env` file differently: quoting, `$VAR` interpolation, escapes, and what counts as an error all vary. That drift usually surfaces at deploy time, when different tools disagree about the same file. EnvDrift runs one file through all four pinned implementations and reports exactly where they diverge — acceptance, key presence, nullness, and values.

## Overview

EnvDrift is a library-level dotenv compatibility tool. It loads a single `.env` file and runs it through four pinned, certified profiles — Docker CLI (`pkg/kvfile`), Compose (`compose-go/dotenv.ParseWithLookup`), Node (`motdotla/dotenv`), and Python (`python-dotenv`, `interpolate=True`) — then reports any divergence in acceptance, key presence, nullness, or values. It is a self-contained pure-Go binary that runs hermetically (no Node/Python at runtime, no network, no telemetry, no shell execution) and emits deterministic text, JSON, and SARIF output for CI and agent workflows.

**Status:** `envdrift check` compares all four certified profiles (`docker-cli`, `compose`, `node-dotenv`, `python-dotenv`) with deterministic **text, JSON (schema v1, validated in tests), and SARIF 2.1.0** output and contract exit codes; all four are differential-certified against the pinned upstream oracles (50-case corpus, 400 fixed-seed differential cases, and 5 public OSS `.env.example` files). Reports are redacted by default (`--show-values` opts in with a warning), diagnostics go to stderr, and `--out` writes atomically.

## Install

Requires **Go 1.26+**. EnvDrift has no third-party runtime dependencies beyond the upstream parsers pinned in `go.mod`.

```sh
# Install the CLI with the Go toolchain:
go install github.com/dhjohan/EnvDrift/cmd/envdrift@latest

# Or build from a clone of the repo:
go build -o bin/envdrift ./cmd/envdrift
./bin/envdrift version
```

Prebuilt binaries for Linux, macOS, and Windows are attached to each [release](https://github.com/dhjohan/EnvDrift/releases), alongside `SHA256SUMS`.

## Usage

```sh
envdrift version                          # print the version
envdrift profiles                         # list the four profiles and pinned upstream versions
envdrift check .env                       # compare .env across all four profiles
envdrift check -                          # read the env file from stdin
envdrift check .env --profiles docker-cli,compose   # compare a subset
envdrift check .env --base-env base.json  # supply a simulated base environment (JSON object of strings)
```

Example — value drift between two readers:

```sh
$ printf 'A=${VAR:-default}\n' > drift.env
$ printf '{"VAR":"set"}\n' > base.json
$ envdrift check drift.env --base-env base.json --profiles docker-cli,compose
envdrift 0.1.0-dev
ENV_VALUE_DRIFT A
  compose=string(len=3)
  docker-cli=string(len=16)
  A concrete value differs across accepted profiles.
1 findings (0 ignored), exit 1
```

By default the report shows **states and value lengths only** — never raw values. Add `--show-values` to include the concrete values (with a stderr warning).

### `check` flags

| Flag | Meaning |
|---|---|
| `--profiles a,b,c` | which profiles to compare (default: all four) |
| `--format text\|json\|sarif` | output format (default `text`) |
| `--out FILE` | write the report to `FILE` (atomic) instead of stdout |
| `--base-env FILE` | JSON object of string values used as the base environment |
| `--only-key KEY` | report findings for one key only |
| `--ignore RULE_ID:KEY` | suppress one intentional finding (repeatable) |
| `--show-values` | include concrete values (redaction off) |
| `--fail-on drift\|never` | exit `1` on drift, or never (default `drift`) |
| `--pretty` | pretty-print JSON/SARIF |
| `--max-bytes N` | input size limit (default 1048576) |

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

- [docs/architecture.md](docs/architecture.md) — components, dependency boundaries, and ADRs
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

## Contributing

See [AGENTS.md](AGENTS.md) for conventions: build/test commands, architectural invariants, testing rules, and the PR workflow (feature branches → PRs to `main`).

## Security

EnvDrift runs hermetically: no network, no telemetry, no host-environment inheritance, no shell execution. Reports are redacted by default — states and value lengths only, never raw values. Never attach real dotenv files or secrets to bug reports. Details: [docs/security.md](docs/security.md).

## License

MIT — see [LICENSE](LICENSE).