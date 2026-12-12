## Reviewer: security
## Scope checked
I reviewed the diff 5d6fa8e..HEAD in /Users/nacx/src/git-worktrees/dayplan-priority-filter. I read the new `priority` field on AddTaskRequest (api/dayplan/v1/planner.proto) and how it reaches the server and core (internal/adapter/connectapi/server.go, convert.go `priorityFromProto`, internal/core/planner.go, domain `Priority.Valid`). I also read the UI changes (App.svelte key handling, actions.ts, the priority-filter store) and grepped the UI diff for `{@html}`, `innerHTML`, `eval`, `localStorage`, `fetch` and `href`. I checked the Security sections of the go, protobuf and typescript stack packs, and settled.md. I did not run anything; the review is from the source only.

## Findings
None.

Trust boundaries touched:
- **New `priority` field.** The UI is the only caller of this local API. The field is checked in three places:
  - protovalidate `enum.defined_only` in the proto;
  - `priorityFromProto` in internal/adapter/connectapi/convert.go:82, which rejects any value not in the map with ErrInvalid and maps it to INVALID_ARGUMENT;
  - `Priority.Valid()` in core (internal/core/planner.go:191), which also rejects negative and out-of-range values. Tests cover this (`TestAddTaskInvalidPriority`).
- **Error message.** It echoes only the numeric enum value, so no internals leak.
- **Authorization.** No new object IDs are taken from the request. The add still goes through the existing AddTask ID and parent validation.
- **UI.** The digit-key lookup uses `Object.hasOwn(PRIORITY_KEYS, e.key)`, so keys like `__proto__` or `constructor` cannot reach `prio.toggle`. No HTML is injected, no URLs are handled, and nothing is stored: the filter is in memory only, as settled.
- **Dependencies.** No go.mod, tools/go.mod or package.json changes in the range.

## Learnings candidates
- none
