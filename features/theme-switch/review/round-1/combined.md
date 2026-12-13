## Reviewer: combined
## Scope checked
- Read the context pack, spec.md (I wrote the AC table before opening design.md), design.md, settled.md, implementation-notes.md, checks.md, ADR 0027, and the brain's conventions.md and abstractions.md (popover keys, row-popover controller duty, test-fixture duty).
- Code read in the diff: `appearance.go`, `appearance_darwin.go`, `appearance_other.go`, `appearance_test.go`, `main.go` (window Hidden, show fallback, theme:set handler, ThemeChanged → `systemTheme`, `ready()`), `ui/src/lib/theme.ts`, `ui/src/lib/theme.svelte.ts`, `ui/src/lib/shell.ts`, `ui/src/App.svelte` (construction order, onMount → `Window.Show()` after `store.start`), `ThemeMenu.svelte`, `tokens.css`, `tasks.svelte.ts` `notify`, the unit tests, `test/e2e/theme-switch.spec.ts` (AC-9 and the test list), and the link-click and priority-marker spec edits.
- Checked in Wails v3.1.0 source:
  - `Env.IsDarkMode` on darwin reads `NSUserDefaults AppleInterfaceStyle`, so it gives the system setting and not the forced window.
  - `Common.ThemeChanged` maps to `ApplicationDidChangeTheme` (`AppleInterfaceThemeChangedNotification`).
  - Custom event listeners run from per-listener inboxes, and `dispatchOnMainThread` calls the function directly when already on the main thread, so `InvokeSync` from the theme:set handler can't deadlock.
  - `NativeWindow()` returns nil when the window is destroyed. The cgo helper handles that.
  - The darwin cgo app file is `!purego`. CI's purego and Linux jobs exclude `appearance_darwin.go` through `darwin && cgo`, which checks.md confirms.
- Searches across the codebase:
  - `prefers-color-scheme`: there is no other media-query dark block left in `ui/src`.
  - `menuitemradio` and `function highlight`: StatusMenu and ThemeMenu share the roving-menu pattern.
  - `<Notice`: there is one instance, in App, so the "Theme: System" notice shows in every view.
  - `theme.svelte.test`: only the acceptance README mentions it.
- Commands: only read-only `git diff`, `grep` and `sed`. I did not re-run the toolchain; checks.md has everything green except two @perf specs that fail the same way on main.

## Findings
| AC | verdict | evidence |
|----|---------|----------|
| AC-1 | met | `ThemeState` constructor: `loadPrefChoice(THEME_PREF, "system", THEMES)`, system from `scheme.matches`; e2e AC-1; unit "defaults to System" |
| AC-2 | met | `choose` → `#apply` (synchronous `data-theme`) → `setTheme`; e2e AC-2 in list, week and month |
| AC-3 | met | same path; e2e AC-3 |
| AC-4 | met | `effectiveTheme` ignores system for a forced choice; `setTheme` is never sent on a system change; e2e AC-4 and unit |
| AC-5 | met | in the app, `theme:system` is pushed on ThemeChanged (reads `AppleInterfaceStyle`, unaffected by the forced window), and the scheme is the fallback; e2e AC-5 plus the open-popover edge case and back-from-forced |
| AC-6 | met | `chooseTheme` calls `store.notify(THEME_SYSTEM_NOTICE)` only when `choose` returns true and t is system; the existing Notice; e2e AC-6 and the "System again shows no label" edge case |
| AC-7 | met | no notify for light or dark; e2e AC-7 |
| AC-8 | met | `savePrefChoice` in `choose`; e2e reload for all three choices |
| AC-9 | met (web), human check (native) | attribute written in App's top-level script before mount, `theme:set` emitted before `shell.ready()`, window shown only after `store.start()` and `fitted`; the e2e MutationObserver asserts the only value is the saved one, already set at DOMContentLoaded |
| AC-10 | met | `loadPrefChoice` allowlist and try/catch; e2e for unknown, wrong case, unreadable and save failure |
| AC-11 | implemented, human step | `setAppearance` → `NSWindow setAppearance:` nil, Aqua or DarkAqua on the main thread; covered by the `appearanceOf` table and the shell.test emit test. The live check on the installed app is still open (checks.md: the frontmost guard refused keystrokes). The gate must ask the user for it explicitly |
| AC-12 | met (web), human check (native) | `color-scheme: light` and `color-scheme: dark` are keyed on `data-theme`; e2e AC-12 checks computed `color-scheme` |
| AC-13 | met | the button has `aria-label="Appearance: <Name>"`, `aria-haspopup`, `aria-expanded`; three `menuitemradio` with `aria-checked`; it is mounted at App level beside ShortcutHelp, so it is in every view; e2e in list, week and month; ThemeMenu.test |
| AC-14 | met | the assertions in link-click and priority-marker are unchanged. Both specs gained a poll for `data-theme`, because the CSS now flips on the media-query change event rather than at style recalc. This is recorded in implementation-notes slice 1 as a deviation and doesn't change what is checked |

### TEST-1 [minor] The acceptance README cites a test file that doesn't exist
- Where: `test/acceptance/theme-switch/README.md:29` (AC-1 row: "unit: `ui/src/lib/theme.svelte.test.ts`")
- Rule: checklist §3, the acceptance map points at real tests.
- Evidence: `ls ui/src/lib/theme*` shows only `theme.svelte.ts`, `theme.test.ts` and `theme.ts`. Implementation-notes slice 1 records the move to `theme.test.ts`, but the README wasn't updated.
- Fix: change the path to `ui/src/lib/theme.test.ts`.

### CONS-1 [minor] A second copy of the roving radio-menu key and focus logic
- Where: `ui/src/lib/components/ThemeMenu.svelte` (`highlight`, `keydown`, the `.items` and `.item` markup and CSS), next to `StatusMenu.svelte:96-145`.
- Rule: checklist §2, duplication.
- Evidence: the clamped `highlight`, the stop-every-key-but-Esc `keydown`, the ↑/↓/Home/End handling, the `onmousemove` highlight and the ✓ mark are near-identical. The design's reuse analysis chose a pattern copy on purpose ("not reused as a component: it is task-status specific"). With two copies this is acceptable, and the keydown follows the conventions.md Popover-keys rule exactly.
- Fix: none this round. Record a learning that a third radio menu extracts the shared roving-menu part (see below).

No blocking or major findings. Things I checked and found sound:
- ARCH: Wails stays confined to package main. The cgo is isolated behind the build tags with a stub. The ShellBridge seam is extended on both `wailsShell` and `fakeShell`. `theme.ts` keeps the seam from importing the state module.
- PRAC: the payload is validated in Go (`appearanceOf`) and in TS (`typeof dark === "boolean"`). The `systemTheme` push is guarded by `isReady`, and `ready()` re-pushes, so a launch-time ThemeChanged isn't lost. The listener is removed in `destroy`. The theme:set → main-thread path is safe.
- Two edges I looked at and rejected as findings:
  - If JS fails before `ThemeState` is built, the fallback-shown window renders the light palette on a system-appearance backdrop. This is outside the spec, and ADR 0027 Consequences documents it.
  - Theoretically, theme:set and `Window.Show` travel on separate runtime requests. In practice `Show` waits for the `store.start()` round trip, so the ordering holds.
- Specialist areas, in passing: the `tokens.css` security trigger is a pure selector move with no value changes. UX and UI placement (a corner button left of `?`, the "Now" hint, the notice) match settled option A.

## Learnings candidates
- A third radio-style `Popover role="menu"` (after StatusMenu and ThemeMenu) extracts the shared roving-focus menu (highlight clamp, stop-every-key-but-Esc keydown, mousemove highlight, ✓ mark) instead of copying it a third time.
- Native window state that Wails doesn't expose follows ADR 0027's pattern: a `_darwin.go` file with `darwin && cgo` plus a stub, `NativeWindow()` on `InvokeSync`, and the system setting read from Go (`Env.IsDarkMode`, i.e. user defaults) whenever the webview's media query can be skewed by the forced window.
- When an implementation note moves a test file, update the acceptance README's "Tested in" column in the same slice (theme-switch r1 TEST-1).

(Specialists this round: security, ux, ui. Per protocol the verdict follows once their reports are provided.)
