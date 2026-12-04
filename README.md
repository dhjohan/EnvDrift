# EnvDrift

[![CI](https://github.com/dhjohan/EnvDrift/actions/workflows/ci.yml/badge.svg)](https://github.com/dhjohan/EnvDrift/actions/workflows/ci.yml)
[![release](https://img.shields.io/github/v/release/dhjohan/EnvDrift)](https://github.com/dhjohan/EnvDrift/releases)
[![license](https://img.shields.io/github/license/dhjohan/EnvDrift)](LICENSE)
[![Marketplace](https://img.shields.io/badge/marketplace-envdrift-blue?logo=github)](https://github.com/marketplace/actions/envdrift)

![EnvDrift demo](docs/demo.gif)

EnvDrift compares how four pinned dotenv implementations parse the same file, exposing configuration drift before deployment — pure Go, no external runtimes.

## Why EnvDrift

Docker CLI `--env-file`, Compose, Node's `dotenv`, and Python's `python-dotenv` parse the same `.env` file differently: quoting, `$VAR` interpolation, escapes, and what counts as an error all vary. That drift usually surfaces at deploy time. EnvDrift runs one file through all four pinned implementations and reports exactly where they diverge.

## 60-second demo

Build (or install with `go install github.com/dhjohan/EnvDrift/cmd/envdrift@latest`):

```sh
go build -o envdrift ./cmd/envdrift
```

A CI-shaped `.env` (synthetic values only):

```sh
cat > ci.env <<'EOF'
IMAGE_NAME=${IMAGE_TAG}
REGISTRY=${REGISTRY:-registry.internal}
REF=refs/heads/main
DEFAULTED=${MISSING_KEY:-fallback}
ESCAPED_DOLLAR=\$HOME
EOF

cat > base.json <<'EOF'
{"IMAGE_TAG":"1.4.2","REGISTRY":"registry.internal","MISSING_KEY":""}
EOF
```

One file, four readers. By default the report shows **states and value lengths only** — never raw values:

```sh
$ envdrift check ci.env --base-env base.json
envdrift 0.1.5
ENV_VALUE_DRIFT DEFAULTED
  compose=string(len=8)
  docker-cli=string(len=24)
  node-dotenv=string(len=24)
  python-dotenv=empty
  Key values differ across accepted profiles.
ENV_VALUE_DRIFT ESCAPED_DOLLAR
  compose=string(len=1)
  docker-cli=string(len=6)
  node-dotenv=string(len=6)
  python-dotenv=string(len=6)
  Key values differ across accepted profiles.
ENV_VALUE_DRIFT IMAGE_NAME
  compose=string(len=5)
  docker-cli=string(len=12)
  node-dotenv=string(len=12)
  python-dotenv=string(len=5)
  Key values differ across accepted profiles.
ENV_VALUE_DRIFT REGISTRY
  compose=string(len=17)
  docker-cli=string(len=30)
  node-dotenv=string(len=30)
  python-dotenv=string(len=17)
  Key values differ across accepted profiles.
4 findings (0 ignored), exit 1
```

The same run with `--show-values` (values printed to stdout, a secret warning to stderr) makes the mechanism obvious:

```sh
$ envdrift check ci.env --base-env base.json --show-values
envdrift 0.1.5
ENV_VALUE_DRIFT DEFAULTED
  compose=string("fallback")
  docker-cli=string("${MISSING_KEY:-fallback}")
  node-dotenv=string("${MISSING_KEY:-fallback}")
  python-dotenv=empty
  Key values differ across accepted profiles.
ENV_VALUE_DRIFT ESCAPED_DOLLAR
  compose=string("\\")
  docker-cli=string("\\$HOME")
  node-dotenv=string("\\$HOME")
  python-dotenv=string("\\$HOME")
  Key values differ across accepted profiles.
ENV_VALUE_DRIFT IMAGE_NAME
  compose=string("1.4.2")
  docker-cli=string("${IMAGE_TAG}")
  node-dotenv=string("${IMAGE_TAG}")
  python-dotenv=string("1.4.2")
  Key values differ across accepted profiles.
ENV_VALUE_DRIFT REGISTRY
  compose=string("registry.internal")
  docker-cli=string("${REGISTRY:-registry.internal}")
  node-dotenv=string("${REGISTRY:-registry.internal}")
  python-dotenv=string("registry.internal")
  Key values differ across accepted profiles.
4 findings (0 ignored), exit 1
envdrift: warning: --show-values is enabled; the report may contain secrets
```

Three lessons from one file:

- **Interpolation splits the field.** Compose and `python-dotenv` expand `${VAR}`; Node `dotenv` and Docker CLI pass it through literally. The same `IMAGE_NAME` line is `1.4.2` to two readers and `${IMAGE_TAG}` to the other two.
- **Empty is not unset.** With `MISSING_KEY=""` present, Compose still uses the fallback (`fallback`, 8 chars) while `python-dotenv` yields an empty value — the same line produces three distinct values.
- **Escape handling differs.** `\$HOME` reads as a single `\` in Compose and as literal `\$HOME` (6 chars) elsewhere.

Exit `1` is the drift verdict, which is exactly what you want in CI. `--fail-on never` turns the tool into a pure reporter (`exit 0` on drift).

## Overview

EnvDrift is a library-level dotenv compatibility tool: it loads a single `.env` file and runs it through four certified profiles — Docker CLI (`pkg/kvfile`), Compose (`compose-go/dotenv.ParseWithLookup`), Node (`motdotla/dotenv`, default `parse()`), and Python (`python-dotenv`, `interpolate=True`) — then reports divergence in acceptance, key presence, nullness, or values. The binary is pure Go and hermetic (no Node/Python at runtime, no network, no telemetry, no shell execution) and emits deterministic text, JSON (schema v1), and SARIF 2.1.0 output for CI and agent workflows.

**Status:** `envdrift check` compares all four certified profiles (`docker-cli`, `compose`, `node-dotenv`, `python-dotenv`) with deterministic output and contract exit codes; all four are differential-certified against the pinned upstream oracles (50-case corpus, 400 fixed-seed differential cases, and 10 public OSS `.env.example` files). Reports are redacted by default (`--show-values` opts in with a warning), diagnostics go to stderr, and `--out` writes atomically.

## Install

1. **GitHub Action** — no toolchain in the job (full example in [Real-world usage](#real-world-usage)):

   ```yaml
   - uses: dhjohan/EnvDrift@v0.1.5
     with:
       path: .env.example
   ```

2. **Prebuilt binary** — attached to each [release](https://github.com/dhjohan/EnvDrift/releases), no Go toolchain needed, together with `SHA256SUMS`, `LICENSE`, and `THIRD_PARTY_NOTICES.md`:

   ```sh
   # Linux amd64; swap os_arch for your platform (see the release page and SHA256SUMS):
   curl -LO https://github.com/dhjohan/EnvDrift/releases/download/v0.1.5/envdrift_v0.1.5_linux_amd64
   chmod +x envdrift_v0.1.5_linux_amd64
   ./envdrift_v0.1.5_linux_amd64 version   # envdrift version 0.1.5
   ```

3. **Go toolchain (Go 1.26+)** — the CLI links only the pinned upstream Go parsers and the small dependency set they require (`compose-go`, `docker/cli`, `logrus`, `golang.org/x/sys`); the JSON-schema validator runs in tests only. Full attribution: [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

   ```sh
   # Install the CLI with the Go toolchain:
   go install github.com/dhjohan/EnvDrift/cmd/envdrift@latest

   # Or build from a clone of the repo:
   go build -o bin/envdrift ./cmd/envdrift
   ./bin/envdrift version
   ```

Binaries built from a clone report the VCS-stamped version (for example `0.1.5+dirty`); release binaries and `go install` report the tagged version.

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
envdrift 0.1.5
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

GitHub Actions — any non-zero exit fails the build, and the SARIF report is
uploaded to Code Scanning (PR annotations and the Security tab) and as a build
artifact regardless of the verdict. The binary is pinned to a release tag and
SHA256-verified on download, so the gate is reproducible; reserve `@latest` for
local experimentation.

Use the [GitHub Action](https://github.com/marketplace/actions/envdrift) — no Go
toolchain in the job:

```yaml
name: env-drift
on: [push, pull_request]
permissions:
  contents: read
  security-events: write  # required by upload-sarif
jobs:
  envdrift:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
      - uses: dhjohan/EnvDrift@v0.1.5
        id: drift
        with:
          path: .env.example
          format: sarif
          out: env-drift.sarif
      - uses: actions/upload-artifact@ea165f8d65b6e75b540449e92b4886f43607fa02 # v4
        if: always()
        with:
          name: env-drift.sarif
          path: env-drift.sarif
      - name: upload SARIF to Code Scanning
        uses: github/codeql-action/upload-sarif@e0e3dcbcfb87d699a50135fa81515a2f98d6cb3a # v3.39.5
        if: always()
        with:
          sarif_file: env-drift.sarif
      - name: report verdict
        run: |
          echo "exit code: ${{ steps.drift.outputs.exit-code }}"
          echo "drift: ${{ steps.drift.outputs.drift }}"
```

Action inputs mirror the CLI: `path` (required), `base-env`, `profiles`, `format`,
`out`, `fail-on`, `show-values`, `version` (release tag, default `v0.1.5`), and
`token` (only for private repositories). Outputs: `exit-code` (the contract exit
code) and `drift` (`true` on exit 1). Pinning the tag in `uses:` pins the tool;
`version` only needs overriding to test a different release.

Or bring your own toolchain (`go install` in a step) if you prefer:

```yaml
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: go.mod
      - name: compare certified profiles
        run: go install github.com/dhjohan/EnvDrift/cmd/envdrift@v0.1.5 && envdrift check .env.example --format sarif --out env-drift.sarif
```

pre-commit — the same gate as a local hook (needs `envdrift` on your `PATH`, see
[Install](#install); hook manifest: [.pre-commit-hooks.yaml](.pre-commit-hooks.yaml)):

```yaml
# .pre-commit-config.yaml
repos:
  - repo: https://github.com/dhjohan/EnvDrift
    rev: v0.1.5
    hooks:
      - id: envdrift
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
- [docs/demo.tape](docs/demo.tape) — vhs script that renders the demo GIF at the top (`vhs docs/demo.tape`)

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