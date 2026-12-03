# Real-world scenarios

Deployment-shaped `.env` files with **synthetic values only**, complementing the
50-case synthetic corpus (`fixtures/cases/`) and the public OSS fixtures
(`fixtures/public/`). Each file models a pattern that occurs in real projects,
and each produces **documented, explained drift** rather than arbitrary noise.

Run any of them:

```sh
go build -o bin/envdrift ./cmd/envdrift
./bin/envdrift check fixtures/realworld/01-compose-export.env \
  --base-env fixtures/realworld/base-env.json
```

`base-env.json` is the simulated environment shared by every scenario: it is
passed explicitly, so no host environment participates.

## Observed behavior

All findings below were produced by the shipped binary and are asserted by
`internal/cli/cli_realworld_test.go` and by the `realworld …` probes in
`scripts/verify.{sh,ps1}` (see `docs/feature-map.md`).

| Scenario | Models | Observed drift (exit `1` each) | What it teaches |
|---|---|---|---|
| `01-compose-export.env` | Compose file using `export KEY=…` prefixes and `${VAR:-default}` | `ENV_PARSE_ACCEPTANCE_DRIFT` (docker-cli rejects: *variable 'export APP_ENV' contains whitespaces*), `ENV_VALUE_DRIFT` × 3 | Docker CLI's `--env-file` does not accept `export`; one prefix line invalidates the whole file for that reader |
| `02-ci-interpolation.env` | CI pipeline env built from defaults and refs | `ENV_VALUE_DRIFT` × 5 (`IMAGE_NAME`, `REGISTRY`, `MIXED`, `DEFAULTED`, `ESCAPED_DOLLAR`) | Compose/Python interpolate; docker-cli/Node pass `$VAR` through literally; `\$` escaping splits them further |
| `03-node-app.env` | Node dotenv: quoting, inline comments, duplicates, bare key | `ENV_KEY_PRESENCE_DRIFT` (`BARE_KEY`: Python `null`, others missing), `ENV_VALUE_DRIFT` × 6 | A bare key is Python `None` and simply absent elsewhere; docker-cli keeps `""` as a literal two-character string while the others read an empty value |
| `04-multiline-unicode.env` | Windows-authored file (BOM + CRLF) with a multiline certificate | `ENV_PARSE_ACCEPTANCE_DRIFT` (docker-cli rejects), `ENV_VALUE_DRIFT` (`CERT`: compose 68 chars vs Node/Python 65) | BOM/multiline/CRLF handling differs per reader; multiline values pick up line-ending noise differently |
| `05-shell-payload.env` | `$(touch …)`, backticks, `\$(id)` | `ENV_VALUE_DRIFT` (`PAYLOAD_BACKTICK`) | Shell-looking values are **data**: EnvDrift never executes them (`--fail-on never` → exit `0`); backtick escape handling differs per reader |

## Rules for this directory

- Values stay synthetic; never record real secrets or host values.
- Expected drift comes from the upstream-certified readers — observe it with the
  binary, then assert rule IDs and exit codes (never lengths or raw values).
- New scenarios need: a file here, a row in this table, and matching probes in
  both `scripts/verify.sh` and `scripts/verify.ps1`, plus a `docs/feature-map.md` row.
- `04-multiline-unicode.env` must keep its UTF-8 BOM and CRLF line endings; rewriting
  it with LF changes the certified behavior this scenario demonstrates.