# Round 1 checks (HEAD e13839d)
| Command | Exit |
|---|---|
| make lint | 0 |
| make test (Go unit -race, api module, vitest, acceptance) | 0 |
| make test-e2e (61 WebKit specs incl. @perf) | 0 |
| make build | 0 |
| make check (clean tree) | 0 |

Perf spec: worst frame gap 24–29 ms vs 32.3 ms budget. BenchmarkMoveTaskRPC ≈ 0.16 ms/op.
Not verified: dragging a row in the real built app (agent lacks macOS Accessibility); pending human check.
