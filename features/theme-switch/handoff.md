# Handoff: theme-switch

## Source (free-text idea, verbatim)
"add a way to change the theme light/dark from the app"

## Mode
lean (project default)

## Context from the user so far
- Today the UI follows the macOS appearance only (`prefers-color-scheme` in ui/src/styles/tokens.css).
  The user wants to choose light or dark from inside the app.
- Related observations from the session that started this feature (README screenshots work):
  - UI preferences (view, show completed) are stored in WebKit localStorage via ui/src/lib/prefs.ts.
    That storage is keyed by the bundle id, so it's shared by every build with id dev.nacx.dayplan.
  - The window uses MacBackdropTranslucent and a hidden-inset title bar (main.go): a forced theme
    should probably also set the native window appearance so the traffic lights/backdrop match.
- Project tenets apply (in-place UX, never wait, minimal and polished; keyboard-first).
- UI-visible feature: per memory, present 3 visual design options in an interactive HTML prototype
  and let the user pick before the design gate.

## First step
Build done (5 slices, c5f7aee); run the review phase. Pending: the user's live native-window checks (AC-11 etc.).
