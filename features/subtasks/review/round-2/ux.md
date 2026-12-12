## Reviewer: UX
## Scope checked
I read the round-2 diff (50315dc..HEAD) for `TaskList.svelte`, `dnd.ts`, `filter.svelte.ts`, `tree.ts`, `planner.go` and the e2e spec. I checked it against the spec's UX behavior and `settled.md`. I did not launch the app or run any commands. I relied on `checks.md`, which reports a clean `make check` and 223 e2e tests passing.

## Findings
### UX-1 [minor] Key hint labels `⇧⇥` as "nest", but it un-nests
- Where: /Users/nacx/src/git-worktrees/dayplan-subtasks/ui/src/lib/components/TaskList.svelte:63
- Rule: Spec "Nest / un-nest (keyboard)": Shift+Tab makes a subtask top-level. Round 1 accepted the `⇥ nest` hint (`settled.md`, SPEC-2).
- Evidence: The hint is now `{ keys: ["⇥", "⇧⇥"], label: "nest" }`, so the bar reads "⇥ ⇧⇥ nest". `⇧⇥` does the opposite of nesting. The wording is slightly misleading, but the hint does make the shortcut discoverable.
- Fix: Use the label "nest / un-nest" or "indent". Alternatively add a separate `{ keys: ["⇧⇥"], label: "un-nest" }` entry if the hint bar has room.

Nothing else needs fixing in the round-2 UX changes:
- **Drag reorder under a done parent:** `mayNest` now offers the gap, which matches settled #25. The make-child zone for a new nest under a done parent is still withheld, as the spec requires.
- **Filter:** The calendar and the list now share one `matches` rule, so they agree on what matches.
- **Retried add:** `AddTask` returns ALREADY_EXISTS before checking the parent, which is more predictable for clients.
- **Self-parent:** The self-parent add is rejected as INVALID_ARGUMENT, consistent with the nest command.

## Learnings candidates
- none
