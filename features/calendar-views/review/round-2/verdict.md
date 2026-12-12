# Round 2 verdict: DONE
All checks pass at b7ca2f4: lint, test, build and e2e (117/117). I checked all four round-1 fixes (FX-1 to FX-4) in the code. Architecture, practices, test and UI each report no findings. The three findings left are all minor: one is optional by the round-1 brief's own terms, and two repeat items deferred in round 1. Nothing is blocking or major, nothing needs a fix, and there are no questions for the human. No issue oscillated: no round-1 fix came back or was undone.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| UX-1 | minor | The grid's key hints leave out `s` start, `⇧↵` notes and `l` link | Confirmed: `CalendarGrid.svelte:123-137` against the `HINTS` list at `TaskList.svelte:41-54`. But `l` deliberately doesn't work in the grid (round-1 approver note, settled #15), so adding it would be wrong. The footer was measured at one line for week (1520) and month (1600), per implementation-notes FX-2. Adding hints risks wrapping it, which would break the AC-28 month fit (MONTH_CHROME includes the footer). This belongs with the round-1 CONS-1 follow-up (a shared row-key table that drives both the key handling and the hints). |
| SPEC-1 | minor | The list focuses the bar on an empty day only on its first mount | Same as round-1 SPEC-1, already deferred: a deliberate fix for the ←/→ focus theft. The conductor should add a one-line entry to settled.md or name it in the final report. |

## Rejected
| ID | Reason |
|---|---|
| CONS-1 | The round-1 FX-1 brief explicitly let drag-reorder keep `moveReq`/`move`, since it also carries the session and the raw-error path. Implementation-notes FX-1 and the architecture reviewer confirm it. The reviewer calls the fix optional. |

## Re-review scope for next round
None. The feature is done.

## Notes for the final report (carried from round 1)
- `l` (link popover) doesn't work on a grid row. This is by design (settled #15); the user should confirm it or open a follow-up.
- The expanded week's button reads "Show less" (round-1 SPEC-2).
- The list no longer focuses the bar on an empty day after its first mount (SPEC-1).
- These round-1 deferrals stand: CONS-1, UI-2, ARCH-2, ARCH-3, API-1, PRAC-2, PRAC-3, CONS-4, CONS-5, TEST-3, UX-2 and UX-4. CONS-1, a shared row-key table and hints, is the main follow-up, and it now also covers round-2 UX-1.
- The grid's window-fit wiring (fit on launch before `Window.Show`, on a mode change and on a change in the month's week count) is checked by hand, not in e2e. Per the brain's convention, launch the installed app before calling it done.

## Learnings candidates
- **Brain staleness, merged with round 1:**
  - abstractions.md needs:
    - `ui/src/lib/components/Hints.svelte`, the shared key-hint footer (`items: Hint[]`, with `Hint = {keys, label}` exported from `<script module>`)
    - the global `kbd` key-cap style in `ui/src/styles/tokens.css`
    - the harness helpers `SameDay(a, b)` and `Move(t, c, client, id, day, after, before)`
    - every round-1 item (view.svelte.ts helpers, `Grace`, `Filter`, `rowActions`, `Reveal`, `WindowFit`, `CommandBar`/`NewTaskLine`/`CalendarGrid`/`DayCell`/`ViewTabs`, the dnd and order helpers, `coverRange`, the prefs and day.ts helpers, and a corrected `TaskList` entry)
    - CommandBar's `matches` (the preview count) vs `reachable` (whether Enter/↓ has a row to go to) split
  - conventions.md:83 should list `SameDay` and `Move` among the shared acceptance helpers.
  - Carried from round 1: conventions.md "Prediction mirrors" (`dayOrder`/`indexDays`, `descendants`/`#carry`/`carriedBy`, the undo union merge), and architecture.md "Moves" (a move to another day now rewrites the descendants too).
- **Shared base element styles:** conventions.md:48 says "component-scoped `<style>`". Record the exception: base element styles shared across components (`html`/`body`, `kbd`) go in `ui/src/styles/tokens.css`, using tokens only, and components keep only scoped overrides. Footer key hints always render through `Hints`, never per-component markup or `kbd` CSS.
- **Svelte 5 stack checklist:** in runes mode, a prop default that refers to another prop (`let { a, b = a } = $props()`) is compiled to a lazy derived, so it stays reactive. Reviewers shouldn't flag it as frozen; that was Svelte 4/legacy behaviour.
- **Hints drift from the keys that work (recurring from round 1):** the grid's hints still differ from its keys. The CONS-1 follow-up should drive both the key handling and the footer hints from one row-key table. Any check for "every global key appears in every footer" should allow for footers that have to fit on one line (the month fit).
- **Round-1 learnings that still stand:**
  - Harness helpers keep getting copied into feature folders (third feature).
  - Spec rollout lines are untested, so they get missed.
  - An AC added mid-build needs its README row and `// AC-n:` test comments in the same slice.
  - A DOM workaround that has to run before a library's import-time listeners belongs in that library's ADR.

Files:
- Round reports and checks: /Users/nacx/src/dayplan/.factory/features/calendar-views/review/round-2/
- Worktree: /Users/nacx/src/git-worktrees/dayplan-calendar-views
- The grid hints UX-1 refers to: /Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/components/CalendarGrid.svelte (lines 123-137)
