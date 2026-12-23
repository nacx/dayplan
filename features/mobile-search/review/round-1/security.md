## Reviewer: security (SEC)
## Scope checked
I read the context pack, the design.md "Security considerations" section (spec.md has none), settled.md, and the Security sections of the protobuf and go stacks. In range 057fcc8..66ec5d6 I reviewed:
- /Users/nacx/src/git-worktrees/dayplan-mobile-search/api/dayplan/v1/planner.proto (SearchTasks)
- /Users/nacx/src/git-worktrees/dayplan-mobile-search/internal/core/search.go
- /Users/nacx/src/git-worktrees/dayplan-mobile-search/internal/core/core.go
- /Users/nacx/src/git-worktrees/dayplan-mobile-search/internal/adapter/connectapi/server.go and convert.go
- /Users/nacx/src/git-worktrees/dayplan-mobile-search/android/app/src/main/java/dev/nacx/dayplan/core/LastSearch.kt
- SearchModel.kt, SearchResults.kt and SearchOverlay.kt (logging and highlighting)

I also checked where connectapi.NewHandler is mounted (main.go:100, mobile/bridge/bridge.go:176, test harnesses). I only read and grepped source; nothing was run.

Trust boundaries checked:
- **Who can call SearchTasks:** only the local, single-user UI. The handler is served in-process on the Mac and through the bridge on Android, the same as the existing RPCs. It is not added to the hub's sync surface, so the change adds no new principal.
- **Input bounds:** protovalidate limits the query to 1000 characters and the page token to 2048. It also rejects a negative page_size. The core repeats the rune-count check, clamps the page size to 200, and limits the token offset to 0..MaxInt32. An out-of-range offset returns an empty page. A forged token can only pick an offset into the caller's own data. The FNV hash that binds a token to its query is for integrity, not authentication, which fits this threat model. total_count is checked for int32 overflow.
- **Injection:** the Kotlin highlight uses plain indexOf on case-folded strings, with no Regex or HTML. Compose renders text inertly.
- **Secrets and privacy:**
  - The failure log in SearchModel.kt:166 logs only the error code, never the query or task text.
  - LastSearch keeps the query only in memory for the life of the process. It is not saved to disk or SavedState, as stated in settled.md.
  - Responses clear the notes field and send at most a short excerpt.
- **Dependencies:** none added. The Go imports are all standard library, and the generated code comes from the existing toolchain.
- **Considered and dropped:** excerpt() uses a simple scan of up to 100k runes of notes for each of up to 200 hits, while holding s.mu. A slow case needs a query that only the local user types, so I found no attacker-controlled way to trigger it.
- **The "chmod" risk trigger:** no chmod appears in the diff, so it looks like a false positive.

## Findings
No findings.

## Learnings candidates
- none
