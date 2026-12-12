# Round 2 verdict: DONE
FX-1 (PRAC-1) is fixed, and I checked it in the code. In `StatusMenu.svelte:77-92`, Escape returns early so it still bubbles to Popover's root and closes the menu. Every other key, modified keys included, stops at `.items` before the early return for modifiers and composition. `preventDefault` is called only on the keys the menu uses. TaskList, CalendarGrid and App have no keydown capture handlers, so both hosts are covered. A new e2e test checks that ⌘⌫, `x` and `p` with the menu open leave the task unchanged. The round's findings are all minor. Lint, test and check are green. The only e2e failure was the `@perf` frame-timing spec `swipe-perf.spec.ts:105`, which this feature didn't change; it passed 3/3 when re-run alone, and task-statuses.spec.ts passed 13/13. The round-1 e2e re-run that was still pending came back green (exit 0, 235 passed).

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|----|----------|-------|--------|
| CONS-1 (round 2; same as round-1 ARCH-1/CONS-2/UI-1) | minor | The check-glyph CSS is copied in StatusMenu and TaskRow | Done on purpose and documented: the AC-17 e2e reads the row button's own border. Both copies now have a "change both together" comment. Extract a `StatusCheck` component or a stylesheet keyed on `data-status` when a third consumer appears. |
| Round-1 deferrals (CONS-1/UI-2, PRAC-2, SPEC-1 Popover anchor-follow, TEST-1, UX-1) | minor | See round-1 verdict | Still deferred. Round-1 PRAC-3 (comment lines over 100 columns) was fixed in this round. Include the rest in the final report. |
| SPEC-1 (round 2) | minor | The picker handles Home and End, which the spec doesn't list | These are standard WAI-ARIA menu keys and harmless (the same item was rejected as SPEC-2 in round 1). Keep them and mention them in the final report. |

## Rejected
| ID | Reason |
|----|--------|
| none | |

## Re-review scope for next round
None. The feature is done.

## Learnings candidates
- **conventions.md, "Popover keys" / modal overlays:** a child menu under a Popover root that owns Escape stops propagation of every key except Escape, modified keys included. It calls `preventDefault` only on the keys it uses. Cite `ui/src/lib/components/StatusMenu.svelte:77-92` as the reference implementation. A popover with a text input (LinkPopover) stops propagation only for the keys it handles. Add this to the design checklist for future popovers, such as the date popover. Sources: round-1 PRAC-1 and round-2 CONS and PRAC.
- **Learnings still open from round 1:**
  - abstractions.md: mark the stale `phase.ts` entry `(branch: priority-marker)`.
  - abstractions.md: add the new entries (`status.ts`, StatusGlyph, StatusMenu, Popover `role`/`restore` and anchor-follow, `RowActions.setPhase`, `TaskStore.setPhase`).
  - Write down the host recipe for a row-anchored menu, and extract it into a shared controller when a third host appears.
  - conventions.md: record the Go pattern of an inverse `xToProto` map with a core-wrapped ErrInvalid.
  - Spec template: add a "Security considerations" line.
- **Shared visual pieces:** when a component deliberately copies another's CSS, both sides carry a cross-reference comment, and the copy is extracted when a third consumer appears.

Relevant paths:
- /Users/nacx/src/git-worktrees/dayplan-task-statuses/ui/src/lib/components/StatusMenu.svelte
- /Users/nacx/src/git-worktrees/dayplan-task-statuses/test/e2e/task-statuses.spec.ts
- /Users/nacx/src/dayplan/.factory/features/task-statuses/review/round-2/checks.md
