# EnvDrift

EnvDrift compares how four pinned dotenv implementations parse the same file, exposing configuration drift before deployment — pure Go, no external runtimes.

EnvDrift is a library-level dotenv compatibility tool. It loads a single .env file and runs it through four pinned, certified profiles — Docker CLI (pkg/kvfile), Compose (compose-go/dotenv.ParseWithLookup), Node (motdotla/dotenv), and Python (python-dotenv, interpolate=True) — then reports any divergence in acceptance, key presence, nullness, or values. It is a self-contained pure-Go binary that runs hermetically (no Node/Python at runtime, no network, no telemetry, no shell execution) and emits deterministic text, JSON, and SARIF output for CI and agent workflows.

**Status:** Phase 0 skeleton. The analysis engine is not implemented yet; `envdrift check` reports incomplete analysis (exit `3`) until the comparator lands. `envdrift profiles` and `envdrift version` work today.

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

## Build and test

```sh
go test ./...
go build -o bin/envdrift ./cmd/envdrift
```

The full README with installation and usage examples is a Phase 7 deliverable.

## License

MIT — see [LICENSE](LICENSE).
