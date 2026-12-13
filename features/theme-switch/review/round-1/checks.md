# Round 1 checks (HEAD c5f7aee, run in the worktree)

| Command | Exit | Notes |
|---------|------|-------|
| `make check` | 0 | clean tree after gen + license + format |
| `make lint` | 0 | golangci-lint 0 issues; svelte-check 0 errors / 0 warnings; prettier; e2e typecheck |
| `make test` | 0 | vitest 1104 passed; Go unit (incl. `appearance_test.go`) and every acceptance package ok |
| `GOOS=linux CGO_ENABLED=0 go vet -tags purego .` | 0 | the cgo file is excluded off darwin+cgo (CI's Linux jobs) |
| `E2E_PORT=4791 make test-e2e` | 1 | 383 passed, 2 failed, both `@perf` (CI skips @perf): `calendar-perf` "view switches render within 50 ms" (51–52 ms) and `reorder-perf` (33–34 ms vs 32.3). Both re-run alone fail the same on main 726162b in a scratch worktree (calendar 51–52 ms, reorder 33 ms): machine load, not this diff. All 18 `theme-switch.spec.ts` tests pass. |
| Installed app (bundle copy `dev.nacx.dayplan.themecheck`, scratch DB) | — | launches, "ui ready", no ui error, Appearance button drawn. Live native checks (AC-11 etc.) need the human: the agent's frontmost guard refused keystrokes. |
