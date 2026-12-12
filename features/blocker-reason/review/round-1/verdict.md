# Round 1 verdict: DONE
None of the nine reviewers raised a blocking or major finding. The 8 minor findings are either real but cheap to defer, or contradicted by settled.md. All checks pass. The only red result is `make test-e2e` (exit 2), and that is the two `reorder-perf.spec.ts` @perf frame-budget specs. Both passed when re-run alone, the feature doesn't touch drag code, and this exact flake is a confirmed learning (/Users/nacx/src/dayplan/.factory/learnings.md:55). Under that learning's rule it is not a failing check.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| ARCH-1 | minor | The `core.Planner` port doc comments still describe the old reopen/status rules | I checked /Users/nacx/src/git-worktrees/dayplan-blocker-reason/internal/core/core.go:55-72 and it is real. UncompleteTask, StartTask and StopTask don't mention the restore or the note clear. SetPhase still says "setting the phase it already has is a no-op", which is wrong once a note is passed. This is comments only, the proto docs (the public contract) are correct, and there is no behaviour impact. Fold it into the learn/docs pass or the next change to core.go. A whole re-review round for comment text isn't worth it. |
| PRAC-1 | minor | Pasting U+2028, U+2029, U+0085, \v or \f into a note input only surfaces as a server error | Real but rare. The prediction rolls back and an error toast appears, so no data is corrupted. Follow-up: normalise those characters to a space in `tasks.svelte.ts` `setPhase`/`setStatusNote`. |
| PRAC-2 | minor | Raw U+2028/U+2029 bytes in test source (`validate_test.go:69-70`, `note_test.go:158-159`) | Readability. gofmt doesn't normalise them, so the tests are valid today. Switch them to ` `/` ` escapes the next time these files are touched. |
| CONS-1 | minor | Phase short names are duplicated across acceptance packages | The reviewer recommends no action until a third package needs them. Then move them into `harness`. |
| UI-1 | minor | The expanded status line draws the To do and In progress SVGs inline | The reviewer called the fix optional. Possible follow-up: move them into StatusGlyph. |
| UI-2 | minor | Hard-coded pixel padding and radius in the new styles | The values match the neighbouring link-popover and row literals. Low impact. |
| UX-1 | minor | The note in the status tag's tooltip can't be reached by keyboard focus | This follows the existing `tabindex="-1"` tag pattern, and the full note can be reached by expanding the row. Worth a VoiceOver check later. It may need the note added to the row's `aria-description`. |
| UX-2 | minor | The picker's footer hints don't change while the note line has focus | The reviewer called it optional polish. |

## Rejected
| ID | Reason |
|---|---|
| SPEC-1 | settled.md:28 already records the note click opening the picker on the note line as part of the approved design (option 1). The slice-5 wiring deviation is in settled.md:26. |

## Re-review scope for next round
None (DONE).

## Learnings candidates
- **Update the brain after this feature (ARCH).**
  - architecture.md "One completion rule": `SetPhase(Done)` now shares `Service.complete` with `CompleteTask`.
  - abstractions.md:41: `WithPhase` also clears `StatusNote` and resets `ReopenPhase`, and `Reopen` restores `ReopenPhase`.
  - abstractions.md:70 and :127: seven statuses, keys 1–7, plus a note line.
  - abstractions.md:84: server `Task.blocked` includes the Blocked phase. `TaskStore.blocked(id)` stays link-only. Parity is `blocked(id) || isBlockedStatus(phase)`.
  - Add the `lib/phase.ts` mirrors (`completed`, `reopened`, `withPhase`, `withStatusNote`) as "change both together" with the domain.
- **Recipe rule (ARCH-1).** When a change alters what a transition does, rewrite the doc comments on the Go `core.Planner` port alongside the proto docs. Designs should list both.
- **Conventions gap (ARCH).** `internal/adapter/connectapi/validate_test.go` tests proto constraints against the pinned protovalidate runtime, but conventions.md:101 says "never adapter unit tests". The brain should either record this as a permitted exception or move such tests to acceptance.
- **Client-side input rule (PRAC-1, candidate).** When the server rejects characters that an `<input>` keeps on paste (Unicode line separators), the store intent should normalise them before sending. That way the client never sends a value the core rejects.
- **Test-source rule (PRAC-2, candidate).** Write invisible or ambiguous Unicode in test literals as escapes, never as raw bytes.

Relevant paths:
- Reviewer reports and checks: /Users/nacx/src/dayplan/.factory/features/blocker-reason/review/round-1/
- Stale port docs: /Users/nacx/src/git-worktrees/dayplan-blocker-reason/internal/core/core.go
