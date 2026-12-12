# Round 2 verdict: DONE
Everything from round 1 is fixed, and I checked the main one in the code myself. FX-1: in `internal/core/pending.go:48-60`, a later registration now goes through `notifyPending` while the lock is held, before the new channel is added and primed. FX-2 (the depguard rule) and FX-3 (the doc and guard corrections) are in too. All checks are green, including the repeated race run. The only new finding is minor and doc-only (PRAC-1), so I'm deferring it. Not worth another round. The manual installed-app checks (AC-6..AC-9) are still with you and needed before sign-off.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1 | minor | The `WatchPendingCount` proto doc says the stream "ends with OK when the server shuts down", but nothing does that | **Verified:** the handler (`internal/adapter/connectapi/server.go:215-231`) only returns when the request context is cancelled or the channel closes. `http.Server.Shutdown` (`test/e2e/server/main.go:91`) doesn't cancel the contexts of handlers that are still running. In the app the API runs in-process, so the stream just ends when the process exits. The round-1 brief asked for this wording, so the inaccuracy is mine. It's doc-only, with no behaviour or AC impact, which is why it isn't worth a round. **To fix at sign-off:** change `api/dayplan/v1/planner.proto:157-158` to say the stream "ends when the client cancels or the connection closes (e.g. on server shutdown); a client that still wants updates resubscribes". Then regenerate and run `make breaking`. |
| CONS-1 | major | Three copies of the settable test clock | Carried over from round 1. It's a cross-feature test refactor and should be decided at learn time. |
| CONS-2 | major | dock-badge acceptance helpers duplicate today-list's | Carried over from round 1. It's a separate harness cleanup. |
| SPEC-1 | minor | The UI's first `Window.Show()` can race with a close made before it | Carried over from round 1. Revisit if it shows up in the manual checks. |
| SPEC-2 / TEST-1 | minor | AC-6..AC-9 not yet checked on the installed app | Pending with you by design. Required before sign-off. |
| UX-1 | minor | Hiding and reopening while full screen or minimized not checked | Carried over from round 1. It's on the manual checklist. |
| PRAC-5 (r1) | minor | Polling sleep in `waitPendingDay` | Carried over from round 1. The poll is bounded, so it's acceptable. |

## Rejected
| ID | Reason |
|---|---|
| — | No round-2 findings rejected. The API, consistency and spec reviewers had no findings. |

## Re-review scope for next round
None (DONE). If PRAC-1 is fixed at sign-off, a `buf lint` and `make breaking` run is enough.

## Learnings candidates
- **Latest-value streams** (conventions.md, Concurrency/Change stream): any path that recomputes the shared "last sent" state must send a changed value to every existing subscriber, not just the caller. Examples are a new registration, a reconnect or a recount. API raised this in both rounds, and the FX-1 fix confirms the rule.
- **Streaming and shutdown** (conventions.md, Go): `http.Server.Shutdown` doesn't cancel the contexts of streaming handlers that are still running. A long-lived stream needs a `BaseContext` that gets cancelled before `Shutdown`, or an explicit shutdown signal. API docs must not promise a clean end without one. More generally, stream lifecycle docs must describe what the handler actually does (from PRAC-1).
- Carried over from round 1, still to decide at learn time:
  - Where the shared test clock lives (`internal/testutil`?).
  - Shared acceptance helpers go in `test/acceptance/harness`.
  - Brain drift to fix in the architecture docs: `apphttp.Route`, the dockbadge adapter row, the `PendingCount` seam, `core.Option`/`WithDayCheck`, `harness.NewClientWith`/`SettableClock`.
  - The checklist rule that a closed window must not be reopened, covering full screen and minimized.
  - A layer rule that is stricter than its layer's shared rule needs its own depguard rule.

What I checked: `/Users/nacx/src/dayplan/.factory/features/dock-badge/review/round-2/{api,consistency,practices,spec,checks}.md` and the round-1 verdict. In the worktree I read `/Users/nacx/src/git-worktrees/dayplan-dock-badge/internal/core/pending.go`, `/Users/nacx/src/git-worktrees/dayplan-dock-badge/internal/adapter/connectapi/server.go` and `/Users/nacx/src/git-worktrees/dayplan-dock-badge/api/dayplan/v1/planner.proto`.
