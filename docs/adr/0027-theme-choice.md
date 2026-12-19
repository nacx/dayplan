<!--
  Copyright 2026 Ignasi Barrera

  Licensed under the Apache License, Version 2.0 (the "License");
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
-->

# 27. Theme choice and the native window's appearance

**Status:** accepted (2026-12-13), amends [0024](0024-reminders-and-notifications.md) and
[0026](0026-shortcut-help-popover.md); amended by [0036](0036-hub-mode-and-sync-control.md): cgo
may also live in a darwin-only OS adapter (`internal/adapter/mdns`)

**Context.** The UI followed the macOS appearance only: one `@media (prefers-color-scheme: dark)`
block in `tokens.css`. Users want to pick light or dark from the app. The window has a translucent
backdrop and a hidden-inset title bar, which follow the window's `NSAppearance`, not the CSS, so a
theme forced in the CSS alone would sit on a mismatched backdrop and traffic lights. Wails 3.1
applies `MacWindow.Appearance` only when the window is created, and has no public setter. It does
export the window's `NSWindow` (`WebviewWindow.NativeWindow()`) and `application.InvokeSync`. The
app supports macOS 13 (Safari 16), so CSS `light-dark()` isn't available.

**Decision.**
- **A local choice.** The theme is a UI preference, `dayplan.theme` = `system | light | dark`
  (default `system`), kept through `prefs.ts` like the view. It is not part of the core or the API.
- **The UI resolves the theme.** `ThemeState` (`ui/src/lib/theme.svelte.ts`) holds the choice and
  the macOS appearance, and writes the effective theme to `<html data-theme="light|dark">`
  synchronously: before mount (the window shows only after the first paint, so there is no flash)
  and on every change. The dark palette and `color-scheme` key on `:root[data-theme="dark"]`, not on
  the media query, so a forced choice overrides macOS and native web controls follow.
- **The native window follows.** The UI emits `theme:set` (`"system" | "light" | "dark"`), a new
  UI → shell fact (amends 0024). `main.go` sets the `NSWindow` appearance (nil, Aqua or DarkAqua) on
  the main thread through `NativeWindow()`, in `appearance_darwin.go` (`//go:build darwin && cgo`,
  with a stub `appearance_other.go`). It is the repo's first cgo, confined to package main. CI's
  Linux purego jobs never compile it.
- **The macOS appearance comes from the shell.** Once the window is forced, WebKit's
  `prefers-color-scheme` reports the forced value, not macOS's. So `main.go` pushes `theme:system`
  (`{dark}` from `Env.IsDarkMode()`) on `shell:ready` and on every `Common.ThemeChanged`, a new
  shell → UI fact. `ThemeState` trusts it as soon as it arrives. The media query is only the
  startup value and the browser/e2e source.
- **The control sits in the window's corner** (amends 0026): a round button left of the `?`,
  showing the current choice's glyph, opens an "Appearance" menu (`ThemeMenu`, the shared `Popover`
  with three `menuitemradio`). Unlike the `?` panel it takes the focus and keeps every key but Esc,
  like the status menu. Going back to System shows the quiet notice "Theme: System", because it may
  look the same. There is no keyboard shortcut.

**Consequences.**
- Theme colours stay in one block in `tokens.css`, now keyed on `data-theme`. JS must run before the
  dark palette applies, which it always does before the window is shown.
- Tests that emulate a colour scheme wait for `data-theme` (it changes on the media query's
  `change` event).
- A dev build and the installed app share the saved theme, like the other UI prefs (they share the
  bundle ID).
- Native code beyond Wails' API follows this pattern: a `_darwin.go` file in package main with
  `darwin && cgo`, a stub for everything else, the window reached through `NativeWindow()` on the
  main thread.
