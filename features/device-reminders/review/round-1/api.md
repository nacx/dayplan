## Reviewer: API
## Scope checked
I reviewed the `api/dayplan/v1/planner.proto` diff: the new `WatchNextReminder` RPC and its request and response messages, the rewritten `WatchReminders` doc and the `Task.remind_at` doc. I also checked the regenerated OpenAPI and TS output, and the `connectapi.Server.WatchNextReminder` handler together with `core.Service.WatchNextReminder`/`notifyNext` (`internal/core/next.go`). I compared all of it with the project's exemplar latest-value stream, `WatchPendingCount` (`planner.proto:271-277`, `1178-1184`). Commands I ran read-only in `api/`: `buf format -d --exit-code` exited 0, `buf lint` exited 0, and `buf breaking --against '../.git#ref=0001521e…,subdir=api'` exited 0. Nothing in the change is breaking.

I traced one request end to end. The acceptance harness (`test/acceptance/harness/helpers.go:745`) calls the Connect client, which reaches the handler at `server.go:424`. The handler calls the core, whose channel is primed under `mu`. When there is no reminder the zero time maps to a nil `remind_at` through `timeToProto` (`convert.go:58`). Changes reach watchers through `notifyNext` in `apply` (`planner.go:1063`), which also covers consumption because `fireDue` goes through `apply`, and through the remote merge (`remote.go:120`). The stream stops on cancel and the core closes the channel on cancel too. The contract matches the exemplar's shape:
- request and response messages of its own
- no HTTP binding, like the other streams
- "slow reader gets the latest value" semantics with a buffer-1 drain
- a doc comment on every element

The request has no fields, so there is no untrusted input to validate. The authz surface is the same as the existing local planner streams.

## Findings
### API-1 [minor] The WatchReminders doc says other devices "never show" a consumed reminder, which is not always true
- Where: `api/dayplan/v1/planner.proto:374-375` (the same text is in the generated OpenAPI and TS docs)
- Rule: protobuf stack Design checklist, "Every message, field, RPC … has a doc comment (it becomes the API reference)". The doc must be accurate. Also `settled.md` [spec]: dual display is accepted (ADR 0031), and fresh reminders are never held.
- Evidence: the comment says consumption is "a synced write, so other devices learn it and never show it". Fresh reminders are never held (the same comment, and `fireDue` at `reminders.go:210`). So two paired devices that are both watching when a reminder comes due will each consume and show it before either sync lands. This is the dual display the settled decisions accept. Only a device that finds the reminder late after a sync is guaranteed not to show it.
- Fix: replace "never show it" with something like "a device that hasn't shown it yet doesn't, once it has synced", or say that two devices delivering at the same moment may both show it (ADR 0031).

### API-2 [minor] Ambiguous wording for when the hold is released
- Where: `api/dayplan/v1/planner.proto:378-379`
- Rule: doc-comment clarity (protobuf stack Design checklist).
- Evidence: "held until a sync attempt that started after it finishes, or 10 seconds pass" can be read as "an attempt that started after the reminder finishes". The meaning is "an attempt, started after the reminder was held, finishes" (settled AC-11, `heldReminder.done` at `reminders.go:263-268`).
- Fix: "held until a sync attempt started after the hold finishes, or 10 seconds pass."

## Learnings candidates
- none
