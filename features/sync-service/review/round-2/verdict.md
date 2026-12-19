# Round 2 verdict: DONE
Both round-1 fix items are resolved, and I checked each against the code and the connect-go v1.21.1 source.
- **FX-1 (Pair size cap):** Pair now goes to its own handler, built with `WithReadMaxBytes(maxPairBytes)` and still wrapped in `MaxBytesReader`. The test covers plain and gzip bodies on both sides of the 4 KiB cap. The proto, the generated code and the OpenAPI all list RESOURCE_EXHAUSTED.
- **FX-2 (`--help`):** it lists every command, keeps `:7443` visible, has no stray space in the header and exits 0. Each subcommand has its own help.

All checks are green and all 31 ACs are met. None of the four reviewers (combined, API, UX, security) reported a blocking or major finding. The four minor findings are deferred.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| TEST-1 (combined) | minor | The wire cap (`http.MaxBytesReader`) has no test that fails with only that cap removed | For plain bodies, connect's own read limit already returns RESOURCE_EXHAUSTED. The wire cap is kept as defense in depth because it is what bounds how much a gzip body gets inflated. Next time, `checks.md` mutation notes should name each guard removed separately. |
| SEC-adjacent (combined) | minor | connect still decompresses the whole of an over-limit gzip body (streamed, not buffered) to report its size, so the `handler.go:58-61` comment overstates "decode" | Memory is bounded; the CPU cost is about 4 MiB of inflate at most, capped by the 4 KiB wire limit. Change the wording to "buffer" when this code is next touched. |
| ARCH-1 (combined) | minor | ADR 0034:66 and `design.md:294/603` describe the cap as body-only (`MaxBytesReader`) | The ADR is not wrong, only incomplete. Adding "compressed or decoded, via a Pair handler with its own read limit" fits the learn phase or the next edit of the ADR. |
| UX-1 (ux) | minor | The unknown-command error doesn't point to `--help` | Polish only. Add `; run "dayplan-sync --help" for the commands` when the CLI is next touched (it pairs with round 1's deferred UX-2). |

The round-1 deferrals (PRAC-1, PRAC-2, API-adjacent, SEC-adjacent, TEST-2, API-2, UX-2, UX-3) still stand.

## Rejected
| ID | Reason |
|---|---|
| none | |

## Learnings candidates
- **Capping an unauthenticated Connect procedure** (merged from round 1 and confirmed this round by the combined, API and security reviewers):
  - Build a second handler from the same implementation with its own `connect.WithReadMaxBytes`.
  - Route only that procedure's exact path to it, in the auth wrapper.
  - Keep an `http.MaxBytesReader` wire cap too: connect inflates an over-limit gzip body to the end to report its size, so the wire cap is what bounds CPU.
  - List RESOURCE_EXHAUSTED in the procedure's `Errors:` line.
  - Test plain and gzip bodies on both sides of the cap.
  - Stacks: go, protobuf. Applies to: design, build, review.
- **Hand-rolled `flag` CLIs with subcommands** (from round 1, confirmed by the fix): give them a custom `fs.Usage` with a synopsis per command. `run` returns `flag.ErrHelp` and only `main` turns it into exit 0. Unknown-command errors point to `--help`. Stacks: go. Applies to: design, build.
- **Mutation notes in `checks.md`** name each guard removed separately ("fails without cap A; fails without cap B"). That way a redundant guard isn't recorded as tested. Applies to: build, review.
- **Brain is stale** (carried from round 1): `.factory/conventions.md` and `architecture.md` still say generated API code is imported only by connectapi and main. Update this in the learn phase, along with the ADR 0034:66 wording.
