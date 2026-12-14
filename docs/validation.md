# Validation record

## Reproducible local tests

| Test | Result | Evidence |
|---|---|---|
| Intelligence unit tests | PASS | `go test -count=1 ./go/vt/vtgate/intelligence` |
| VTGate executorcontext tests | PASS | `go test ./go/vt/vtgate/executorcontext` |
| Race detector | BLOCKED | Windows toolchain has no GCC; WSL GCC exists but WSL Go is absent |
| Docker/Vitess cluster | BLOCKED | Docker daemon unavailable |
| MySQL shard E2E | BLOCKED | No runnable Vitess cluster was available |

No QPS, percentile, rejection-rate, CPU, memory, or fairness numbers are recorded until produced by a real, repeatable cluster run.

## Linux toolchain validation

Go 1.27.4 Linux amd64 was downloaded from the official Go distribution, SHA256 verified, and installed at `$HOME/.local/go` in WSL2. The Windows module cache contains approximately 1.0 GB of modules and was used for targeted synchronization. Offline VTGate compilation still requires additional transitive Linux modules; the missing set was identified by `GOPROXY=off` without changing `go.sum`.
