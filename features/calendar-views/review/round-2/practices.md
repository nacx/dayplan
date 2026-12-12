## Reviewer: correctness & best-practices
## Scope checked
I reviewed the diff 38ea198..HEAD (b7ca2f4) in /Users/nacx/src/git-worktrees/dayplan-calendar-views and read enough of each changed file to judge it. The changes:
- the new `Hints.svelte` component;
- the `kbd` style moved into `ui/src/styles/tokens.css` as a global rule;
- the `matches`/`reachable` split between `CommandBar.svelte` and `CalendarGrid.svelte`, and the new `periodTasks` count;
- the `harness.SameDay`/`harness.Move` helpers and the acceptance tests that now use them;
- the `slice()` annotations removed from the e2e tests;
- the new e2e test for the whole-period filter count;
- the AC-28 comments added in `windowfit.test.ts`.

I ran `make lint` in the worktree and it passed (Go, buf, svelte-check, prettier, e2e tsc/prettier). Round-2 `checks.md` reports `make test`, `make build` and `make test-e2e` all exit 0 (117 e2e tests passed).

## Findings
None.

Things I checked that turned out not to be problems:
- **`reachable = matches` default** (`ui/src/lib/components/CommandBar.svelte:29`). If the default were computed once, it would freeze in `TaskList`, which passes only `matches`. In the installed Svelte 5.59.2 it doesn't: in runes mode a lazy prop default is a `derived` (`node_modules/svelte/src/internal/client/reactivity/props.js:285-287`), so it follows `matches`. The list's Enter/↓ guard still sees the live count.
- **`periodTasks`** (`ui/src/lib/components/CalendarGrid.svelte:122`). It counts unique ids across `cells[].rows`, which are filtered but not capped. So an echoed carried-over task counts once and rows beyond the month cap still count. Neighbouring-month days are included, and they are shown on the grid, so that is consistent. The guard on Enter/↓ uses `reachable` (the focused day's rows on screen), so an empty focused day with matches elsewhere stays in the bar. The new e2e test covers exactly that.
- **Global `kbd` rule.** The only `<kbd>` users are `Hints`, `CommandBar` and `LinkPopover`. LinkPopover's scoped override (`kbd.svelte-*`) wins over the global rule as intended.
- **`harness.Move` / `harness.SameDay`** match the removed local helpers. The client is now a parameter and the doc comment is accurate. The `date` import in `test/acceptance/drag-reorder/helpers_test.go` is still used, and the build and lint pass.
- **`Hints.svelte`** keys its loops by index, which is fine for a static decorative list.

## Learnings candidates
- In Svelte 5 runes mode, a prop default that refers to another prop (`let { a, b = a } = $props()`) is reactive: it is compiled to a `derived`. Reviewers should not flag it as a frozen initial value. That was a Svelte 4/legacy-mode behaviour. This is worth a line in the typescript/svelte stack checklist.
