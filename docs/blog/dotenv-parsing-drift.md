# Your `.env` file means four different things

*Draft for publication (dev.to / personal blog / Hashnode). Every command and output below was produced by the shipped EnvDrift binary. Targets: platform engineers, DevOps, SREs. Ideal length: this is it — the piece is short on purpose.*

---

Your repository has one `.env`. Your stack reads it four different ways.

Docker CLI's `--env-file` reader, Compose's dotenv parser, Node's `dotenv`, and Python's `python-dotenv` do not agree on:

- whether `export KEY=…` is legal
- whether `${VAR}` is interpolated
- whether `${VAR:-default}` falls back on an *empty* variable
- what `\$` means
- whether a bare `KEY` line is an error, a `None`, or nothing
- whether a BOM or CRLF line ending is part of your value

Most of the time this doesn't matter. Then one day `IMAGE_NAME` deploys a container tagged `${IMAGE_TAG}`, or a Compose service gets `fallback` where Python got `""`, and you spend an afternoon on a bug that was decided months earlier by four opinionated parsers.

## Same file, four readers

Here is a CI-shaped `.env` (synthetic values):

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

[EnvDrift](https://github.com/dhjohan/EnvDrift) runs this one file through all four
pinned implementations and reports where they diverge:

```text
$ envdrift check ci.env --base-env base.json
envdrift 0.1.4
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

The default report is deliberately boring: states and value **lengths** only, never
raw values — safe to paste into an issue or a CI log. With `--show-values` the
mechanism is visible (and it warns on stderr, because your file may hold secrets):

```text
ENV_VALUE_DRIFT DEFAULTED
  compose=string("fallback")
  docker-cli=string("${MISSING_KEY:-fallback}")
  node-dotenv=string("${MISSING_KEY:-fallback}")
  python-dotenv=empty
```

Three things this one file teaches:

1. **Interpolation splits the field.** `IMAGE_NAME=${IMAGE_TAG}` is `1.4.2` to Compose and python-dotenv, and the literal `${IMAGE_TAG}` to Node and Docker CLI. Deploy the same repo with a different boot path and the tag changes.
2. **Empty is not unset.** With `MISSING_KEY=""` present, Compose still uses the fallback while python-dotenv yields an empty string. Same syntax, three distinct values.
3. **Escapes disagree.** `\$HOME` is a single backslash to Compose and literal `\$HOME` to the other three.

The interesting part isn't *which* reader is "right" — it's that all four are in
your stack simultaneously, in Docker, in Compose, in your Node tooling, and in your
Python tooling.

## Worse cases exist

Acceptance drift is where it gets expensive:

From the repo's scenario corpus (`fixtures/realworld/`, run after `go build`):

```text
$ envdrift check fixtures/realworld/01-compose-export.env
ENV_PARSE_ACCEPTANCE_DRIFT
  compose=missing
  docker-cli=rejected
  node-dotenv=missing
  python-dotenv=missing
  Profiles disagree on whether the input was accepted.
```

(`compose=missing` means Compose accepted the file and found no value for this
key; `rejected` means the reader refused the entire input — Docker CLI's
`--env-file` does not accept `export KEY=…`, so one prefixed line invalidates the
prefixed line invalidates the whole file for that reader. EnvDrift ships five of
these deployment-shaped scenarios in `fixtures/realworld/` (synthetic values only).

## Catch it in CI

One step, no Go toolchain in the job:

```yaml
- uses: dhjohan/EnvDrift@v0.1.5
  with:
    path: .env.example
    format: sarif
    out: env-drift.sarif
```

Non-zero exit fails the build; the SARIF output uploads to whatever you like.
`fail-on: never` turns it into a pure reporter, drift visible but never blocking.

Or without the action:

```sh
go install github.com/dhjohan/EnvDrift/cmd/envdrift@latest
envdrift check .env.example --format sarif --out env-drift.sarif
```

## Why a deterministic, offline comparator

Four differences make EnvDrift usable as a gate rather than a curiosity:

- **Pinned, certified readers.** Each profile is a real upstream library at a pinned commit (docker/cli v29.10.1, compose-go v2.17.0, motdotla/dotenv v18.0.10, python-dotenv v1.2.4), differential-certified against the upstream oracles on a fixed corpus.
- **Frozen contract.** Stable finding IDs, a documented exit-code precedence (`2 → 3 → 1 → 4 → 0`), byte-identical output between runs — no timestamps, no host environment, no telemetry.
- **Redaction by default.** Reports show states and lengths, not values, so logs stay pasteable.
- **Payloads are data.** A value like `$(touch ...)` is never executed; the tool has no shell.

## Try it on your repo

```sh
go install github.com/dhjohan/EnvDrift/cmd/envdrift@latest
envdrift check .env.example --format text
```

If your `.env.example` comes out clean, you learned your four readers agree. If it
doesn't, you just found a deploy-time bug in one command.

- Repo: https://github.com/dhjohan/EnvDrift
- Frozen contract: `docs/behavior.md`
- Scenario corpus: `fixtures/realworld/`