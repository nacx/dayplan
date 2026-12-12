## Reviewer: UX
## Scope checked
I read `spec.md` and the UI diff: `App.svelte`, `TaskList.svelte`, `TaskRow.svelte`, `Notice.svelte`, `keys.ts` and the `tokens.css` changes. I checked them against the spec's key table, failure behavior, and accessibility basics. No CLI or API surface is affected, and I did not run the app or the e2e suite.

## Findings
### UX-1 [minor] Repeated identical failure notice does not restart its dismiss timer
- Where: /Users/nacx/src/git-worktrees/dayplan-today-list/ui/src/lib/components/Notice.svelte:28-32
- Rule: spec "Failures" (quiet, self-dismissing notice near the header), AC-23.
- Evidence: the effect depends only on `message`. If two mutations fail within 4 s with the same text ("Couldn't save — change reverted"), `message` doesn't change. The effect does not re-run, so the second notice vanishes at the first one's deadline, possibly after well under 4 s. I have not confirmed whether `store.notice` is cleared and re-set in between. Confirming that means failing two mutations in quick succession.
- Fix: have the store bump a counter or token with each notice and key the effect on it, so each failure restarts the timer.

### UX-2 [minor] Low contrast on the only header control and on the notice
- Where: /Users/nacx/src/git-worktrees/dayplan-today-list/ui/src/App.svelte:112-119, /Users/nacx/src/git-worktrees/dayplan-today-list/ui/src/styles/tokens.css:46,49
- Rule: web UI accessibility checklist (contrast).
- Evidence: the "Show completed" control is `--text-faint` (#a1a1a6) on #fbfbfa, roughly 2.5:1. The off state is shown only by this faint colour. The notice is `--notice` (#86868b), roughly 3.5:1. Both are small text and below 4.5:1. The control is quiet by design (tenet 4), but in light mode it is hard to find and hard to read. Its on state is a colour change alone. `aria-pressed` covers screen readers.
- Fix: darken the faint and notice tokens in light mode to about 4.5:1. Optionally add a `title` or hint for the `h` shortcut on the toggle.

## Learnings candidates
- none
