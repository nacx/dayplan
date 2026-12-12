# Round 1 verdict: FIX
Checks are green: lint, test, build, breaking and e2e 116/116 at 38ea198. All 28 ACs are met or accepted, and security found nothing. Four verified issues must be fixed. The acceptance helpers break a confirmed brain convention (the same blocking finding as in drag-reorder). The spec's rollout line requires the view keys in the footer hints, and they are missing. AC-28 has no README row and no AC-labelled test. The grid's filter count shows the wrong number. Each fix is small. Nothing requires a design or spec change.

## Fix brief

### FX-1 (from ARCH-1, CONS-2) Generic acceptance helpers belong in the harness
- **Where:** `test/acceptance/calendar-views/move_test.go:38-79` (`moveTo`, `sameDay`, `dayTitles`/`wantDay`) and `test/acceptance/drag-reorder/helpers_test.go:93-96` (`sameDay`).
- **Problem:** `sameDay` is copied verbatim into a second feature folder. `moveTo` is a second MoveTask wrapper next to drag-reorder's `moveReq`/`move`. conventions.md "Shared acceptance helpers" (confirmed) says a generic helper goes into the harness, and learnings.md records exactly this as a blocking finding in drag-reorder.
- **Expected outcome:**
  - An exported `SameDay` is appended at the end of `test/acceptance/harness/helpers.go`. Both feature folders use it, and no local copy remains.
  - A harness `Move` helper (client, id, day, after, before; it fails the test on error) is appended there too, and calendar-views uses it instead of `moveTo`. Drag-reorder's `moveReq` may stay as its feature-specific wrapper, since it also carries the session and the raw-error path. Building it on the harness helper is optional.
  - Promoting `DayTitles`/`WantDay` is optional.
  - Run `go test ./test/acceptance/...` and keep it green.

### FX-2 (from UX-1, UI-1) Footer key hints: add the view keys and share the hints/kbd piece
- **Where:**
  - `ui/src/lib/components/TaskList.svelte:491-502` and `CalendarGrid.svelte:573-585` (the footers)
  - `kbd` CSS in `TaskList.svelte:506`, `CalendarGrid.svelte:588` and `CommandBar.svelte:181` (and the existing near-copy at `LinkPopover.svelte:284`)
- **Problem:**
  - spec.md:316-317 (Rollout) requires "The key hints in the footer list `w`/`m`/`L`." Neither footer has them, and `t` (today) is missing from the grid footer.
  - The key-cap style and the `.hints` footer markup/CSS are copied across components and have already drifted.
- **Expected outcome:**
  - Both the list and grid footers show the view keys (`L` `w` `m` → view). The grid footer also shows `t` today.
  - The footer hints render through one shared piece, for example a `Hints.svelte` that takes `{keys, label}` items, and one shared `kbd` style (a shared component or a global rule in the styles). TaskList, CalendarGrid and CommandBar use it. LinkPopover moves to it if that is trivial.
  - No visible change other than the added hints.
  - Re-check that the AC-28 month fit still holds: MONTH_CHROME includes the footer, so the hints must not wrap onto a second line at the fitted widths. If they do, adjust.

### FX-3 (from TEST-1, CONS-3, TEST-2) AC-28 traceability and stale e2e scaffolding
- **Where:**
  - `test/acceptance/calendar-views/README.md` (the table stops at AC-27)
  - `ui/src/lib/windowfit.test.ts`
  - `test/e2e/calendar-views.spec.ts:20-21`
  - `test/e2e/calendar.ts:17-30, 153-156` (`slice()` and its ~39 call sites)
- **Problem:**
  - AC-28 has no README row.
  - The windowfit tests have no `// AC-28:` comment. Conventions require a one-line `// AC-n:` comment per test.
  - The e2e headers still say tests are `test.fixme` until a slice builds them, but none remain. `slice(n)` annotations are leftover build scaffolding.
- **Expected outcome:**
  - The README has an AC-28 row. It points at `windowfit.test.ts` (sizing, placement, no refit of the same view, no-runtime no-op) and at the scroll-reset e2e, and it states that App's wiring (fit on launch before `Window.Show`, on a mode change and on a change in the month's week count) is verified by hand in the real app. A component-level test with a stubbed `Window` is welcome but not required.
  - The windowfit tests carry `// AC-28:` comments.
  - The stale fixme and slice comments are reworded to describe the final contract, and `slice()` and its annotations are removed.

### FX-4 (from PRAC-1) The grid's "N matching" filter count
- **Where:** `ui/src/lib/components/CalendarGrid.svelte`, the `<CommandBar … matches={shownRows.length}>` line, which feeds `CommandBar.svelte:121-123`.
- **Problem:** In week and month the preview counts only the focused day's rows, after the month cap. Two cases are wrong:
  - With 7 matches on the focused month day, it reads "4 matching" next to "+3 more".
  - When the focused day has no matches, it reads "0 matching" while other cells visibly show matches.
- **Expected outcome:**
  - The preview number counts the matching tasks shown across the whole period's cells. Count each task once: echoes are excluded, and capped rows are included.
  - Enter and ↓ keep acting on the focused day's on-screen rows, as now. This needs separate values for the label count and the navigation count, so CommandBar takes a separate prop for one of them.
  - The list view is unchanged.
  - An e2e or unit check covers the month case (more matches than the cap) and the case where the focused day has no matches but other days do.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| CONS-1 | major | CalendarGrid duplicates TaskList's key table, Alt-move run, FLIP scaffolding and dropTask tail | Verified, and the code really is duplicated. But design.md's reuse table chose this on purpose: "Keyboard selection model: New (grid only)… Only the actions are shared, through rowActions". The two selection models differ (a flat index versus 2-D with a "+N more" stop and an expanded week). Extracting it means a broad refactor of two ~120-line handlers that the e2e tests cover well. It is worth a follow-up issue (a shared `rowKeys` helper, an owner for the reorder slide, `dropFromEdge`), not a churn in this round. Drift has already shown up (`l` and `s` missing from the grid footer, and `l` missing from the grid's key table; see the approver note below). |
| UI-2 | minor | Raw px values instead of space tokens in DayCell/CalendarGrid | Mostly deliberate density values for the month fit (settled #22). Polish. |
| ARCH-2 | minor | dragfix import-first requirement not recorded in an ADR | Real. But the regression e2e ("a drag after a cancelled one still lands", in two specs) catches a reorder. Add a bullet to ADR 0020 when it is next touched. |
| ARCH-3 | minor | `savePrefChoice` repeats `savePref` | Polish, 6 lines. |
| API-1 | minor | MoveTask doc doesn't name WatchChanges as the delivery path for moved subtasks | The service-level comment (planner.proto:35-37) already covers it. Nice to have, and needs a regen. |
| PRAC-2 | minor | WindowFit sets `#last` before the fit succeeds; overlapping fits | Speculative. It needs a runtime failure at launch, and the next view change self-heals it. Worth a one-line `catch` reset later. |
| PRAC-3 | minor | A drop on the task's own echo in another cell is ignored | A safe no-op on a narrow edge case. A drop one row away works. |
| CONS-4 | minor | `inflight` e2e helper next to `answers`/`requests` | The reviewer agrees they are semantically distinct. Revisit when a third consumer appears. |
| CONS-5 | minor | `#carry` and `carriedBy` repeat the same filter | One line, polish. |
| TEST-3 | minor | Real `setTimeout(r, 10)` in the new coverRange test (tasks.test.ts) | It backs a negative assertion ("no extra request"). It can only pass wrongly, never fail spuriously, so it is not a flake. Swap it for a deterministic flush later. |
| UX-2 | minor | Week/month period label is a span, not an h1 | A small a11y improvement that is easy to fold in later. |
| UX-4 | minor | The empty area that adds a task has no hover affordance | Unconfirmed visually. The `n new` hint covers it from the keyboard. |
| SPEC-1 | minor | The list focuses the bar on an empty day only on the first mount | It was a deliberate fix for the ←/→ focus theft, and launch behaviour is unchanged. The conductor should record it in settled.md or mention it in the final report. |
| SPEC-2 | minor | "Show less" label on an expanded week | Consistent with the spec. Mention it in the final report. |
| (approver) | minor | `l` (link popover) doesn't work on a grid row | spec.md:85-88 says every row key works in a cell, "plus any row keys other features add". The design's grid key list and the user's plan sync ("Popover is available but the grid needs none", settled #15) left it out, and implementation-notes slice 6 records the choice. This is not treated as a defect, but the final report should name it explicitly so the user can confirm or open a follow-up. |

## Rejected
| ID | Reason |
|---|---|
| UX-3 | Contradicts settled #14: the user chose a `role=tablist` "View" with glyph toggles. No new failure mode is shown, and arrow keys are deliberately the app's period step. |

## Re-review scope for next round
consistency (FX-1, FX-2), practices (FX-4, always), architecture (FX-1), test (FX-3, FX-4), ux (FX-2), ui (FX-2).

## Learnings candidates
- **Brain staleness after this feature:**
  - conventions.md "Prediction mirrors" still lists `inDay` ↔ `Task.InRange`. It should now name `TaskStore.dayOrder`/`indexDays`, and add `descendants`/`#carry`/`carriedBy` (tasks.svelte.ts) as the twin of core `Service.descendants`, plus the union merge in `history.push`/`overlay` ↔ `UndoMirror`.
  - The brain's architecture.md "Moves (ADR 0017)" still says the core "rewrites only the moved task". A move to another day now rewrites the descendants too.
  - abstractions.md needs the new pieces:
    - view.svelte.ts: `ViewState`/`MODES`/`periodLabel`/`dayName`/`echoes`/`capRows`/`rowStep`/`dayStep`
    - `Grace`, `Filter`, `rowActions`, `Reveal`, `WindowFit`/`FitWindow`, `guardStaleDragLeave`
    - components: `CommandBar`, `NewTaskLine`, `CalendarGrid`, `DayCell`, `ViewTabs` and the new shared hints/kbd piece from FX-2
    - drag and drop: `dayDropTarget`/`canDrop`/`resolve`, `planCellDrop`/`planAppend`, `relocated`
    - prefs and dates: `loadPrefChoice`/`savePrefChoice`, the day.ts week and month helpers
    - store: `coverRange`
    - The `TaskList` entry should stop describing it as the owner of the grace set and the single day listbox.
- **Recurring (third feature):** generic acceptance helpers keep getting copied into feature folders, even though the convention is confirmed. Make the design's reuse analysis and the build checklist explicitly list harness helpers to reuse or promote. A grep of feature `_test.go` helpers against other feature folders would catch it mechanically.
- **Spec rollout lines are untested,** so they get missed (footer hints). Add a check that every new global key appears in every footer hint set, and have spec reviewers trace Rollout bullets, not only ACs.
- **An AC added mid-build** needs its acceptance README row and `// AC-n:` test comments in the same slice.
- **A global DOM workaround** that has to run before a library's import-time listeners is imported first in main.ts and recorded in that library's ADR (from ARCH-2).
- **Two views that share row behaviour:** when the design shares only the actions, the key tables and footer hints drift (here `l` and `s`). The next feature that touches row keys should extract a shared row-key table (CONS-1 follow-up).

Files: round reports and checks are in /Users/nacx/src/dayplan/.factory/features/calendar-views/review/round-1/. The worktree is /Users/nacx/src/git-worktrees/dayplan-calendar-views.
