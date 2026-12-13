## Reviewer: security
## Scope checked
I reviewed the diff 726162b..c5f7aee from diff.patch and `git diff`, covering the security-relevant files: appearance.go, appearance_darwin.go (cgo/Objective-C), appearance_other.go, main.go (the `theme:set` and `theme:system` events), ui/src/lib/shell.ts, theme.ts, theme.svelte.ts, App.svelte, tasks.svelte.ts, and ThemeMenu.svelte (grep only), plus prefs.ts `loadPrefChoice`. I also read the spec's security section and settled.md, and checked that the range changes no go.mod, go.sum, package.json or lockfile. I ran nothing against the app or any external service.

Trust boundaries the change touches:
- **UI to Go, `theme:set`.** Go accepts only an exact string from an allow-list (`system`, `light`, `dark`), in `appearanceOf` (/Users/nacx/src/git-worktrees/dayplan-theme-switch/appearance.go:34). If the payload isn't a string, or isn't one of those three, Go logs it and does nothing else. The value that reaches cgo is one of the enum ints 0, 1 or 2. In `setWindowAppearance`, any other int would mean nil, which is a safe default. The Objective-C call runs on the main thread through `InvokeSync`, with the pointer from Wails' `NativeWindow()` and a nil check.
- **Go to UI, `theme:system`.** The payload is a single boolean from `Env.IsDarkMode()`. The UI type-checks it (`typeof dark === "boolean"`) before using it.
- **localStorage, the `dayplan.theme` pref.** It is read through `loadPrefChoice`, which accepts only the values in `THEMES` and falls back to `system` for anything else. It ends up only in `data-theme`, which takes one of two fixed values. Nothing in the theme code uses `{@html}`, `innerHTML` or `eval`.
- **Logging.** `logger.Warn("unknown theme", "data", e.Data)` logs a UI-supplied value. The source is the app's own bundled frontend, slog structures the value, and it isn't a secret. I found no concrete principal or outcome, so it isn't a finding.
- **tokens.css.** It was flagged as security-sensitive, but it contains only CSS custom properties keyed on `[data-theme]`. It loads nothing from outside the app and has no injection surface.
- **Supply chain.** No new dependencies.

## Findings
No findings.

## Learnings candidates
- The risk trigger flagged `ui/src/styles/tokens.css` as security-sensitive. That looks like a false positive (perhaps the filename matches "token"). The trigger pattern could leave out stylesheet design-token files.
