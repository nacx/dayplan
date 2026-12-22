## Reviewer: api
## Scope checked
Round 2 diff 5cade95..175b2e4, API side only. The only contract change is the `DropTaskRequest.task_id` doc comment in /Users/nacx/src/git-worktrees/dayplan-android-calendar/api/dayplan/v1/planner.proto:1358. I also checked that it was regenerated into the OpenAPI yaml, the Go file, the TS file and the Java files under android/app/gen. This closes round-1 API-1, which was deferred as minor.

Commands, run read-only in `api/`:
- `buf format -d`: exit 0, no diff.
- `buf lint`: exit 0.
- `buf breaking --against '.git#ref=5cade95,subdir=api'`: exit 0.

checks.md also records `make breaking BREAKING_BASE=origin/mobile` passing.

## Findings
None.
- The new comment matches how the DropTask handler now behaves: a task not shown in the view of day is an open task dragged from another day's view.
- It is a comment-only change, so there is no wire or compatibility effect.
- The OpenAPI output puts a leading space at the start of the continuation line (" open task …"). Other multi-line descriptions in the same file, such as lines 120–139, show the same thing. It comes from the generator and is not part of this change.

## Learnings candidates
- none
