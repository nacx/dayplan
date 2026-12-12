# Round 1 verdict: FIX
One finding is verified as blocking. While the status menu is open, keys it doesn't handle reach the views' window handlers. So ⌘⌫, `x`, Space, `p`, `l`, `n`, `/` and Shift+S act on the task behind the menu. This breaks the confirmed "Popover keys" convention. All other findings are minor or duplicated, contradict settled.md, or are not worth the churn. All checks are green. The conductor's e2e re-run result has not been appended to checks.md yet. Confirm it is green before the next verdict.

## Fix brief
### FX-1 (from PRAC-1) The status menu must stop row keys from reaching the window handlers
- **Where:** `ui/src/lib/components/StatusMenu.svelte`, `keydown` (lines 74-87), and its test `ui/src/lib/components/StatusMenu.test.ts:139-144` ("leaves other keys alone").
- **Problem:** Focus sits on a `div role="menuitemradio"`, which is not a text field. The handler returns early, without `stopPropagation`, in two cases: when Meta, Ctrl or Alt is held, and for any key it doesn't handle. `TaskList.svelte:632` and CalendarGrid's window `keydown` skip only on `defaultPrevented`, composition or a text field. So with the menu open on task T:
  - ⌘⌫ deletes T.
  - `x` or Space changes T's status while the menu stays open.
  - `p` changes T's priority.
  - `l` opens a second popover.
  - `n` or `/` moves focus out of the menu and leaves it open.
  - Shift+S re-runs openStatus.
  
  conventions.md › TypeScript › "Popover keys" says a popover with focus on a non-text element must stop key propagation itself.
- **Expected outcome:**
  - While the menu is open, no keydown other than Escape reaches the window or view handlers. That includes modified keys such as ⌘⌫.
  - Escape must still reach Popover's root handler, so it closes the menu as today.
  - Call `preventDefault` only on the keys the menu uses, so typing behaviour elsewhere is unchanged.
  - Blocking ⌘Z/⌘⇧Z while the menu is open is acceptable. If you let undo/redo through on purpose, list them explicitly and keep blocking everything else.
  - Replace the "leaves other keys alone" test with one asserting that `j`, `x`, Space and Meta+Backspace do not reach the window.
  - Ideally add one e2e or host-level check that ⌘⌫ with the menu open doesn't delete the task, in the day list at least.
  - Check the same fix covers both hosts, TaskList and CalendarGrid. It should, because they share StatusMenu.

## Deferred
| ID | Severity | Title | Reason |
|----|----------|-------|--------|
| CONS-1, UI-2 | major / minor | The picker's open/close wiring (`statusing`, `pressedOn` capture, close effect, StatusMenu block) is copied in TaskList and CalendarGrid | Verified as real duplication. But the two hosts have different selection models (CalendarGrid needs `day`, `rowIn` and the period/focus effects), and the shared part is about 20 lines. Extract a controller or `StatusPicker` when a third row-anchored menu host appears (for example the link-ui calendar host). Recorded as a learnings candidate. |
| ARCH-1, CONS-2, UI-1 | minor | StatusMenu duplicates TaskRow's check-box CSS (about 35 lines) | Intentional and documented (slice 4): the AC-17 e2e reads the button's own border. A `boxed` mode on StatusGlyph is a later cleanup. At minimum, cross-reference comments are welcome if FX-1 touches the file. |
| PRAC-2 | minor | Duplicate `validClient` in `Service.SetPhase` | Harmless. Behaviour is unchanged. |
| PRAC-3 | minor | New HTML comment lines are over 100 columns (Popover:20,36; TaskRow:19,23; TaskList:25) | Cosmetic. Prettier doesn't reflow them. Fold it into FX-1's commit only if convenient. |
| SPEC-1 | minor | Popover follows its anchor during ancestor transitions (affects all Popover users) | A justified placement fix with a unit test, and no other behaviour change. Mention it in the final report. |
| TEST-1 | minor | No test for Ctrl+click, or for the picker closing when its task disappears | No AC covers these. Ctrl+click needs a human check in the real app (WebKit/Playwright limitation). A TaskRow unit test for `ctrlKey` would be cheap later. |
| UX-1 | minor | The Done and In progress tooltips don't mention right-click for status | AC-17 is met: both tooltips name the status. The discoverability tweak can come later or be decided by the human in the final report. |

## Rejected
| ID | Reason |
|----|--------|
| CONS-3 | Contradicts settled.md [design]: the store's read check stays on the wide int on purpose, because a narrowing conversion wraps (ARCH-1 of the design critique). No new failure mode. |
| SPEC-2 | Home and End are standard WAI-ARIA menu keys. They add no user-visible risk and don't conflict with the spec. |
| SPEC-3 | Follows from the spec's "a press outside the picker closes it". The reviewer also proposes no fix. |
| UX-2 | Matches the existing row pattern (the check is also `tabindex=-1`). Keyboard users have Shift+S. |
| UI-3 | The px literals mirror TaskRow's existing values, and the design adds no tokens (settled). There is no matching token. |

## Re-review scope for next round
practices (PRAC-1), consistency, plus the checks re-run (make lint, make test, make test-e2e).

## Learnings candidates
- **Popover keys (conventions.md):** state how to apply the rule when Popover's root owns Escape. A child menu stops propagation of every key except Escape, modified keys included. Also add this convention to the design checklist for any new popover whose focus is not on a text field. A design that lists only the keys a menu handles gets read as "everything else passes through" (PRAC-1).
- **abstractions.md: fix a stale entry.** It lists `ui/src/lib/phase.ts` (`isDone`/`isDoing`) as confirmed, but that file exists only on the unmerged priority-marker branch. Add the `(branch: priority-marker)` marker.
- **abstractions.md: add new entries:**
  - `lib/status.ts` (`STATUSES`/`statusInfo`/`isWaiting`)
  - `StatusGlyph.svelte`
  - `StatusMenu.svelte`
  - Popover's `role`/`restore` props and its anchor-follow during ancestor transitions
  - `RowActions.setPhase`/`transition`
  - `TaskStore.setPhase`
- **Host recipe for a row-anchored menu:** `statusing` state, a close `$effect.pre`, the `pressedOn` window-capture guard (registered before Popover's), and mounting after `PageTrack`. Extract it into a shared controller when a third host appears (CONS-1, UI-2).
- **Go:** the "inverse of the `xToProto` map, with a core-wrapped `ErrInvalid`" pattern (`priorityFromProto` → `phaseFromProto`) is worth recording in conventions.md.
- **Spec template:** add a one-line "Security considerations" section, even when it only says "no new trust boundary".

Relevant paths:
- /Users/nacx/src/git-worktrees/dayplan-task-statuses/ui/src/lib/components/StatusMenu.svelte
- /Users/nacx/src/git-worktrees/dayplan-task-statuses/ui/src/lib/components/StatusMenu.test.ts
- /Users/nacx/src/git-worktrees/dayplan-task-statuses/ui/src/lib/components/TaskList.svelte
- /Users/nacx/src/git-worktrees/dayplan-task-statuses/ui/src/lib/components/CalendarGrid.svelte
- /Users/nacx/src/dayplan/.factory/features/task-statuses/review/round-1/checks.md (e2e re-run result still pending)
