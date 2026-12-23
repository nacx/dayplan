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

# 11. Intent RPCs, paginated reads, optimistic UI

**Status:** accepted (2026-12-01), refined by [0014](0014-optimistic-overlay-client-ids.md); amended by
[0034](0034-sync-worker.md): its `client_id` and page-token rules govern `PlannerService`;
`SyncService` identifies devices by token and pages with a seq cursor; amended by
[0039](0039-android-day-views-and-zone.md): a latest-value view stream is bounded by its shape and a
cap with an `omitted` count instead of pages, and a failed view preference (collapse) reverts silently;
amended by [0046](0046-task-search.md): phone search results page with an explicit "Show more" row
and a `total_count`

**Context.** The core is command-based: one undoable command per user intent (ADR 0005). The UI
must never wait (tenet 9) and never make the user click through pages (tenet 3). Lists of tasks
will grow over time, and future consumers (phone, web) may fetch over slower links.

**Decision.**
- **Intent RPCs.** Mutations are one RPC per user intent (`AddTask`, `CompleteTask`,
  `DeleteTask`, `MoveTask`, `Undo`…), mapping 1:1 to core commands and undo entries. Plain edits
  of free-text fields may share one `UpdateTask` with a `FieldMask`. Every mutating request
  carries `client_id`.
- **Paginated reads from day zero.** List-like RPCs take `page_size` (with a server-enforced
  max) and an opaque `page_token`, and return `next_page_token`. Date-range reads are also
  bounded server-side.
- **Eager loading, never page buttons.** The UI loads the first page at startup and prefetches
  the next page or range ahead of the user as they scroll or navigate, so content is already
  there when it is needed. There are no page controls and no visible loading states.
- **Optimistic UI.** Every UI mutation is applied locally first, then sent, reconciled with the
  response and `WatchChanges`, and rolled back with a quiet inline notice on failure.

**Consequences.** `GetSnapshot` predates the pagination rule and must be brought in line by the
first feature that touches it. `TaskStore.add` currently awaits the server and must become
optimistic. The UI needs a small prefetch helper shared by the list and calendar views.
