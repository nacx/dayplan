# Round 1 verdict: FIX
All nine acceptance criteria pass, and every check is green apart from the `@perf` specs. Those also fail on main under the same load, which the learnings already record as noise, so they don't gate this round. The specialists found nothing blocking or major. Two of my major findings held up when I checked the code again, and both break confirmed conventions. Each is a small fix inside a single file.

## Fix brief
### FX-1 (from CONS-1) Use the shared e2e locators instead of local copies
- **Where:** `test/e2e/shortcut-help.spec.ts:43-50`; `test/e2e/calendar.ts:166` and `:175`.
- **Problem:** `shortcut-help.spec.ts` defines its own private `helpButton`. It is identical to the `helpButton` this feature exports from `calendar.ts`. The dialog locator `getByRole("dialog", { name: "Keyboard shortcuts", exact: true })` is written twice: as `panel()` in the spec and inline in `calendar.ts`'s `shortcuts()`. This breaks `conventions.md:113` and `:121`.
- **Expected outcome:**
  - `calendar.ts` exports one panel locator, for example `shortcutsPanel(page)`, and `shortcuts()` uses it.
  - `shortcut-help.spec.ts` imports `helpButton` and the panel locator from `./calendar` and keeps no local copies.
  - Behaviour and assertions stay the same, and `make lint` still passes, including the e2e typecheck.

### FX-2 (from CONS-2) Tokenise ShortcutHelp's new type sizes and spacing
- **Where:** `ui/src/lib/components/ShortcutHelp.svelte`:
  - `:110` font `13px`
  - `:127` padding `14px … 12px`
  - `:135` `12px`
  - `:150` gap `14px`
  - `:160` `padding-left: 12px`
  - `:165` `10.5px`
  - `:185` `12.5px`

  Also the comment at `ui/src/styles/tokens.css:21`.
- **Problem:** The user confirmed `conventions.md:51` on 2026-12-12. It says new declarations use tokens for type size and spacing, and anything smaller than `--text-2xs` gets a token first. This is a new file, so the exemption for existing literals doesn't apply. `13px` is exactly `--text-sm`, but the rest have no token. The tokens.css comment edited in this diff says the panel uses `--text-2xs`, but only the view-name span does. The UI reviewer saw these values and didn't raise them because the look was approved from a prototype. That approval doesn't override the convention: the approved look can be kept by naming the values.
- **Expected outcome:**
  - Every type size and spacing value in ShortcutHelp's styles is a token. Use existing tokens where the value matches (`--text-sm`, `--text-2xs`, `--text-xs`, `--space-*`).
  - Where the approved look needs an off-scale value (10.5px headings, 12.5px labels, 12px title, 14px padding), add a named token with a comment to `tokens.css` first, so the panel looks the same.
  - The 24px button geometry and the 1px focus ring may stay raw.
  - The `--text-2xs` comment in tokens.css matches what actually uses it.
  - `make lint` and `make test` still pass, and so do the e2e AC-2 alignment and in-window checks.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1 | minor | After a click inside the panel and Esc, focus goes back to the `?` button, and the next ␣/↵ might act twice | Speculative: I haven't reproduced it in WebKit. To confirm, add an e2e that clicks inside, presses Esc, then Space, and asserts the panel stays closed. Not on a primary flow. |
| UX-2 | minor | No announcement when the panel opens without focus | The dialog and its dt/dd content are in the accessibility tree, which meets AC-9. A VoiceOver check is a follow-up for the human. |

## Rejected
| ID | Reason |
|---|---|
| UX-1 | The "next status" / "pick status" labels are a settled design decision (settled.md, [design] Panel labels). The key set matches the old footer exactly. |
| UX-3 | Leaving Esc to a focused text field is intended and recorded under design.md Risks ("Esc with focus in a text field belongs to the field … noted here so review doesn't re-raise it"). Spec AC-6 is about Esc on the view. |

## Learnings candidates
- **Stale brain entries.** The learn phase must update the entries that still name the removed footer:
  - `conventions.md:51`, `:56`, `:117` (`Hints`/`HINTS`, the `--text-2xs` "key hints")
  - `abstractions.md:112` (the `hints` locator) and `:138` (the `Hints` row, which becomes `ShortcutHelp` plus `shortcuts.ts`)
  - `architecture.md:76` step (e)
  - `conventions.md:52` and `:68` should gain App's Esc as the first owner, and the exception for the informational popover that takes no focus.
- **Shared e2e helpers.** A feature that adds a shared e2e helper to `calendar.ts`/`fixtures.ts` imports it in its own new spec too, rather than keeping a private copy (CONS-1; same pattern as reminders r1 CONS-1).
- **Token convention vs prototypes.** A layout approved from a prototype still follows the token convention: off-scale sizes get named tokens rather than staying as raw literals. The UI reviewer read prototype approval as an exemption (CONS-2), so the convention could say this explicitly.
- **Risk trigger too broad.** The security trigger flags `ui/src/styles/tokens.css` as security-sensitive, probably because the filename contains "tokens". Narrow the pattern so CSS design-token files don't pull in a security review.
