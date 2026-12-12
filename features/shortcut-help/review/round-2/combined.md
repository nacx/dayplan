## Reviewer: combined
## Scope checked
- **Round 2 range** `b685d22..a536ac6` (diff.patch, 4 files), plus the AC table across the full feature range `fc71b51..a536ac6`. Read `context.md`, `spec.md`, round-1 `verdict.md` and `checks.md`.
- **Files inspected:** `/Users/nacx/src/git-worktrees/dayplan-shortcut-help/ui/src/lib/components/ShortcutHelp.svelte` (whole style block), `/Users/nacx/src/git-worktrees/dayplan-shortcut-help/ui/src/styles/tokens.css:18-40`, `/Users/nacx/src/git-worktrees/dayplan-shortcut-help/test/e2e/calendar.ts:160-185` and `/Users/nacx/src/git-worktrees/dayplan-shortcut-help/test/e2e/shortcut-help.spec.ts`.
- **Convention:** read `/Users/nacx/src/dayplan/.factory/conventions.md` §Styling (line 51).
- **Commands:**
  - grep for "Keyboard shortcuts" locators across `test/e2e` and `ui/src`, to look for leftover copies.
  - grep for raw 10.5px / 12.5px sizes in `ui/src`.
  - grep for uses of the new tokens.
  - list the `test(` blocks per AC.
- **Checks (`checks.md`):** `make lint`, `make test`, e2e without `@perf` (shortcut-help 9/9) and `make check` all exit 0.

## Earlier fix items
- **FX-1 (CONS-1) is resolved.**
  - `calendar.ts:171` exports `shortcutsPanel`, and `shortcuts()` uses it.
  - `shortcut-help.spec.ts` imports `helpButton` and `shortcutsPanel` from `./calendar` and has no local copies left.
  - The only other places the dialog/button locator appears are in the unit test `ShortcutHelp.test.ts:24-25`. That file uses Testing Library `screen` queries, not Playwright, so it can't share the e2e helper. That is fine.
- **FX-2 (CONS-2) is resolved.**
  - Every type size and spacing value in ShortcutHelp is now a token:
    - `--text-sm`, `--text-3xs` (10.5px), `--text-popover-title` (12px), `--text-popover` (12.5px)
    - `--space-panel` (14px) and `calc(2 * var(--space-2))` (12px)
  - Each new token has a comment in `tokens.css`.
  - The `--text-2xs` comment now says it is used by the panel's view name, which matches the code.
  - Only the 24px geometry and the 1px focus ring stay raw, as the brief allowed.
  - The values didn't change, and the e2e AC-2 alignment and in-window checks pass.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | pass | `shortcut-help.spec.ts:177`; e2e green |
| AC-2 | pass | `:213` groups, alignment, in-window |
| AC-3 | pass | `:256` week and month sets |
| AC-4 | pass | `:279` |
| AC-5 | pass | `:299` |
| AC-6 | pass | `:349` |
| AC-7 | pass | `:398` |
| AC-8 | pass | `:424` |
| AC-9 | pass | `:444` |

I found nothing new that is blocking or major in this round's range.

### CONS-1 [minor] 12px spacing written as `calc(2 * var(--space-2))` instead of a named token
- **Where:** `ShortcutHelp.svelte:127` and `:160`.
- **Rule:** `conventions.md:51`, spacing uses tokens.
- **Evidence:** `--space-panel` was added as a named token for 14px. The 12px bottom inset and column gap are built from twice `--space-2` instead. It is still token-derived, so the convention holds. It's a small inconsistency with how 14px was handled, and it ties the value to `--space-2`.
- **Fix:** optional. Leave it as it is, or name it next to `--space-panel`. This is not worth another round.

## Learnings candidates
- The token convention could state that an off-scale value used in more than one place gets a named token, not an arithmetic composite of a scale step (CONS-1). Low priority.
- Round 1's learnings candidates still apply: the stale brain entries naming `Hints`/`HINTS`, and the security risk trigger matching `tokens.css` by filename. This round's security trigger came from `tokens.css` again, which confirms the trigger is too broad.
