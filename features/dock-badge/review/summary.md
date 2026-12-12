# Review summary: dock-badge

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected | Verdict |
|---|---|---|---|---|---|---|---|---|
| 1 | architecture, consistency, practices, security, test, spec, api, ux | 3 (API-1=PRAC-1 dup, SPEC-1) | 2 (CONS-1, CONS-2) | 9 | API-1/PRAC-1 (FX-1), ARCH-1 (FX-2), API-2, PRAC-2, PRAC-3, PRAC-4 (FX-3) | CONS-1, CONS-2, SPEC-1 (downgraded), SPEC-2/TEST-1, UX-1, PRAC-5 | SPEC-1 as blocking (a never-shown window can't be closed) | FIX → c931e07 |
| 2 | api, practices, consistency, spec (full range) | 0 | 0 | 1 (PRAC-1) | PRAC-1 at sign-off (c5243db) | — | — | DONE |

## Deferred
- CONS-1: settable test clock in 3 copies → decide shared home (internal/testutil) at learn.
- CONS-2: dock-badge acceptance helpers duplicate today-list's → move to test/acceptance/harness in a separate cleanup.
- SPEC-1 (residual): UI's first Window.Show() can race with a close after the 1.5 s fallback / Dock show → revisit if seen in manual checks.
- SPEC-2/TEST-1 + UX-1: manual installed-app checks for AC-6..AC-9 incl. full-screen and minimized reopen → pending with the human (README checklist).
- PRAC-5: bounded poll in waitPendingDay → accepted.

## Final checks (HEAD c5243db)
make check clean · make lint 0 issues · make test pass (AC-1..AC-4) · make build pass (at c931e07) · make breaking vs main pass · buf lint pass.
