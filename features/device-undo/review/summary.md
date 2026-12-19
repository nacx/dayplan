# Review summary: device-undo
Mode: lean (max 5 rounds) · Rounds: 1 · Final verdict: DONE

## Round 1 (range e775f16..673f283)
| Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected |
|---|---|---|---|---|---|---|
| combined, api | 0 | 0 | 4 | 0 | 4 | 0 |

## Deferred
| ID | Title | Follow-up |
|---|---|---|
| PRAC-1 | The UI mirror dropping more than the core predicts an older step on the next Cmd+Z | Event could carry dropped refs, or the mirror could resync after a mismatched answer |
| ARCH-1 | `docs/architecture.md` Undo bullet doesn't mention the remote drop | One line pointing to ADR 0013's amendment |
| TEST-1 | No vitest for a sync event arriving while the snapshot loads | Gate page 1, push a sync event, assert the step is gone |
| API-1 | The `origin_client_id` doc doesn't say `sync:` isn't reserved | Reserve the prefix in `validClient` (design ARCH-4), then document it |

## Final checks (HEAD 673f283)
`make lint` 0 · `make test` 0 (vitest 1113, Go unit + acceptance) · `make check` clean · `make test-e2e` 404 passed, 3 `@perf` load flakes (base fails the same; CI excludes @perf).
