## Reviewer: security
## Scope checked
I read the diff for acc27ee6..e40ef31, focusing on the non-test files: internal/domain/occurrence.go, internal/core/{series,planner,tree,undo,core}.go and internal/store/sqlite/store.go. I also read the design's security considerations section, settled.md, and the AddTask/apply code where clients supply IDs. I ran only read-only git and grep commands.

Trust boundaries the diff touches:
- **Who supplies IDs:** local API clients (the UI) supply task IDs on add (ADR 0014). Sync replicas will later supply them too, and those are paired devices owned by the same user.
- **What the change does with them:** it derives generated occurrence IDs deterministically, and it lets a generated occurrence take back a soft-deleted row.

## Findings
None.

- **Derived IDs are predictable.** A client that knows the series and occurrence IDs can compute the next derived ID. If a client takes that ID first with a live task, `occurrenceID` falls back to a random ID and never touches the live task (/Users/nacx/src/git-worktrees/dayplan-occurrence-ids/internal/core/series.go, occurrenceID). If the client takes the ID and then deletes the task, generation brings that row back. It overwrites the content with a fresh copy and keeps only the row's created_at (`generated`). The client could already create and edit tasks, so it gains nothing. The app has one user and no per-object authorization that this could get around.
- **Reviving is limited to generation.** Reviving happens only for IDs in `st.revive`, which only `generate` fills. AddTask still goes through Insert, so a client still gets ALREADY_EXISTS when it reuses a soft-deleted ID (planner.go, apply). That keeps the ADR 0014 guarantee.
- **SHA-1 is not used for security.** It serves only as the RFC 9562 UUIDv5 hash, an ID derivation, and the nolint comment explains this. The IDs are not secrets and nothing authenticates with them.
- **SQL and dependencies.** `LoadDeleted` runs a constant query with no interpolated input. The change adds no new dependencies: only `crypto/sha1` and `encoding/hex` from the standard library.
- **Errors.** The new error messages only wrap store errors. They add no new internal detail at the API boundary.

## Learnings candidates
- none
