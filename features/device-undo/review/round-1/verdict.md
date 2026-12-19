# Round 1 verdict: DONE
There are no blocking or major findings, so nothing needs fixing and there is nothing to ask. I checked the core drop, the UI mirror and all 13 ACs against the code and tests.

The only failures in `checks.md` are three `@perf` e2e specs. They don't count as regressions:
- The base UI fails two of them the same way.
- `settled.md` records the judgement.
- CI runs e2e without `@perf`.
- The diff doesn't touch rendering or reorder paths.

Lint, the unit tests, vitest, the acceptance tests and `make check` all pass. All four findings are minor, and I defer them.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1 | minor | When the UI mirror drops more than the core, the next Cmd+Z predicts an older step | `settled.md` allows the mirror to drop more than the core. Fixing this needs event data the API doesn't carry (which kind of entity changed), or a mirror resync. The visible error is brief and goes away at the next local step. It belongs in a follow-up. |
| ARCH-1 | minor | `docs/architecture.md` Undo bullet doesn't mention the remote drop | Verified. ADRs 0013 and 0029 already state the rule. A one-line doc update can go with the next change that touches architecture.md. |
| TEST-1 | minor | No vitest for a sync event arriving while the snapshot loads | The code path is a single call placed before the buffer push, so it is simple. Other AC-12 tests cover dropping regardless of revision. |
| API-1 | minor | The `origin_client_id` doc comment doesn't say `sync:` is a convention, not a reserved prefix | Verified: `validClient` accepts any client ID from 1 to 64 characters, so a local client can use the prefix. The design accepted this (the core's answer wins), and reserving the prefix is already a design follow-up (ARCH-4). Documenting it means a regen of the generated files; that can wait until the prefix is reserved. |

## Rejected
None.

## Learnings candidates
- **A mirror allowed to diverge predicts the wrong step, not no step.** An optimistic client mirror that may drop more steps than the authority falls back to the next older step. The user then sees a wrong-step flash and the stacks stay misaligned until a new step clears redo. A spec that lets a mirror diverge should say what the user sees on their next action. (Source: PRAC-1. Applies to spec, design, review.)
- **Document client-branchable output formats, and say whether they're reserved on input.** When clients branch on a format convention in an output field (here the `sync:` origin prefix), the proto doc comment should state the convention and whether the server reserves it on input. (Source: API-1. Belongs in conventions under API/protobuf.)
