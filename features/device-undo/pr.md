## Summary

Undo history stays on each device, but changes from other devices now merge into the same state. Undo and redo steps hold whole old and new values. Undoing a step whose entities another device changed would overwrite that device's edit everywhere, without telling anyone. This change makes undo per device, as ADR 0029 decided: when a remote batch changes an entity, the steps that touch it are dropped.

**How:**
- `ApplyRemote` calls `histories.drop(RemoteResult.Changed)` under the merge lock. Every client's undo and redo steps that hold a changed task, link pair, series or reminder are dropped, matched by kind. Then, until nothing else matches, so are the steps that share an entity with a dropped one. A history that lost steps is sealed, so the next edit can't merge into what's left.
- A remote write that loses the merge drops nothing. So does a task that moves only because invariants were re-applied.
- The UI's undo mirror drops the same steps when a `sync:<replica>` change event arrives. That includes the redo stacks that commands still in flight saved to restore, so Cmd+Z never briefly shows a step the core no longer has.
- ADR 0013 is amended with the rule. The `origin_client_id` proto comment documents the `sync:<replica>` origin (comment only, `buf breaking` clean).

## Review

1 review round; 4 findings raised, 0 fixed, 4 deferred, 0 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (spec, architecture, consistency, practices, tests) | Opus 5.5 | 1 | The core drop (`step.refs`, `history.drop`, `histories.drop`, the `ApplyRemote` call), that its IDs match the merge's `Changed`, the UI mirror's in-flight paths, and all 13 ACs against their tests | 0 / 3 / 0 |
| API | Opus 5.5 | 1 | The `origin_client_id` comment, the regenerated Go/TS/OpenAPI, and `buf` format, lint and breaking | 0 / 1 / 0 |

### Approver verdict: **DONE** (round 1, Opus 5.5)

> There are no blocking or major findings. The core drop, the UI mirror and all 13 ACs check out against the code and tests. The only failures are three `@perf` e2e specs, which also fail under load on the base UI and are excluded in CI.

<details><summary>Deferred items (4)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | When the UI mirror drops more than the core, the next Cmd+Z predicts an older step | Allowed by design. Fixing it needs more data on the change event, or a mirror resync. It's brief and clears at the next local step. |
| minor | `docs/architecture.md` Undo bullet doesn't mention the remote drop | ADRs 0013 and 0029 state the rule; a one-line doc update can go with the next architecture change |
| minor | No vitest for a sync event arriving while the snapshot loads | The path is a single call before buffering; other tests cover dropping regardless of revision |
| minor | The `origin_client_id` doc doesn't say the `sync:` prefix isn't reserved | Reserving the prefix in client ID validation is a follow-up; the comment can say so then |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/673f283decbdc1f795c693a735c0855ef93e7685/test/acceptance/device-undo/drop_test.go#L30) | A remote change to a task drops the undo step holding it; Undo reverts the previous unrelated step, then does nothing |
| [AC-2](https://github.com/nacx/dayplan/blob/673f283decbdc1f795c693a735c0855ef93e7685/test/acceptance/device-undo/drop_test.go#L51) | A remote change drops redo steps too |
| [AC-3](https://github.com/nacx/dayplan/blob/673f283decbdc1f795c693a735c0855ef93e7685/test/acceptance/device-undo/drop_test.go#L68) | Steps for tasks the remote batch didn't change undo and redo as before |
| [AC-4](https://github.com/nacx/dayplan/blob/673f283decbdc1f795c693a735c0855ef93e7685/test/acceptance/device-undo/drop_test.go#L96) | Steps sharing a task with a dropped step are dropped too, and unrelated ones are kept |
| [AC-5](https://github.com/nacx/dayplan/blob/673f283decbdc1f795c693a735c0855ef93e7685/test/acceptance/device-undo/drop_test.go#L131) | A remote write that loses the merge drops nothing |
| [AC-6](https://github.com/nacx/dayplan/blob/673f283decbdc1f795c693a735c0855ef93e7685/test/acceptance/device-undo/drop_test.go#L161) | A winning remote write with the same value still drops the step |
| [AC-7](https://github.com/nacx/dayplan/blob/673f283decbdc1f795c693a735c0855ef93e7685/test/acceptance/device-undo/drop_test.go#L182) | A task that changes only because a link cycle is resolved on read keeps its undo step |
| [AC-8](https://github.com/nacx/dayplan/blob/673f283decbdc1f795c693a735c0855ef93e7685/test/acceptance/device-undo/kinds_test.go#L30) | Tasks, link pairs, series and reminders match by kind; a reminder change keeps task-only steps |
| [AC-9](https://github.com/nacx/dayplan/blob/673f283decbdc1f795c693a735c0855ef93e7685/test/acceptance/device-undo/drop_test.go#L210) | Every client's history on the device is checked |
| [AC-10](https://github.com/nacx/dayplan/blob/673f283decbdc1f795c693a735c0855ef93e7685/test/acceptance/device-undo/drop_test.go#L233) | An edit session after a drop starts a new step, so Undo reverts only to the remote value |
| [AC-11](https://github.com/nacx/dayplan/blob/673f283decbdc1f795c693a735c0855ef93e7685/test/acceptance/device-undo/drop_test.go#L254) | Remote writes never become undo steps |
| [AC-12](https://github.com/nacx/dayplan/blob/673f283decbdc1f795c693a735c0855ef93e7685/ui/src/lib/stores/tasks.test.ts#L1196) | The UI undo mirror drops what a sync change event lists, including from in-flight saved redo stacks (vitest) |
| AC-13 | The existing unit, acceptance and e2e suites pass (`@perf` specs excluded, as in CI) |

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
