# Round 2 verdict: DONE
I checked both fixes from round 1 against the code, and both are done.
- **FX-1 (shared e2e locators):** `shortcutsPanel` and `helpButton` now exist only in `test/e2e/calendar.ts`, and the spec imports them.
- **FX-2 (style tokens):** every type size and spacing value in `ShortcutHelp.svelte` is now a token. Each new token has a comment in `tokens.css`, and the `--text-2xs` comment now matches what uses it.

All nine acceptance criteria still pass across the whole feature. These checks exit 0: `make lint`, `make test`, `make check`, and the end-to-end suite without the `@perf` specs (shortcut-help 9/9). The `@perf` specs weren't run this round. In round 1 they failed under machine load, as they do on main, so they don't gate the verdict. The security, UX and UI reviewers found nothing. Nothing blocking or major is open, so the feature can ship. One check is still for a person: open the panel in the installed app and look at it, because agents can't drive the real Wails app.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| CONS-1 | minor | 12px spacing written as `calc(2 * var(--space-2))` instead of a named token | It is built from tokens, so the convention holds. It's only a style mismatch with how `--space-panel` was named, and not worth another round. A later change to these lines can name it. |
| PRAC-1 (r1) | minor | After a click inside the panel and Esc, ␣/↵ may act twice | Carried over from round 1 and still not reproduced. A future e2e test can check it. |
| UX-2 (r1) | minor | No announcement when the panel opens without focus | Carried over from round 1. A person should check it with VoiceOver. |

## Rejected
None this round.

## Learnings candidates
- **Narrow the security trigger:** it flagged `ui/src/styles/tokens.css` again, this time with only design-token changes in the diff. Both rounds and the security reviewer agree it should skip `*.css` design-token files and match only auth or credential token paths.
- **Update stale brain entries:** these still name the removed footer (from round 1):
  - `conventions.md:51`, `:56`, `:117` (`Hints`/`HINTS` and the `--text-2xs` "key hints")
  - `abstractions.md:112` and `:138`
  - `architecture.md:76` step (e)
  - `conventions.md:52` and `:68`: add App's Esc as an owner and the exception for a popover that takes no focus.
  - `conventions.md:51` "Small text has two tokens": add `--text-3xs` (10.5px) and the popover type tokens.
- **Import shared e2e helpers in the feature's own spec:** a feature that adds a helper to `calendar.ts` or `fixtures.ts` uses it in its own new spec too (round-1 CONS-1).
- **Prototype approval doesn't exempt from tokens:** off-scale sizes from an approved prototype still get named tokens. An off-scale value used more than once gets a named token rather than a `calc()` of scale steps.
