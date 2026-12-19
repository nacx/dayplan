# Round 2 checks (at 52e000c)

| Command | Exit | Notes |
|---|---|---|
| `make check` | 0 | clean tree |
| `make lint` | 0 | |
| `make test` | 0 | unit (-race) + acceptance (-race), incl. AC-16's new out-of-range stamp case |
| `make test-e2e` | pending | running at round start; result appended below |
| `make test-e2e` (full, at 52e000c, run while 3 reviewers worked) | 2 | 400 passed, 1 failed: links.spec.ts:227 "Cmd+Z undoes a link and Cmd+Shift+Z redoes it" (element not found) |
| `make test-e2e E2E_ARGS=links.spec.ts` (at a92e2d0) | 0 | 8 passed |
| same test `--repeat-each=10` (at a92e2d0) | 0 | 10 passed: treated as a load flake; the full suite re-runs before DONE |
