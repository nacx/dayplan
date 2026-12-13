## Summary

Dayplan always followed the macOS appearance, so there was no way to use it in light mode while macOS is dark, or the other way round. A new Appearance menu offers **System** (the default, so nothing changes for anyone who never touches it), **Light** and **Dark**. The choice applies at once to the content and to the native window (translucent backdrop, title bar, traffic lights), is remembered, and the window never flashes the wrong theme at launch.

**How:**
- `ThemeState` (`ui/src/lib/theme.svelte.ts`) keeps the choice as a local pref and writes the effective theme to `<html data-theme>` before mount. The dark palette in `tokens.css` now keys on `data-theme` instead of the media query (same colours, one block), and `color-scheme` follows, so native controls do too.
- The native window follows through a new shell event, `theme:set`: `appearance_darwin.go` sets `NSWindow.appearance` through Wails' `NativeWindow()` on the main thread, because Wails has no public setter. It's the repo's first cgo, macOS-only behind `darwin && cgo`, with a stub that keeps the Linux purego CI jobs cgo-free.
- A forced window makes WebKit's `prefers-color-scheme` report the forced value, so Go pushes the real macOS appearance as `theme:system` (`Env.IsDarkMode()`, on ready and on every system theme change).
- `ThemeMenu`: a round button left of the `?` (showing the current theme's glyph) opens the menu on the shared `Popover`. Going back to System shows the quiet notice "Theme: System" through a new `TaskStore.notify`. ADR 0027 records the design and amends 0024 and 0026.

## Review

1 review round; 4 findings raised, 1 fixed, 3 deferred, 0 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (spec, architecture, consistency, practices, tests) | Opus 5.5 | 1 | Every AC traced through `ThemeState`, the shell events, the cgo setter and the e2e spec; startup ordering and the Wails main-thread path checked against the Wails source | 1 / 1 / 0 |
| Security | Opus 5.5 | 1 | The `theme:set` allow-list, the Objective-C bridge, the `theme:system` payload and the stored pref; no new dependencies | 0 / 0 / 0 |
| UX | Sonnet 5.5 | 1 | The control's accessibility (names, `aria-*`, keys), the notice and how the menu coexists with the shortcuts panel | 0 / 1 / 0 |
| UI | Sonnet 5.5 | 1 | Reuse of `Popover` and `Notice`, token use in `tokens.css` and the menu, the corner layout | 0 / 1 / 0 |

### Verdict: **DONE** (round 1, Opus 5.5)

> No blocking or major findings. The risky parts were checked against the code and the Wails source: the theme:set allow-list, the main-thread cgo call, `Env.IsDarkMode` reading the system setting rather than the forced window, and the startup order. Lint, unit, acceptance and all theme e2e tests pass.

<details><summary>Deferred items (3)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | Tab inside the open Appearance menu moves the focus out without closing it | Low impact: Esc or a press outside closes it, and the shortcuts panel behaves the same; closing on Tab is a small follow-up |
| minor | The corner button copies the `?` button's CSS and hard-codes its 24px size | Two matching copies; add a `--corner-button` token or shared button with a third one |
| minor | `ThemeMenu` copies `StatusMenu`'s roving-focus key handling | A deliberate copy in the design; extract with a third radio menu |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/08d694c093bc0f27c3db65a59fe20c84d71cf50c/test/e2e/theme-switch.spec.ts#L158) | With nothing saved, the control shows System and the app follows macOS |
| [AC-2](https://github.com/nacx/dayplan/blob/08d694c093bc0f27c3db65a59fe20c84d71cf50c/test/e2e/theme-switch.spec.ts#L172) | Picking Dark while macOS is light turns the app dark at once, in the list, week and month |
| [AC-3](https://github.com/nacx/dayplan/blob/08d694c093bc0f27c3db65a59fe20c84d71cf50c/test/e2e/theme-switch.spec.ts#L192) | Picking Light while macOS is dark turns the app light at once |
| [AC-4](https://github.com/nacx/dayplan/blob/08d694c093bc0f27c3db65a59fe20c84d71cf50c/test/e2e/theme-switch.spec.ts#L205) | A forced Light or Dark ignores macOS changes |
| [AC-5](https://github.com/nacx/dayplan/blob/08d694c093bc0f27c3db65a59fe20c84d71cf50c/test/e2e/theme-switch.spec.ts#L228) | System follows macOS live, also after coming back from a forced theme |
| [AC-6](https://github.com/nacx/dayplan/blob/08d694c093bc0f27c3db65a59fe20c84d71cf50c/test/e2e/theme-switch.spec.ts#L277) | Going back to System shows a transient "Theme: System" label that takes no focus |
| [AC-7](https://github.com/nacx/dayplan/blob/08d694c093bc0f27c3db65a59fe20c84d71cf50c/test/e2e/theme-switch.spec.ts#L316) | Picking Light or Dark shows no label |
| [AC-8](https://github.com/nacx/dayplan/blob/08d694c093bc0f27c3db65a59fe20c84d71cf50c/test/e2e/theme-switch.spec.ts#L345) | The choice survives a reload |
| [AC-9](https://github.com/nacx/dayplan/blob/08d694c093bc0f27c3db65a59fe20c84d71cf50c/test/e2e/theme-switch.spec.ts#L372) | The saved theme is in place before the first frame (no flash) |
| [AC-10](https://github.com/nacx/dayplan/blob/08d694c093bc0f27c3db65a59fe20c84d71cf50c/test/e2e/theme-switch.spec.ts#L408) | A missing, unknown or unreadable saved value falls back to System; a failed save still applies |
| [AC-11](https://github.com/nacx/dayplan/blob/08d694c093bc0f27c3db65a59fe20c84d71cf50c/appearance_test.go#L19) | The choice reaches the shell and maps to the native appearance ([shell](https://github.com/nacx/dayplan/blob/08d694c093bc0f27c3db65a59fe20c84d71cf50c/ui/src/lib/shell.test.ts#L95)); the native window itself is checked on the installed app |
| [AC-12](https://github.com/nacx/dayplan/blob/08d694c093bc0f27c3db65a59fe20c84d71cf50c/test/e2e/theme-switch.spec.ts#L465) | Native controls take the effective theme's `color-scheme` |
| [AC-13](https://github.com/nacx/dayplan/blob/08d694c093bc0f27c3db65a59fe20c84d71cf50c/test/e2e/theme-switch.spec.ts#L497) | The control is in every view, named, with the current choice checked, and works with the pointer |
| [AC-14](https://github.com/nacx/dayplan/blob/08d694c093bc0f27c3db65a59fe20c84d71cf50c/test/e2e/link-click.spec.ts#L196) | The existing light/dark colour specs pass unchanged (they now wait for `data-theme`) |

Edge cases are also covered (picking System again, a popover open while the theme follows macOS). The native window (AC-11, and the native side of AC-9 and AC-12) has no browser equivalent and still needs a check on the installed app. The two `@perf` e2e specs that fail locally fail the same way on main.

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
