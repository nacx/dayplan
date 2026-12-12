# Handoff: dock-badge

## Source: GitHub issue #13 (https://github.com/nacx/dayplan/issues/13), verbatim

### Dock badge with pending tasks; close keeps the app running, Cmd+Q quits

Roadmap item 8.

## Scope
- **Dock badge:** show the number of pending tasks on the app icon. The count is the unfinished tasks carried over from previous days plus today's unfinished tasks: the same top-level tasks the Today list shows, excluding completed tasks. The meaning of the number is fixed; making it configurable is out of scope.
- The badge updates immediately on every change, and when the day rolls over at midnight. No badge is shown when the count is zero.
- **Close keeps the app running:** the window's close button (and Cmd+W) hides the window instead of quitting, so the badge stays up to date. Clicking the Dock icon brings the window back.
- **Only Cmd+Q quits** (and the app menu's Quit item).

## Notes
- The count belongs in the headless core, so other consumers can use it. Expose it through the API (for example in `WatchChanges` or a dedicated RPC) rather than computing it in the UI only.
- Setting the badge and handling the window close are shell concerns in `main.go` (Wails), per ADR 0001 and ADR 0003.

## Rules
Tenets 9, 12 and 13.


## What the user asked for, in their words (2026-12-02)
"a feature to add the badge (without the optional part of configuring the meaning of the number), it should show the pending tasks carried over from previous days plus the non completed ones from today. It also should change the app close button to keep the app in the background so the badge stays, and let only Cmd+Q quit the app completely."

## Issue metadata
- Type Feature, Priority Medium, Effort Medium, label `area: app-shell`.
- Blocked by #6 (today list), which is merged (PR #1), so the base includes it.

## Parallel work
- `drag-reorder` (#7) is being built at the same time in its own worktree. It touches the UI list, the core move command and probably the proto. Keep this feature's changes to the proto, core and `main.go` small and additive to limit merge conflicts. If both add an ADR, re-check the highest number in docs/adr right before writing one.

## User constraints (from earlier sessions)
- Tenets in docs/tenets.md are non-negotiable. In particular, the headless core owns behaviour (the count lives in core and is exposed through the API), and Wails is imported only by `main.go`.
- ADR 0011: intent RPCs; optimistic UI is canonical.
- macOS only. Verify by launching the real installed app (`make install`), not only tests: the badge and the close/Cmd+Q behaviour are shell features that tests can't fully cover.
- Repo conventions: ADRs committed in docs/adr; acceptance tests in test/acceptance/dock-badge/ with a README listing ACs and `// AC-n:` comments; e2e tests in test/e2e for key flows; `make check` must pass before finishing any change.
- The PR description should say `Closes #13`.

## Next step
Feature done (HEAD c5243db). Remaining: human manual checks AC-6..AC-9 (README checklist) and opening the PR (Closes #13). Manual installed-app checks for AC-6..AC-9 still need the human (README checklist).
