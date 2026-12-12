## Reviewer: architecture
## Scope checked
I reviewed the diff a297123..HEAD (c00cde2) against architecture.md, conventions.md, abstractions.md, settled.md, design.md, implementation-notes.md and ADRs 0005, 0011, 0013–0015. I read these files in full: internal/core/{core,planner,undo,page}.go, internal/adapter/connectapi/{server,convert}.go, the store and domain diffs, test/e2e/server/server.go, the UI import graph (App, TaskList, TaskRow, tasks.svelte.ts, rank.ts, today.svelte.ts), the acceptance test imports, and the depguard rules in .golangci.yml. I ran grep and git diff only. I re-ran no builds or tests; I relied on checks.md, where every gate exits 0.

What holds:
- **Dependency rules:** domain imports only `time`. Core imports only domain and uuid. The store imports core and domain. The adapter talks only to `core.Planner`.
- **Test-only wiring:** sqlite, core and connectapi are wired only in `test/e2e/server`, which the design allows (ADR 0010). Acceptance tests use only the generated client and `harness`.
- **UI boundary:** the UI reaches the backend only through `client.ts`. Wails is used only for `Window.Show` and the drag CSS.
- **Plain types:** no proto or SQL types cross a layer. The FieldMask becomes `*string` in `convert.go`.
- **Write path and undo:** there is one write path, `Service.apply`: persist, then update memory, then record the undo step, then publish. Undo and redo are built from before/after steps as ADR 0013 describes. The history is LRU-bounded (64 clients × 100 steps).
- **Paging:** the keyset paging reads memory only (ADR 0009 and 0011). ADR 0014 records that paging satisfies ADR 0011's range bound.
- **Interfaces:** no new interfaces. `faultStore` and `testClock` implement the existing `Store`/`Clock` seams.
- **Errors:** sentinels are mapped in one place, `toConnectError`.
- **Docs:** the status lines of ADR 0005 and 0011 and `docs/architecture.md` are updated.
- **Deviations from design.md:** all are listed in implementation-notes.md and hold up. They are: Insert derived inside `apply`; `histories` struct instead of a bare map; `forDay(day, keep)`; TaskRow `onedit`/`oncommit(title, next)`; `add(title, day?, after?)`; the `after_task_id` slice; and the `rank.ts` prediction port.

## Findings
### ARCH-1 [minor] AddTask contract docs still say "at the end of its day's list" after `After`/`after_task_id` was added
- Where: `internal/core/core.go:42`, `api/dayplan/v1/planner.proto:46`
- Rule: conventions.md, API / Protobuf "Docs (required)": comments state meaning and defaults. Also the Planner interface is the core's documented contract (abstractions.md `core.Planner`).
- Evidence: Both the `Planner.AddTask` method comment and the `rpc AddTask` comment say the task is created "at the end of its day's list". Since slice 7b, `AddTask.After` / `AddTaskRequest.after_task_id` place it right after a given task, or first in its day when that task is carried over. The field-level comments (`core.go` `AddTask.After`, the proto `after_task_id` field) are correct, so only the method- and RPC-level summaries contradict them. The generated OpenAPI and TS client inherit the stale RPC description.
- Fix: Reword both to "AddTask creates a task on its day: right after after_task_id when given, otherwise at the end of the day's list." Then run `make gen` and commit the regenerated code.

No blocking or major findings.

## Learnings candidates
- abstractions.md is stale after this feature and should be updated in the learn phase:
  - **New core pieces:** `Service.apply`, `Service.get`, `newRank`/`nextRank`, `validTitle`/`validClient`, `step`/`history`/`histories` (`internal/core/undo.go`) and the `page.go` cursor.
  - **Sentinels:** `ErrNotFound`/`ErrConflict`.
  - **New mappers:** `Mutation.Insert` and `updateFromProto`/`idsToProto`.
  - **Moved harness:** `harness.NewClient`/`harness.Now`/`harness.Today` replace the `newClient(t)` at `harness_test.go:40`, which no longer exists.
  - **New UI pieces:** `TaskRow`, `Notice`, `prefs.ts`, `keys.ts` (`isTextField`), `today.svelte.ts` (`Today`) and `rank.ts` (`rankBetween`).
  - **E2E:** the fixtures (`setNow`/`setDelay`/`failNextWrites`/`addTasks`) and `faultStore`/`testClock`.
- architecture.md (brain), Runtime model, still says "Undo (ADR 0005, not built yet)". It should point to ADR 0013 and `Service.apply`. Extension recipe step 4 should say "build a `change(...)` step and call `s.apply(ctx, client, step, true)`" instead of "Store.Apply, mutate memory, publish, register an undo entry".
- New rule worth promoting: the UI holds prediction-only mirrors of three core rules. They are `inDay` (mirrors `domain.Task.InRange`), `rankBetween` (`domain.RankBetween`) and `UndoMirror` (`core.history.push`). Any change to those Go rules must update the TS mirror and its cross-checked tests (`rank.test.ts`, the store tests) in the same change. The core's answer stays authoritative.
