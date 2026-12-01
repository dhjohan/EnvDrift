# Benchmark trends

Informal adapter benchmarks (`internal/adapters/bench_test.go`), run with
`go test ./internal/adapters -bench='Adapters' -benchmem -benchtime=1s`.
These are **trends only — CI has no wall-clock performance gates.**

Environment: Windows 11, Intel Core i5-8500 @ 3.00 GHz, Go 1.27.4.

| Profile | 10 KiB | 100 KiB | 1 MiB |
|---|---|---|---|
| `docker-cli` | 53 µs/op (60 KB, 441 allocs) | 585 µs/op (806 KB, 4.3k allocs) | 7.3 ms/op (8.1 MB, 43.8k allocs) |
| `compose` | 244 µs/op (153 KB, 2.6k allocs) | 2.71 ms/op (2.0 MB, 25.7k allocs) | 27.8 ms/op (17.6 MB, 262.6k allocs) |
| `node-dotenv` | 235 µs/op (159 KB, 1.3k allocs) | 2.62 ms/op (2.0 MB, 12.9k allocs) | 25.1 ms/op (17.7 MB, 131.5k allocs) |
| `python-dotenv` | 227 µs/op (184 KB, 2.6k allocs) | 2.53 ms/op (2.1 MB, 25.7k allocs) | 28.5 ms/op (21.2 MB, 262.6k allocs) |

Observations:

- `docker-cli` is an order of magnitude cheaper than the others (thin wrapper
  over a line scanner, no quoting/interpolation work).
- The three other adapters scale roughly linearly with input size; the
  upstream `compose-go` parser and the two hand-written ports are in the same
  ballpark, which is a reasonable fidelity/performance trade-off for v0.1.
- Allocation counts for the two ports (`node-dotenv`, `python-dotenv`) are
  comparable to the upstream `compose-go` parser, so there is no evidence of a
  pathological implementation.
