# Round 2 verdict: DONE
All three round-1 fix items are resolved in the code, and each fix has its own test.
- **FX-1 (https-only worker URLs):** enforced in three places, each tested:
  - the `--url` flag parser;
  - `Store.Pair`'s validator;
  - a scheme-checking wrapper around the pinned transport, which also covers redirects.
- **FX-2:** the spec's "sync recovered" and "sync stopped" log lines are in place.
- **FX-3:** the CLI's status now uses `stateOf`, so the state is worked out in one place.
- **Deferred round-1 PRAC-1 is fixed too:** a failed progress read is no longer saved as zero progress.

No reviewer found anything blocking or major. The security specialist confirmed the FX-1 fix independently, with no findings. All remaining findings are minor polish. Checks are green (`make check`, `make lint`, `make test`, including all 26 sync-client acceptance ACs). I re-ran the three touched packages with `-race` and they pass. All 26 ACs are met.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1 | minor | Re-pairing while the app runs swaps sessions without logging "sync stopped" for the old worker | The spec is met on the Stop and unpair exits that FX-2 named, and "sync started" names the new pairing. This is a one-line addition the next time `loop.go` is touched. |
| ARCH-1 | minor | ADR 0035 doesn't say that worker URLs must be https | This is ADR housekeeping, not a change of mechanism. Add one clause the next time the ADR is edited (feature 7). |
| UX-1 | minor | A rejected `--url` echoes any user-info password back in the error | Checked: `CheckWorkerURL` formats the full URL with `%q`. The password is one the user just typed on their own command line, and such a URL is never stored or dialled. Redact with `url.Redacted()` when this message is next touched. |
| UX-2 | minor | Pair usage errors print twice and carry an "invalid argument:" prefix; the `--url` help doesn't mention https | Exit code and content are correct. The double print comes from the existing flag-set error path, not from this round. Polish for feature 7's pairing UX. |
| PRAC-2, PRAC-3, PRAC-4, PRAC-5, SEC-2, API-1, API-2, UX-1 (r1), UX-2 (r1), UX-3 (r1) | minor | Carried over from round 1 | Reasons unchanged from the round-1 verdict |

## Rejected
| ID | Reason |
|---|---|
| none | |

## Learnings candidates
- A certificate-pinning client enforces https in three places:
  - the flag parser;
  - the stored-config validator;
  - a RoundTripper wrapper around the pinned `http.Transport`.

  The wrapper covers redirects, because `http.Client` sends every hop through the same RoundTripper. Tests that need the inner transport reach it through an `Unwrap()` method. The reference implementation is `/Users/nacx/src/git-worktrees/dayplan-sync-client/internal/adapter/syncclient/transport.go` together with `CheckWorkerURL` in `/Users/nacx/src/git-worktrees/dayplan-sync-client/internal/core/syncstate.go`. (Stacks: go, any. Applies to: design, build, review. From r1 SEC-1 / FX-1, confirmed in r2 by combined and security.)
- Validation errors for URLs never echo user info: use `url.Redacted()`, or name the rule without printing the value. (Stacks: go, any. Applies to: build, review. From UX-1.)
