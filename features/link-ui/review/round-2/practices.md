## Reviewer: correctness & best-practices (PRAC)
## Scope checked
Diff 98ca091..HEAD (cb1e46b). It touches only two e2e specs: /Users/nacx/src/git-worktrees/dayplan-link-ui/test/e2e/link-click.spec.ts (+42, a new AC-6 edge-case test) and /Users/nacx/src/git-worktrees/dayplan-link-ui/test/e2e/notes-glyph.spec.ts (+33, a new week-view edge-case test). I checked the tests against the code paths they exercise:
- TaskList.svelte `linkFromRow`, its `known()` guard, `commit`, `leave` and the `$effect.pre` that closes the popover.
- `actions.commit`, which removes the task when the title is blank.
- CalendarGrid's `expand` and `expandedId`.
- The `listRows`, `cellRows` and `selectedRow` helpers in test/e2e/calendar.ts.

I also went through the typescript stack review checklist. I did not re-run `make lint`, `make test` or the e2e suite. The round-2 checks file records `make lint`, `make test` and `make check` at exit 0. In the e2e run, the one failure (links.spec.ts:236) was in a test this diff doesn't touch, and it did not reproduce on re-run.

## Findings
No findings.

Notes, which are not findings:
- What the tests claim matches the code. The blank-title commit calls `leave()` first, so the selection moves to the next row, and then the task is removed from the store in the same synchronous blur handler. The glyph click that follows then fails `known(id)` and returns early.
- The `selectedRow` assertions ("Unpack" / "Water the plants") back up that claim. If the guard were missing, `linkFromRow` would set `view.selectedId` to the deleted ID, and the selection assertion would fail.
- The final `toHaveCount(0)` assertions on the popover and the notes are retrying assertions. On their own they could not tell "never opened" from "opened, then closed by the effect". The selection assertion covers that gap, so the tests are adequate as written.
- Locating the edited row by position (`rows.nth(1)`) is justified in a comment and is stable here.
- The imports `listRows` and `cellRows` both exist in calendar.ts and are used. There are no `any`, `!` or `as` casts, and the locators use role and label queries.

## Learnings candidates
- none
