# Review summary: blocker-reason

## Round 1 (diff 2a69f65...0adf7fb): DONE
Reviewers: architecture, consistency, practices, security, test, spec, api, ux, ui.

| Reviewer | Blocking | Major | Minor | Outcome |
|---|---|---|---|---|
| architecture | 0 | 0 | 1 (ARCH-1) | deferred |
| consistency | 0 | 0 | 1 (CONS-1) | deferred |
| practices | 0 | 0 | 2 (PRAC-1, PRAC-2) | deferred |
| security | 0 | 0 | 0 | — |
| test | 0 | 0 | 0 | — |
| spec | 0 | 0 | 1 (SPEC-1) | rejected (settled: the note click is part of the approved design) |
| api | 0 | 0 | 0 | — |
| ux | 0 | 0 | 2 (UX-1, UX-2) | deferred |
| ui | 0 | 0 | 2 (UI-1, UI-2) | deferred |

Fixed: none. Deferred: 8. Rejected: 1.

## Deferred items
- ARCH-1: the `core.Planner` port doc comments (core.go:55-72) still describe the old reopen/status rules. The proto docs are correct.
- PRAC-1: pasting U+2028/U+2029/U+0085/\v/\f into a note input rolls back with an error toast. Normalise them in the store intents.
- PRAC-2: raw U+2028/U+2029 bytes in test literals (validate_test.go:69-70, note_test.go:158-159). Use escapes.
- CONS-1: phase short names are duplicated across two acceptance packages. Move them to the harness if a third needs them.
- UI-1: the expanded status line draws the To do/In progress SVGs inline. Possibly move them into StatusGlyph.
- UI-2: hard-coded px padding and radius in the new styles.
- UX-1: the full note isn't reachable by keyboard focus on the tag (existing tabindex=-1 pattern). Check with VoiceOver.
- UX-2: the picker footer hints don't change while the note line has focus.

## Final checks (0adf7fb)
make check, lint, test, build and breaking: pass. make test-e2e: 351 passed, 2 reorder-perf @perf flakes, which pass re-run alone (a known learning).
