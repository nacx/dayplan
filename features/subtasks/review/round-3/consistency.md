## Reviewer: consistency & duplication
## Scope checked
I read the round-3 diff (8e71318..HEAD) in full: 7 files, covering doc comments, one comment in `planner.go`, and test-table changes in `planner_test.go`. The diff adds no new functions, types, helpers or modules. I did not search the wider codebase for duplicates, and I did not open `conventions.md` or `settled.md`.
## Findings
No findings.

- **Generated files:** the doc text in the proto, `planner.connect.go`, the OpenAPI yaml and `planner_pb.ts` is identical across all four. The generated files match the proto, as the generated-code convention expects.
- **Test change:** the `want error` column added to `TestAddSubtaskRetry` extends the existing table-driven pattern, and the new rows follow the same `between` helper style. The new `TestAddSubtaskFails` row uses the existing `mvA` fixture and the same row shape as its neighbours.
- **Comment wording:** the `core.go`, `planner.go` and proto comments say the same thing (live ID gives conflict first, deleted ID gives the parent checks first). They use the same `ErrConflict`/`ErrPrecondition`/`ErrNotFound` to `ALREADY_EXISTS`/`FAILED_PRECONDITION`/`NOT_FOUND` mapping as the neighbouring doc comments.
## Learnings candidates
- none
