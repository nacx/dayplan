# Review summary: occurrence-ids
Mode: lean (max 5 rounds) · Rounds: 1 · Final verdict: DONE (round 1, at e40ef31)

## Round 1
| Reviewer | Blocking | Major | Minor | Fixed | Deferred | Rejected |
|----------|---------:|------:|------:|------:|---------:|---------:|
| combined | 0 | 0 | 1 | 0 | 1 (PRAC-1) | 0 |
| security | 0 | 0 | 0 | – | – | – |
| ux | 0 | 0 | 0 | – | – | – |

## Deferred
- **PRAC-1 [minor]**: a revived occurrence's stored Blocks links (made by another client between generation and the undo) can make generation fail with a cycle error. Deferred to feature 3 (ApplyRemote / normalization); recorded in design.md Risks.

## Final checks (e40ef31)
`make lint` 0 · `make test` 0 (incl. acceptance AC-1..AC-12) · `make test-e2e` 0 (401 passed)
