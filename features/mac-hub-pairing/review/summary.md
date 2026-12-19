# Review summary: mac-hub-pairing

Mode: lean (max 5 rounds). Verdict: DONE in round 2 (83af15e).

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected |
|---|---|---|---|---|---|---|---|
| 1 | combined, security, api, ux, ui | 2 (PRAC-1 mDNS discover under the client's deadline; PRAC-2 port-less addresses got 7443) | 4 (SPEC-1 logs, CONS-1 sanitiser, UX-1 port Enter-only, UI-1 repeated styles) | 15 | 4 (FX-1..FX-4, + optional SEC-1 cap of 4 discovered URLs) | 15 (incl. UX-1, UI-1) | 0 |
| 2 | combined, security | 0 | 0 | 2 (SEC-1 = PRAC-1 early stop on a non-matching advert; PRAC-2 per-session log) | 0 | 2 | 0 |

## Deferred
- SEC-1/PRAC-1 (r2, minor): Discover's early stop can end on a non-matching instance before the pinned hub answers — delay only; fix: stop early only on a fingerprint match, with a darwin test.
- PRAC-2 (r2, minor): found-worker log "once per change" is per session (CLI SyncOnce logs each pass).
- UX-1 (r1, major): hub port applies on Enter only (as designed); add a visible Apply.
- UI-1 (r1, major): `.btn`/`.hint`/`.err`/`.sep` repeated across the sync panel components; extract a shared popover button/style.
- SEC-2 (r1): deleted sync key may remain in free SQLite pages/WAL — with feature 17 (Keychain).
- API-1 ADR number in a proto comment; API-2 page token breaks if its device is revoked mid-listing; API-3 undocumented no-address FAILED_PRECONDITION and code created before that check.
- UX-2/UI-3 devices list loading state and retry; UX-3 silent copy failure; UX-4 hub/worker wording and setup-link hint; UX-5 focus after New code / confirm; UI-2 `#fff` on the primary button.
- PRAC-3 synchronous mDNS calls hold locks; PRAC-4 in-flight pass can restore an old last_url; PRAC-5 hub that fails to open at launch shows bare "Offline".

## Final checks (83af15e)
make lint 0 · purego vet 0 · make test 0 (incl. 28 feature acceptance tests) · darwin mDNS test (real responder) 0 · sync-panel e2e 6/6 (full e2e 407/407 at 4bf79fa; round 2 touched no UI) · make check clean.
