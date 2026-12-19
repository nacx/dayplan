# Review summary: apply-remote

Mode: **lean** (combined reviewer + risk-triggered specialists; security added in r2). 3 rounds.

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected | Verdict |
|---|---|---|---|---|---|---|---|---|
| 1 | combined, security, ux | 0 | 1 (SEC-1/PRAC-1 stamp overflow) | 6 | FX-1 (+ SEC-2 names, CONS-1 by the way) | 6 | 0 | FIX |
| 2 | combined, ux, security (added) | 1 (SEC-1 stamp at the bound) | 0 | 0 | FX-1 reopened → one ValidStamp rule, refuse invalid local stamps (user decision) | 5 carried | 0 | FIX |
| 3 | combined, security, ux | 0 | 0 | 2 | — | 7 | 0 | DONE |

## Deferred
- r3 PRAC-1/SEC-1 (minor): a register planted at the stamp limit can fail an unrelated structural command through the global override flush (flush only conflicting overrides, or skip limit-stamped ones; or document the wider worst case).
- r3 PRAC-2 (minor): refusal wording ("past year 9999", "another device") is imprecise.
- r1 TEST-1 (minor): AC-27 runs 12 histories under -race in make test (1,000 verified without race).
- r1 PRAC-2 (minor): the post-commit follow-up flush swallows its store error.
- r1 TEST-2 (minor): merge rollback test doesn't fail the last statement via a trigger.
- r1 SEC-2 part (minor): batch size unbounded (transport, feature 5+).
- r1 SEC-3 (minor): decoder errors quote structural field content (no logger until feature 5).

## Final checks (a92e2d0)
`make check` 0 · `make lint` 0 · `make test` 0 (incl. acceptance AC-1..AC-28, AC-27 12 histories) · `make test-e2e` 0 (401 passed; one load flake in r2's run, links.spec.ts:227, passed alone and 10× repeated) · AC-27 1,000 histories without race 0.
