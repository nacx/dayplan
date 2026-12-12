# Round 2 verdict: DONE
FX-1 is resolved. Commit cb1e46b adds two e2e tests, and only e2e specs changed in this round. The first test is in the day list and clicks the link glyph after blanking the row's title. The second is in the week view and clicks the notes glyph the same way. I read the diff myself. Both tests check that the task was deleted, that the selection moved to the next row, and that nothing opened. The `noErrors` fixture fails them on any page error. If a view's `known()` guard were removed, `linkFromRow`/`expand` would select the deleted ID, so the `selectedRow` check would fail. The tests therefore pin the guards. Implementation-notes (slice E1 correction) and design.md:383 now point at the new tests. No reviewer raised a blocking or major finding, and the spec reviewer marks AC-1 to AC-17 as met across the full feature range.

On checks: `make lint`, `make test` and `make check` all exited 0. The e2e run had one failure, in `links.spec.ts:236` "Cmd+Z undoes a link…". That test predates this feature and this diff doesn't touch it. The failure didn't come back on re-run: 8/8 alone and 120/120 across the link specs. I'm treating it as a flake and deferring it rather than counting it against the checks gate. `make build` didn't run in this round's chain, but it was green at 98ca091, and cb1e46b changes only e2e spec files, which aren't part of the build.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| TEST-1 (r2) | minor | Flake in `test/e2e/links.spec.ts:236` (`b.blocked` not visible at :250 after typing "order" + Enter) | Pre-existing test, not in this diff, didn't reproduce on re-run. Follow-up: before pressing Enter, wait for the filtered candidate or active option to appear. Don't add a sleep. |
| CONS-1, ARCH-2, PRAC-1 (r1) | minor | The unknown-ID guard is spelled several ways: per-view `known()`, inline `store.tasks.has`, and the reminders branch's inline checks | Carried from round 1. Pick one form when the second of the two branches merges, then drop the conventions.md "Do NOT imitate" row. |
| ARCH-1 (r1) | minor | Two ways of making a second trigger click close the popover: `Popover inside?` + `Linking` here, `pressedOn` on task-statuses | Carried from round 1. Reconcile at merge and record the choice in abstractions.md. |
| CONS-2 (r1) | minor | Similar link-popover wiring in TaskList and CalendarGrid | Extract it only if a third view needs it. |
| CONS-3 (r1) | minor | Duplicated e2e seed/row helpers | Move them into `fixtures.ts` when convenient. |
| PRAC-2 (r1) | minor | Two header-comment lines run past 100 columns (TaskList.svelte:27, TaskRow.svelte:22) | Cosmetic. |
| TEST-2 (r1) | minor | AC-3/AC-4 names are checked only in the day list | It's the same component, and it's unit-tested. |

## Rejected
None this round.

## Re-review scope for next round
None (DONE).

## Learnings candidates
These carry over from round 1. Round 2 added nothing new except the flake note.
- **Verify named guard tests.** If a design or implementation note says an existing test guards behaviour that is being moved or removed, grep for that test before relying on it. Round 1 found that the claimed `notes-glyph.spec` blank-title case didn't exist.
- **Reconcile with in-flight branches.** When a feature takes on a "Do NOT imitate" duty or adds a cross-view recipe, design should check the in-flight branches the brain names. Here, link-ui and task-statuses/reminders handled the same duties in different ways.
- **Brain update for abstractions.md.**
  - Add `Popover` `inside?` ("a press the predicate claims is not outside; used for the anchor's own toggle").
  - Add `Linking` / `LINK_TOGGLE` / `isLinkToggle` (`ui/src/lib/linking.svelte.ts`) as the per-view link-popover holder, noting that it competes with the `pressedOn` recipe.
- **Shared seed helpers.** The e2e conventions should say that `seedLink`, `seedComplete` and `seedPriority` live in `test/e2e/fixtures.ts`.
- **Type-ahead then Enter in e2e (new, minor).** Tests that type into a filter and then press Enter should first wait for the filtered option to be visible or active. `links.spec.ts:236` looks like a race of this kind. The cause is unconfirmed.

Files:
- /Users/nacx/src/git-worktrees/dayplan-link-ui/test/e2e/link-click.spec.ts
- /Users/nacx/src/git-worktrees/dayplan-link-ui/test/e2e/notes-glyph.spec.ts
- /Users/nacx/src/dayplan/.factory/features/link-ui/review/round-2/
