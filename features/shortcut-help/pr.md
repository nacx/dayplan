## Summary

Every view ended in a footer of about 18 key hints. It was always on screen and wrapped into several lines, which is noise once the keys are learned. The hints are now hidden: a small round `?` in the window's bottom-right corner, or the `?` key, shows the current view's shortcuts on demand, grouped and aligned.

**How:**
- New `ShortcutHelp` (the corner button plus the shared `Popover`) and `shortcutsFor(mode)` in `ui/src/lib/shortcuts.ts`, which replace `Hints` and the two per-view hint lists. Groups are Move, Edit, Status and View; keys and labels line up through CSS subgrid. Space and ⇧S now read "next status" and "pick status".
- `App` owns the open state: `?` toggles it, Esc closes it and does nothing else, and a view switch closes it. The panel takes no focus, so every other key keeps acting on the view (ADR 0026, which amends tenet 2).
- The views' content now runs down to the window's bottom padding. WebKit sends no `dragover` in the last ~40 px above the window's bottom, so drag auto-scroll at the very bottom edge of a list or column starts a little higher. The drag and layout specs were adjusted for this.
- New type and spacing tokens for the panel (`--text-3xs`, `--text-popover-title`, `--text-popover`, `--space-panel`). Specs that asserted footer text now read the panel through shared helpers.

Closes #57

## Review

2 review rounds; 7 findings raised, 2 fixed, 3 deferred, 2 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (spec, architecture, consistency, practices, tests) | Opus 5.5 | 1, 2 | Every AC traced through the code and the e2e spec, plus Esc ordering, focus, shared e2e helpers and token use | 2 / 2 / 0 |
| UX | Sonnet 5.5 | 1, 2 | Panel labels against the old footer, assistive-tech exposure, Esc behaviour in text fields | 0 / 1 / 2 |
| UI | Sonnet 5.5 | 1, 2 | Popover and `kbd` reuse, design tokens, layout in the corner strip, focus styles | 0 / 0 / 0 |
| Security | Opus 5.5 | 1, 2 | Rendering of static strings (no raw HTML), key handling, no new dependencies | 0 / 0 / 0 |

### Verdict: **DONE** (round 2, Opus 5.5)

> Both round-1 fixes hold: the e2e locators are shared from `calendar.ts`, and every panel size is a token. All nine acceptance criteria pass across the feature. Lint, tests and the e2e suite (excluding @perf) are green, and the @perf specs fail on main under the same load.

<details><summary>Deferred items (3)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | After a click inside the panel and Esc, focus returns to the `?` button, so ␣/↵ might act twice | Not reproduced; a future e2e can check it |
| minor | Opening the panel without focus isn't announced | The dialog and its contents are in the accessibility tree; check by hand with VoiceOver |
| minor | 12 px insets written as `calc(2 * var(--space-2))` | Built from tokens; name it when those lines next change |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/a536ac6003beda45ba7946fc152c2a967672ef3f/test/e2e/shortcut-help.spec.ts#L177) | No key hints show at launch in the list, week or month; the `?` is visible |
| [AC-2](https://github.com/nacx/dayplan/blob/a536ac6003beda45ba7946fc152c2a967672ef3f/test/e2e/shortcut-help.spec.ts#L213) | A click shows the list's shortcuts in four groups, with keys and labels aligned |
| [AC-3](https://github.com/nacx/dayplan/blob/a536ac6003beda45ba7946fc152c2a967672ef3f/test/e2e/shortcut-help.spec.ts#L256) | The week and month panels list their own keys ("← → week", "⇧ ↑ ↓ week", "← → month") |
| [AC-4](https://github.com/nacx/dayplan/blob/a536ac6003beda45ba7946fc152c2a967672ef3f/test/e2e/shortcut-help.spec.ts#L279) | `?` opens and closes the panel; `/` still starts a filter |
| [AC-5](https://github.com/nacx/dayplan/blob/a536ac6003beda45ba7946fc152c2a967672ef3f/test/e2e/shortcut-help.spec.ts#L299) | `?` in the bar, a title, the notes or a new-task line types a `?` |
| [AC-6](https://github.com/nacx/dayplan/blob/a536ac6003beda45ba7946fc152c2a967672ef3f/test/e2e/shortcut-help.spec.ts#L349) | Esc closes the panel and leaves filters, selection and focus alone; the icon and an outside click close it too |
| [AC-7](https://github.com/nacx/dayplan/blob/a536ac6003beda45ba7946fc152c2a967672ef3f/test/e2e/shortcut-help.spec.ts#L398) | While the panel is open, ↓ still moves the selection, even after a click inside the panel |
| [AC-8](https://github.com/nacx/dayplan/blob/a536ac6003beda45ba7946fc152c2a967672ef3f/test/e2e/shortcut-help.spec.ts#L424) | Switching view by key or tab closes the panel |
| [AC-9](https://github.com/nacx/dayplan/blob/a536ac6003beda45ba7946fc152c2a967672ef3f/test/e2e/shortcut-help.spec.ts#L444) | The icon is a "Keyboard shortcuts" button whose expanded state follows the panel |

---
🤖 Generated with [Claude Code](https://claude.com/claude-code)
