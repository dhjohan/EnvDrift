# EnvDrift

[![CI](https://github.com/dhjohan/EnvDrift/actions/workflows/ci.yml/badge.svg)](https://github.com/dhjohan/EnvDrift/actions/workflows/ci.yml)
[![release](https://img.shields.io/github/v/release/dhjohan/EnvDrift)](https://github.com/dhjohan/EnvDrift/releases)
[![license](https://img.shields.io/github/license/dhjohan/EnvDrift)](LICENSE)

EnvDrift compares how four pinned dotenv implementations parse the same file, exposing configuration drift before deployment — pure Go, no external runtimes.

## Why EnvDrift

Docker CLI `--env-file`, Compose, Node's `dotenv`, and Python's `python-dotenv` parse the same `.env` file differently: quoting, `$VAR` interpolation, escapes, and what counts as an error all vary. That drift usually surfaces at deploy time. EnvDrift runs one file through all four pinned implementations and reports exactly where they diverge.

## Overview

EnvDrift is a library-level dotenv compatibility tool: it loads a single `.env` file and runs it through four certified profiles — Docker CLI (`pkg/kvfile`), Compose (`compose-go/dotenv.ParseWithLookup`), Node (`motdotla/dotenv`, default `parse()`), and Python (`python-dotenv`, `interpolate=True`) — then reports divergence in acceptance, key presence, nullness, or values. The binary is pure Go and hermetic (no Node/Python at runtime, no network, no telemetry, no shell execution) and emits deterministic text, JSON (schema v1), and SARIF 2.1.0 output for CI and agent workflows.

**Status:** `envdrift check` compares all four certified profiles (`docker-cli`, `compose`, `node-dotenv`, `python-dotenv`) with deterministic output and contract exit codes; all four are differential-certified against the pinned upstream oracles (50-case corpus, 400 fixed-seed differential cases, and 10 public OSS `.env.example` files). Reports are redacted by default (`--show-values` opts in with a warning), diagnostics go to stderr, and `--out` writes atomically.

## Install

Requires **Go 1.26+**. The release binary links only the pinned upstream Go parsers and the small dependency set they require (`compose-go`, `docker/cli`, `logrus`, `golang.org/x/sys`); the JSON-schema validator runs in tests only. Full attribution: [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

```sh
# Install the CLI with the Go toolchain:
go install github.com/dhjohan/EnvDrift/cmd/envdrift@latest

# Or build from a clone of the repo:
go build -o bin/envdrift ./cmd/envdrift
./bin/envdrift version
```

Prebuilt binaries for Linux, macOS, and Windows (amd64 and arm64) are attached to each [release](https://github.com/dhjohan/EnvDrift/releases), with `SHA256SUMS`, `LICENSE`, and `THIRD_PARTY_NOTICES.md`. Binaries built from a clone report the VCS-stamped version (for example `0.1.1+dirty`); release binaries and `go install` report the tagged version.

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
envdrift 0.1.1
ENV_VALUE_DRIFT A
  compose=string(len=3)
  docker-cli=string(len=15)
  Key values differ across accepted profiles.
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

## Real-world usage

EnvDrift is a CI gate against a repository's own `.env.example`. It needs no
network, no credentials, and never stores the file:

```sh
envdrift check .env.example --format sarif --out env-drift.sarif
echo "exit: $?"    # 0 no drift, 1 drift, 3 incomplete, 4 all rejected, 2 error
```

Optionally supply a simulated base environment (a JSON object of strings) so
`${VAR}` interpolation is evaluated against known values instead of an empty
document:

```sh
envdrift check .env.example --base-env base.json --format text
```

GitHub Actions — any non-zero exit fails the build, and the report is uploaded
regardless of the verdict. The tool version is pinned so the gate is
reproducible; reserve `@latest` for local experimentation:

```yaml
name: env-drift
on: [push, pull_request]
jobs:
  envdrift:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@11d5960a326750d5838078e36cf38b85af677262 # v4
      - uses: actions/setup-go@40f1582b2485089dde7abd97c1529aa768e1baff # v5
        with:
          go-version-file: go.mod
      - name: compare certified profiles
        run: go install github.com/dhjohan/EnvDrift/cmd/envdrift@v0.1.3 && envdrift check .env.example --format sarif --out env-drift.sarif
      - uses: actions/upload-artifact@ea165f8d65b6e75b540449e92b4886f43607fa02 # v4
        if: always()
        with:
          name: env-drift.sarif
          path: env-drift.sarif
```

To see EnvDrift applied to realistic files, run it over the scenario corpus:
`fixtures/realworld/` (documented in [fixtures/realworld/README.md](fixtures/realworld/README.md)).

## Docs

- [docs/architecture.md](docs/architecture.md) — components, dependency boundaries, and ADRs
- [docs/behavior.md](docs/behavior.md) — frozen behavioral contract (value states, finding IDs, exit codes, filtering, redaction)
- [docs/profiles.md](docs/profiles.md) — profile pins and limitations
- [docs/json-schema.md](docs/json-schema.md) — report schema v1
- [docs/security.md](docs/security.md) — hermeticity and secret safety
- [docs/upstream-refresh.md](docs/upstream-refresh.md) — runbook for moving a certified upstream pin
- [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) — third-party licenses shipped in a release
- [SECURITY.md](SECURITY.md) — security policy and private vulnerability reporting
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