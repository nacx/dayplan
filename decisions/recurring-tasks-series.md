# Recurring series (feature recurring-tasks, design gate 2026-12-05)
Committed ADR: `docs/adr/0022-recurring-series.md`, written during the build (number re-checked then).

- A `series` entity (rule, anchor, open-occurrence pointer) in its own table; tasks carry `series_id`,
  kept after a stop (a task repeats while its series row exists). Rows kept/removed like links (ADR 0018).
- Generation is part of the CompleteTask/DeleteTask intent (never in `apply`, never on day arrival): one
  next occurrence on the first cadence day after both today and the occurrence's day, copying title,
  notes, priority, subtasks (reopened) and outgoing links. Undo/redo replay, never generate.
- API: `Task.series_id` only; `Series {id, recurrence, anchor}` travels as `series[]` beside tasks in
  the snapshot, every task-carrying response (not link candidates), Undo/Redo and WatchChanges;
  `removed_series_ids[]` on stop. Rule changes and stops are constant-size.
- No task of an active series can become a subtask (NestTask, MoveTask with a parent, undo/redo).
- `api/buf.yaml` breaking: FILE + FIELD_NO_DELETE_UNLESS_{NUMBER,NAME}_RESERVED, except FIELD_NO_DELETE
  (a deleted field must be reserved by number and name). Snooze removed (field 9 reserved).
