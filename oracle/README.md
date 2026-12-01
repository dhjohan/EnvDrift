# Oracles (test-only tooling)

The oracle runners execute the **pinned upstream implementations** over the
fixture corpus and record provenance-tagged, structured outcomes. They are the
truth source for golden tests; the production binary never calls them and never
requires Node or Python at run time. This directory is a separate Go module so
the production module stays dependency-light.

## Runners (one per certified profile)

| Profile | Runner | Pinned dependency |
|---|---|---|
| `docker-cli` | `cmd/goracle` (Go) → `github.com/docker/cli/pkg/kvfile` | docker/cli v29.10.1 (`go.mod`/`go.sum`) |
| `compose` | `cmd/goracle` (Go) → `compose-go/v2/dotenv.ParseWithLookup` (the certified entrypoint; it strips the UTF-8 BOM before parsing) | compose-go v2.17.0 (`go.mod`/`go.sum`) |
| `node-dotenv` | `node/runner.cjs` → `dotenv.parse()` (default regex parser) | dotenv 18.0.10 (`node/package-lock.json`) |
| `python-dotenv` | `python/runner.py` → `dotenv_values(interpolate=True)` | python-dotenv 1.2.4 (`python/requirements.txt`, hash-pinned) |

Every runner receives the fixture path and `fixtures/base-env.json`, and uses
**only** that explicit simulated environment (the Python runner replaces
`os.environ` entirely; the Go runners pass a lookup function; the Node runner
replaces `process.env`). No host environment leaks in.

## Commands

```sh
python oracle/run_all.py --setup          # provision locked deps (go build, npm ci, venv + hash-pinned pip)
python oracle/run_all.py --write          # regenerate oracle/outcomes/golden.jsonl
python oracle/run_all.py --check          # fail if a fresh run is non-deterministic or differs from the committed golden
```

Each runner invocation prints one JSON outcome: `{accepted, error?, values}`
where each value is `{state: null|empty|string, value?}`.

## Golden rules

- Golden outcomes are generated **only** by these pinned upstream runners.
- Never regenerate expectations from EnvDrift itself; never hand-adjust an
  upstream result; permanent xfail entries are forbidden.
- Committed fixtures (`fixtures/cases/`) contain synthetic values only.
- `--check` runs the corpus twice and requires byte-identical outcomes, then
  compares against the committed `oracle/outcomes/golden.jsonl`.
- JSON cannot represent invalid UTF-8: Go's `encoding/json` replaces invalid
  bytes with U+FFFD when serializing, so goldens store that sanitized form.
  Differential tests normalize adapter values with `strings.ToValidUTF8`
  before comparing; the report layer's JSON encoder applies the same
  sanitization, keeping end-to-end output deterministic.
- CI (`.github/workflows/oracle.yml`) runs `--setup --write` + `--check` on
  Linux, macOS, and Windows, on PRs touching `oracle/**`/`fixtures/**`, on
  manual dispatch, and weekly. Material platform differences must be
  investigated and either modeled or excluded from the certified envelope.
