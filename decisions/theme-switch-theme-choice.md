# Theme choice and native appearance (proposed ADR 0027, theme-switch)

Status: approved at the theme-switch design gate (2026-12-13); committed as `docs/adr/0027-theme-choice.md` during build.
Amends ADR 0024 (two new shell-fact events: `theme:set` UI → Go, `theme:system` Go → UI) and ADR 0026 (the window corner holds the Appearance button beside the `?`).

- The theme is a local UI pref (`dayplan.theme`: `system | light | dark`, default system), through `prefs.ts`.
- The UI resolves the effective theme and sets `data-theme` on `<html>` synchronously (before mount); the dark palette in `tokens.css` keys on `:root[data-theme="dark"]`, not on the media query; `color-scheme` follows the attribute.
- The native window follows through `theme:set` and a darwin+cgo `NSWindow.setAppearance` (nil / Aqua / DarkAqua) via Wails' `NativeWindow()` + `InvokeSync`, because Wails 3.1 has no public setter. First cgo in the repo, confined to package main (`appearance_darwin.go`, `darwin && cgo`; stub `appearance_other.go`).
- The macOS appearance comes from the shell (`theme:system` from `Env.IsDarkMode()` on `shell:ready` and on `Common.ThemeChanged`), because a forced window makes WebKit's `prefers-color-scheme` report the forced value. `matchMedia` is only the startup value and the browser/e2e fallback.
