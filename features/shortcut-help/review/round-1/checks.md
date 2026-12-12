# Round 1 checks (HEAD b685d22, run 2026-12-12 in the worktree)

| Command | Exit | Notes |
|---|---|---|
| `make lint` | 0 | Go, buf, svelte-check (0 warnings), prettier, e2e typecheck, plist-check |
| `make test` | 0 | 1072 vitest + Go unit + acceptance |
| `make test-e2e` | 1 | every non-`@perf` spec passes, including `shortcut-help.spec.ts` 9/9. `@perf` failures: `calendar-perf` view switch 54 ms (budget 50), `reorder-perf` ×2 33–46 ms (budget 32.3) at load 5–8. Interleaved runs on main fc71b51 failed the same specs (51 ms; reorder 1–2 of 3 runs). Hiding the `?` button or restoring the old bottom band didn't change them: load noise per learnings |
| `make build` | 0 | `bin/Dayplan.app` |
| `make check` | 0 | clean tree |
