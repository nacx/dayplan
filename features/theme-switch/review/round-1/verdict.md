# Round 1 verdict: DONE

There are no blocking or major findings from me, security, UX or UI. I checked the parts that carry the risk against the code and against the Wails v3.1.0 source:
- the theme:set allow-list
- the main-thread cgo call
- `Env.IsDarkMode` reading `AppleInterfaceStyle`, so it reports macOS and not the forced window
- the startup order: the attribute is set and theme:set is sent before mount and well before `Window.Show()`

Lint, unit and acceptance tests pass, and so do all 18 theme-switch e2e tests. The full e2e run had two @perf failures. They also fail on main 726162b when run alone, so the cause is machine load, not this diff, which touches no row, drag or view-switch code. All four minor findings are deferred. The gate must still ask the user for the live check on the installed app (AC-11, plus the native side of AC-9 and AC-12): the agent couldn't drive the real app.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|----|----------|-------|--------|
| TEST-1 | minor | The acceptance README's AC-1 row cites `ui/src/lib/theme.svelte.test.ts`, which doesn't exist (the file is `ui/src/lib/theme.test.ts`; see `/Users/nacx/src/git-worktrees/dayplan-theme-switch/test/acceptance/theme-switch/README.md:29`) | Wrong path in the docs only; the tests exist and pass. It's a one-line change the conductor can make when finishing; not worth a round |
| UX-1 | minor | Tab inside the open Appearance menu leaves the menu open with the focus outside it | Low impact: a press outside or Esc still closes it, and the shortcuts panel behaves the same way. Closing on Tab is a small follow-up |
| UI-1 | minor | The corner button copies ShortcutHelp's `.help` CSS and hard-codes `24px` in its offset | Two copies that match today; add a `--corner-button` token or a shared corner button when a third one appears |
| CONS-1 | minor | ThemeMenu copies StatusMenu's roving-focus key and focus logic | design.md's reuse analysis chose the copy, and two copies are acceptable; extract when a third radio menu appears |

## Rejected
| ID | Reason |
|----|--------|
| — | None |

## Learnings candidates
- **Third radio menu:** a third radio-style `Popover role="menu"`, after StatusMenu and ThemeMenu, extracts the shared roving-focus menu (clamped highlight, a keydown that stops every key but Esc, mousemove highlight, ✓ mark) and the corner-button styling (`--corner-button`), instead of a third copy.
- **Native window state Wails doesn't expose:** follow ADR 0027's pattern:
  - a `_darwin.go` file with the `darwin && cgo` build tags, plus a stub for every other build
  - `NativeWindow()` called inside `InvokeSync`
  - the system appearance read from Go (`Env.IsDarkMode`, which reads user defaults) whenever a forced window can skew the webview's media query
- **Moved test files:** when an implementation note moves a test file, update the acceptance README's "Tested in" column in the same slice (theme-switch r1 TEST-1).
- **Risk trigger false positive:** the security trigger flagged `ui/src/styles/tokens.css`, probably because the name contains "token". The trigger pattern should leave out stylesheet design-token files.
