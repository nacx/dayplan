# Review summary: theme-switch
Mode: lean (max 3 rounds) · Rounds: 1 · Final verdict: DONE

## Round 1 (range 726162b..c5f7aee)
| Reviewer | Blocking | Major | Minor | Fixed | Deferred | Rejected |
|----------|---------:|------:|------:|------:|---------:|---------:|
| combined | 0 | 0 | 2 (TEST-1, CONS-1) | 1 (TEST-1, after DONE: 08d694c) | 1 | 0 |
| security | 0 | 0 | 0 | – | – | – |
| ux | 0 | 0 | 1 (UX-1) | 0 | 1 | 0 |
| ui | 0 | 0 | 1 (UI-1) | 0 | 1 | 0 |

## Deferred
- UX-1 (minor): Tab inside the open Appearance menu moves focus out without closing it (the ? panel behaves the same). Follow-up: close on Tab.
- UI-1 (minor): the corner button copies ShortcutHelp's `.help` CSS and hard-codes 24px. Follow-up: `--corner-button` token / shared corner button with a third corner button.
- CONS-1 (minor): ThemeMenu copies StatusMenu's roving-focus menu logic (a deliberate design choice). Extract with a third radio menu.

## Final checks (HEAD c5f7aee, + README-only 08d694c)
- `make check`, `make lint`, `make test`: green. Linux purego vet: green.
- `make test-e2e`: 383 passed; 2 @perf failures (calendar-perf, reorder-perf) that fail the same way on main 726162b (machine load).
- Installed app: launches clean on an isolated bundle copy; the live native-window checks (AC-11, native AC-4/5/6/9/12) are with the user.
