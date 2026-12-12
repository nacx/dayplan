# Review summary: shortcut-help
Mode: lean (max 3 rounds) · Rounds: 2 · Final verdict: DONE (r2)

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected |
|---|---|---|---|---|---|---|---|
| 1 | combined, security, ux, ui | 0 | 2 (CONS-1 e2e locator copies, CONS-2 raw sizes) | 4 (PRAC-1, UX-1, UX-2, UX-3) | 2 (FX-1, FX-2 in a536ac6) | 2 (PRAC-1, UX-2) | 2 (UX-1 settled labels, UX-3 settled Esc-in-field) |
| 2 | combined, security, ux, ui | 0 | 0 | 1 (CONS-1 calc 12px) | 0 | 1 (CONS-1) | 0 |

## Deferred
- PRAC-1 (minor): after a click inside the panel and Esc, focus returns to the `?` button; ␣/↵ might then act twice. Not reproduced; a future e2e could check it.
- UX-2 (minor): opening the panel without focus isn't announced to VoiceOver; check by hand.
- r2 CONS-1 (minor): 12 px insets written as `calc(2 * var(--space-2))` rather than a named token.

## Final checks (a536ac6)
`make lint` 0 · `make test` 0 (1072 vitest + Go + acceptance) · e2e without @perf 0 (shortcut-help 9/9) · `make build` 0 · `make check` clean · `@perf` specs: load noise, failed on main fc71b51 likewise. Real app: built bundle launched with a fresh DB/log: "ui ready", no "ui error".
