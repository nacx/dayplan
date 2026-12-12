## Reviewer: API
## Scope checked
Round 2, fix range 05b6a01..HEAD (f4a5114). I read the proto diff (the SearchLinkCandidates RPC and `query` docs, plus the ADR 0017→0018 renumber), the regenerated Go, TS and OpenAPI files, the `canonicalUUID` guard added to `core.SearchLinkCandidates` (`/Users/nacx/src/git-worktrees/dayplan-dependencies/internal/core/planner.go:441`) and its tests, and the apphttp cancelled-call logging (`/Users/nacx/src/git-worktrees/dayplan-dependencies/internal/adapter/apphttp/apphttp.go:91`). I checked the round-1 API findings against the round-1 verdict.

Commands, all read-only, run from `api/` with the project's `go tool -modfile=../tools/go.mod buf`:
- `buf lint`: exit 0.
- `buf format --diff --exit-code`: exit 0.
- `buf breaking --against '../.git#ref=b449b40,subdir=api'` (main): exit 0.
- `buf breaking --against '../.git#ref=05b6a01,subdir=api'`: exit 0.

I also ran an awk check for lines over 100 columns in `planner.proto`.

Round-1 status:
- **API-3 (FX-6):** fixed. The `query` field comment and the RPC comment now say the query is trimmed and a blank query lists `day`, and the generated code matches.
- **API-2:** deferred in the verdict.
- **API-1:** rejected in the verdict.

The new UUID guard makes a non-canonical `task_id` return INVALID_ARGUMENT, as the RPC docs promise. That matches `validPair` in LinkTasks and UnlinkTasks. The 499 handling changes only logging, not the wire contract.

## Findings
### API-1 [minor] SearchLinkCandidates RPC doc comment rewrapped to 150 columns
- Where: `/Users/nacx/src/git-worktrees/dayplan-dependencies/api/dayplan/v1/planner.proto:197`
- Rule: conventions.md, API / Protobuf, "Comment width" (confirmed in the drag-reorder learn, 2026-12-02): wrap doc comments at about 100 columns. `buf format` does not reflow comments, so nothing else catches this.
- Evidence: the FX-6 edit left line 197 at 150 columns: `// query returns the given day's tasks, carried-over ones included, in list order. Returns at most 20 tasks; it is a bounded type-ahead, not a list.` Every other comment line in the file is under 100. The other long lines (372, 382, 654) are CEL expression strings, not comments, and come from earlier commits. The same long line now also appears in the generated `planner.connect.go`, `planner_pb.ts` and the OpenAPI description. Also minor: the docs say "spaces", but the core uses `strings.TrimSpace`, which also trims tabs and newlines. "whitespace" would be more exact.
- Fix: rewrap lines 196-198 at about 100 columns (for example, break before "Returns at most 20 tasks"). Optionally say "whitespace" instead of "spaces". Then run `make gen` again.

## Learnings candidates
- none. The comment-width rule already exists. This shows it is easy to break when a reviewer-requested doc edit is made, but the rule itself is correct.
