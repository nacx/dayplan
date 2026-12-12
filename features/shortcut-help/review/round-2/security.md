## Reviewer: security
## Scope checked
I read the round-2 diff (`/Users/nacx/src/dayplan/.factory/features/shortcut-help/review/round-2/diff.patch`, b685d22..a536ac6), the round-1 verdict and `settled.md`. I grepped `ui/src/lib/components/ShortcutHelp.svelte` and `ui/src/lib/shortcuts.ts` for `{@html}`, `innerHTML`, `eval`, `fetch` and `localStorage`, and found none. I also checked the full feature range (fc71b51..a536ac6) for dependency or manifest changes (`*.json`, `go.mod`, `go.sum`, lockfiles), and there are none.

## Findings
None. This round adds no trust boundary.
- **tokens.css and ShortcutHelp.svelte:** CSS custom properties now replace literal sizes. They are static and no input reaches them.
- **e2e tests:** the panel locator moved into the shared `test/e2e/calendar.ts` helper. This is test code only and does no I/O beyond the local test harness.
- **No other surface:** the change adds no dependencies, secrets, network calls, file access, API changes or HTML injection.

## Learnings candidates
- The security risk trigger flags `ui/src/styles/tokens.css` as security-sensitive, almost certainly because "tokens" is in the filename. Round 1 already raised this. It should be narrowed, for example by excluding `*.css` or matching auth/credential token paths only, so design-token files don't trigger a security review.
