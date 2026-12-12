# Round 2 checks (HEAD 57eb783; merge of origin/main b449b40 at 88b2d72)
| Command | Exit |
|---|---|
| make lint | 0 |
| make test (Go unit -race, api module, vitest 74, acceptance incl. dock-badge) | 0 |
| make test-e2e (62 WebKit specs incl. @perf) | 0 |
| make build | 0 |
| make check (clean tree) | 0 |

Note: the @perf spec failed once at load ~10 during the fixer's merge check (43 ms, then 37 ms in 1 of 6 reruns) and passed otherwise; passed here at load ~5.
Note: the fixer edited the brain's conventions.md ("Shared acceptance helpers" line) mid-feature per FX-2; to be confirmed in learn.
Not verified: dragging a row in the real built app (pending human).
