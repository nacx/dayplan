<!--
  Copyright 2026 Ignasi Barrera

  Licensed under the Apache License, Version 2.0 (the "License");
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
-->

# 14. Optimistic overlay with client-chosen IDs

**Status:** accepted (2026-12-01), refines [0011](0011-api-pagination-and-intent-rpcs.md); amended
by [0039](0039-android-day-views-and-zone.md): a view stream (`WatchDay`) is bounded by shape and a
cap, not pages, and the Android overlay holds only pending writes over core views

**Context.** ADR 0011 requires every UI mutation to be optimistic: applied locally first, then
reconciled with the server or rolled back. A user can act on a task again (edit, complete, delete,
undo) before the server has answered the first change, and changes from other clients keep
arriving through `WatchChanges` meanwhile. ADR 0011 also asks for date-range reads to be bounded.

**Decision.**
- **Base plus pending overlay.** The UI's `TaskStore` keeps the server-confirmed tasks (the base)
  and an ordered list of pending operations. The view is the base with the pending operations
  applied, so a server event never overwrites an edit still in flight.
- **Serial send queue.** Pending operations are sent one at a time, in order. Each response goes
  into the base and drops its operation; a failure drops it, reapplies the later ones and shows a
  quiet notice.
- **Client-chosen IDs.** `AddTask` takes an optional client-chosen UUID (`task_id`), so later
  operations can name the task before the add is confirmed. The store enforces uniqueness through
  `Mutation.Insert`, including against soft-deleted rows: a reused ID is `ALREADY_EXISTS`, and a
  retry with a used ID is not idempotent. Server-generated UUIDv7 IDs stay the default.
- **Revisions on responses.** Mutation responses carry the revision after the change. An unchanged
  revision means the command changed nothing and recorded no undo step.
- **Paging bounds reads.** `GetSnapshot` is paginated (default 500, max 1000 per page). Paging
  bounds every response, which is what ADR 0011's date-range bound protects, so no separate
  maximum range is added.

**Consequences.** The UI never waits on the server and its op log needs no ID rewriting. The
overlay is the most intricate part of the UI, so it is covered by store tests with a fake
transport. Clients page through a snapshot and then replay the events newer than its first page.
