# Plan: Choose the light or dark theme from the app
Branch: theme-switch · Worktree: /Users/nacx/src/git-worktrees/dayplan-theme-switch

Green, for every slice: `make check` (clean tree), `make lint`, `make test`, and `make test-e2e` with a
per-worktree `E2E_PORT` (re-run `@perf` failures alone before calling them regressions). A fresh worktree
needs `make ui-build` once before `make lint`/`go build`.

**UI contract for tests** (fixed in slice 0, which the e2e test writer relies on):
- The corner button is `getByRole("button", { name: "Appearance: <System|Light|Dark>" })`, with
  `aria-haspopup="menu"` and `aria-expanded`.
- The menu is `getByRole("menu", { name: "Appearance" })`. Its items are `getByRole("menuitemradio", { name: "System" | "Light" | "Dark" })`
  (the accessible name is exactly the theme name; System's "Light now"/"Dark now" hint is `aria-hidden`),
  with `aria-checked`.
- `<html data-theme="light|dark">` is the effective theme. The pref key is `dayplan.theme`.
- The notice is the existing `getByRole("status")`, text `Theme: System`, gone after 4 s.

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: every type, seam and stub the design names, compiling, with no behaviour, so the e2e writer can
  target the UI contract and later slices only fill in bodies.
- Files:
  - create `ui/src/lib/theme.ts`: `Theme`, `Effective`, `THEMES`, `THEME_NAMES`, and
    `effectiveTheme`, which throws "not implemented".
  - create `ui/src/lib/theme.svelte.ts`: `THEME_PREF`, `THEME_SYSTEM_NOTICE`, `SystemScheme`, and a
    `ThemeState` with the designed signature. The stub sets `choice = "system"` and
    `system = scheme.matches ? "dark" : "light"`; `choose` returns false; `destroy` is a no-op. It writes
    no attribute yet.
  - modify `ui/src/lib/shell.ts`: `ShellBridge.setTheme` / `onSystemTheme`, and the `THEME_SET` /
    `THEME_SYSTEM` names. `wailsShell` and `fakeShell` get no-op stubs (`onSystemTheme` returns a no-op
    unsubscribe). `fakeShell` exposes `theme` and `systemTheme(dark)`.
  - create `ui/src/lib/components/ThemeMenu.svelte`: the props contract. It renders only the corner
    button with its contract name and `aria-*`, and has no menu yet.
  - modify `ui/src/lib/stores/tasks.svelte.ts`: `notify(text)` stub (no-op).
  - create `appearance.go`: `appearance` and its constants, and `appearanceOf` returning `false`.
  - create `appearance_other.go`: `//go:build !darwin || !cgo`, no-op `setAppearance`.
  - create `appearance_darwin.go`: `//go:build darwin && cgo`, a `setAppearance` stub with no cgo yet.
  - modify `main.go`: add the `eventThemeSet` / `eventThemeSystem` constants and the `systemThemeEvent`
    type. No handlers yet.
  - create `test/acceptance/theme-switch/README.md`: the license header and AC table, with the "Tested in"
    column from the design's AC map.
- Done when: green. Nothing user-visible changes, because App doesn't mount anything new yet.
- Depends on: —

## Slice 1 — Theme state and data-theme tokens
- ACs: AC-1, AC-5, AC-10, AC-12, AC-14
- Goal: the theme engine in the UI, so the app keeps following the system through `data-theme`.
- Files:
  - `ui/src/styles/tokens.css`: move the dark block to `:root[data-theme="dark"]` with
    `color-scheme: dark`, and add `:root[data-theme="light"] { color-scheme: light }`. Bare `:root` keeps
    `color-scheme: light dark`.
  - `theme.ts`: implement `effectiveTheme`.
  - `theme.svelte.ts`: implement `ThemeState` in full:
    - load the pref with `loadPrefChoice`;
    - synchronous `root.dataset.theme` writes;
    - the scheme listener, and `shell.onSystemTheme` taking over once it fires;
    - `choose`, which saves with `savePrefChoice`, calls `setTheme`, and returns whether the choice changed;
    - `destroy`;
    - `setTheme(choice)` at construction.
  - `App.svelte`: `const theme = new ThemeState({ root: document.documentElement, scheme: matchMedia("(prefers-color-scheme: dark)"), shell })`
    at the top level right after `shell`, and `theme.destroy()` on unmount.
- Reuse: `loadPrefChoice`/`savePrefChoice`; `ViewState` shape.
- Unit tests to add: `theme.test.ts` (`effectiveTheme` table) and `theme.svelte.test.ts`, covering:
  - default System;
  - a stored value applied;
  - invalid, missing or throwing storage falls back to System;
  - `choose` changes, saves, writes the attribute, calls `setTheme` and returns true, and returns false for
    a same-value choose;
  - storage `setItem` throwing still applies the theme;
  - scheme change under System flips the attribute, and under a forced theme doesn't;
  - after `fakeShell.systemTheme(x)`, scheme changes are ignored and the shell value drives System;
  - `destroy` removes the listeners.
- Acceptance tests to turn green: the e2e default/System-follow/fallback/`color-scheme` tests (AC-1, 5,
  10, 12) and the existing colour specs (AC-14: `link-click`, `markdown-notes`, `priority-marker`).
- Done when: green.
- Depends on: 0

## Slice 2 — Appearance menu, choice and notice
- ACs: AC-2, AC-3, AC-4, AC-6, AC-7, AC-8, AC-9, AC-13
- Goal: the corner control end to end in the web UI.
- Files:
  - `ThemeMenu.svelte`, in full:
    - the button copies `.help`'s look at `right: calc(var(--space-corner) + 24px + var(--space-2))`;
    - the three 16-viewBox glyphs from the prototype;
    - `Popover role="menu" label="Appearance" align="end" inside={button.contains}`;
    - an "Appearance" title line using `--text-2xs` small caps;
    - three `menuitemradio`, each with a glyph, a name, a ✓ and System's `aria-hidden` hint "Light now"/"Dark now" from `system`;
    - a roving highlight, ↑/↓/Home/End, Enter/Space to choose, and every key except Esc stops at the menu;
    - choosing calls `onchoose(t)`, then `onclose`.
  - `App.svelte`:
    - an `appearance` open state;
    - opening it closes `help`, and the `?` key or button closes `appearance`;
    - both close on a view switch, the same way `help` does today;
    - mount `<ThemeMenu choice={theme.choice} system={theme.system} … onchoose={(t) => { if (theme.choose(t) && t === "system") store.notify(THEME_SYSTEM_NOTICE); }} />` next to `ShortcutHelp`.
  - `stores/tasks.svelte.ts`: implement `notify`, and route the `ROLLBACK_NOTICE` sites through it.
- Reuse: `Popover`, the `.help` corner styles, the `StatusMenu` item look and key contract, and `Notice`.
- Unit tests to add:
  - `ThemeMenu.test.ts`:
    - the button's name follows `choice`;
    - opening it shows the menu with three items and `aria-checked`;
    - keys move the highlight, Enter calls `onchoose`, and Esc calls `onclose`;
    - non-Esc keys don't propagate;
    - System's hint follows `system`.
  - `tasks.test.ts`: two `notify` calls with the same text give distinct ids, and rollback still notifies.
- Acceptance tests to turn green: the e2e pick, notice, persistence, no-flash and control tests (AC-2, 3,
  4, 6, 7, 8, 9, 13) in list, week and month.
- Done when: green, and `make dev` shows the menu working in a browser.
- Depends on: 1

## Slice 3 — Native window appearance (riskiest)
- ACs: AC-11 (and the in-app checks of AC-4, AC-5, AC-6, AC-9)
- Goal: the native window and the real macOS appearance in the app.
- Files:
  - `shell.ts`:
    - `wailsShell.setTheme` sends `emit(THEME_SET, t)`; `emit` gains an optional data argument;
    - `onSystemTheme` parses `{dark: boolean}` and ignores anything else.
  - `appearance.go`: implement `appearanceOf`.
  - `appearance_darwin.go`:
    - a cgo preamble (`-x objective-c`, `-framework Cocoa`);
    - `setWindowAppearance(void*, int)` → `setAppearance:` with nil, Aqua or DarkAqua;
    - `setAppearance` runs `application.InvokeSync`, skipping a nil `NativeWindow()`.
  - `main.go`:
    - the `theme:set` handler, which logs Warn on a bad payload;
    - `(*uiShell).systemTheme()`, which emits `systemThemeEvent{Dark: app.Env.IsDarkMode()}` only after
      ready;
    - call it from `ready()` and from `OnApplicationEvent(events.Common.ThemeChanged, …)`.
- Unit tests to add:
  - `appearance_test.go`: a table for `appearanceOf` with `"system"`, `"light"`, `"dark"`, `""`, `"Dark"`,
    `nil`, `1` and a map.
  - `shell.test.ts`: `theme:set` is emitted with its data, and `theme:system` parsing accepts a boolean
    and ignores junk.
- Installed-app verification: `make install`, then launch the installed app per memory "verify the real
  app launch", and record what you see in the slice report.
  - AC-11: screencapture the window with macOS light and Dark chosen (dark title bar, backdrop and traffic
    lights), then Light while macOS is dark, then System.
  - AC-9: quit with Dark saved while macOS is light, relaunch, and check that the first visible frame is
    dark.
  - AC-6 and AC-5: with Dark chosen, flip macOS to dark and back to light, pick System, and check the app
    is light right away. The System row's hint must match macOS while a theme is forced.
  - Native web controls (AC-12) in the app: the time picker and a scrollbar.
- Done when: green, and the installed-app checks pass. Any check that can't be automated is shown to the
  user as screenshots.
- Depends on: 0 (built after 2 so the control exists for the checks)

## Slice 4 — Docs and ADR
- ACs: none (docs)
- Files:
  - create `docs/adr/0027-theme-choice.md` from `BRAIN/decisions/theme-switch-theme-choice.md`, with the
    license header and the `**Status:** accepted (date), amends [0024], [0026]` line.
  - add "amended by [0027](…)" to the status lines of 0024 and 0026.
  - `docs/design.md`:
    - the Color line becomes "a System/Light/Dark choice, data-theme";
    - the corner strip now holds the Appearance button and the `?`;
    - the Appearance menu.
  - `docs/architecture.md`:
    - `theme:set` and `theme:system` in the shell-facts event list;
    - the darwin cgo appearance file in package main.
- Done when: `make check` is clean.
- Depends on: 3

## Expected-failing tracker
| AC | Turned green in slice |
|----|-----------------------|
| AC-1 | 2 (engine in 1; its e2e also checks the control) ✓ |
| AC-2 | 2 ✓ |
| AC-3 | 2 ✓ |
| AC-4 | 2 (in-app check in 3) ✓ |
| AC-5 | 2 (engine in 1; its e2e also checks the control) (in-app check in 3) ✓ |
| AC-6 | 2 (in-app check in 3) ✓ |
| AC-7 | 2 ✓ |
| AC-8 | 2 ✓ |
| AC-9 | 2 (in-app check in 3) ✓ |
| AC-10 | 2 (engine in 1; its e2e also checks the control) ✓ |
| AC-11 | 3 (installed app + unit) |
| AC-12 | 2 (engine in 1; its e2e also checks the control) (in-app check in 3) ✓ |
| AC-13 | 2 ✓ |
| AC-14 | 1 ✓ (link-click/priority-marker sync on data-theme) |
