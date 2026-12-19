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

# Merge remote group writes (ApplyRemote) and normalize invariants on read: acceptance criteria

Every acceptance criterion of the apply-remote feature and where it is tested. The tests are in
this folder (package `applyremote_test`, each test marked with a `// AC-n: ...` comment). A
"replica" is a `harness.Replica`: the real stack (SQLite store + core + Connect API) on its own
SQLite file, with its own replica ID and settable clock. Commands go through the generated client;
remote writes enter through the core (`Stack.Planner().ApplyRemote`, `harness.Exchange`), and the
outbox, registers and clock are read from the same store (`harness.Outbox`, `harness.Registers`,
`Store().LastStamp`).

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Newer remote write wins | Given task T titled "a" on replica R1, When R1 applies a remote `title` write "b" for T with a higher stamp, Then reads of T show "b" and every other field of T is unchanged. | acceptance |
| AC-2 | Older or duplicate write is ignored | Given T's title stamp S on R1, When R1 applies a `title` write with a stamp ≤ S (older, or the exact write again), Then T keeps its title, the revision is unchanged and no `WatchChanges` event is published. | acceptance |
| AC-3 | Concurrent edits to different groups both survive | Given R1 and R2 share T, When R1 renames T and R2 moves T to another day offline, and each applies the other's outbox, Then both replicas show the new title on the new day. | acceptance |
| AC-4 | Concurrent edits to the same group converge on the newer stamp | Given R1 and R2 share T, When both rename T offline and each applies the other's outbox, Then both show the title with the higher stamp. | acceptance |
| AC-5 | Order and duplication don't matter | Given a fixed set of remote writes, When it is applied to fresh replicas as one batch, as several batches in different orders, and with repeats, Then every replica ends with identical registers and identical `ListTasks` results (ignoring `updated_at`, which is replica-local). | acceptance |
| AC-6 | A remote task materialises | Given R2 created task N (with notes, priority, a reminder), When R1 applies R2's writes for N, Then `ListTasks` on R1 shows N on its day with all its fields, and N's creation time is the one R2 recorded. | acceptance |
| AC-7 | Early writes wait for their entity | Given R1 has none of N, When R1 applies N's `title` and `position` writes without `alive`, Then N is not visible and no event is published. And when N's `alive` write arrives later, N appears with the earlier title and position. Likewise a link to a task R1 doesn't have takes effect once that task is live. | acceptance |
| AC-8 | Remote delete and undelete | Given T on R1, When R1 applies a newer `alive = false` for T, Then T disappears from every read. And when a still older `title` write arrives, T stays deleted. And when a newer `alive = true` arrives, T reappears with the merged values. | acceptance |
| AC-9 | Remote unlink and series stop | Given a blocks link and a series on R1, When R1 applies newer `present = false` writes for them, Then the tasks show no link and the series no longer recurs (completing its open occurrence generates no successor). | acceptance |
| AC-10 | Remote reminder consumption stops delivery | Given a reminder on R1 for an open task, due in the future, When R1 applies a newer reminder write with `present = false`, Then R1 never delivers it, and when a remote reminder with a future instant arrives for another open task, R1 delivers it at that instant. | acceptance |
| AC-11 | Remote writes are not re-sent | Given R1 with an empty outbox, When R1 applies a batch of remote writes, Then R1's outbox is still empty. | acceptance |
| AC-12 | Local writes after a merge stay causal | Given R1 applied a remote write stamped S (within 24 h of R1's clock), When R1 then edits any task, Then the new outbox entry's stamp is greater than S. The same holds after restarting R1. | acceptance |
| AC-13 | A far-future stamp is kept, and the clock is capped | Given replicas R1 and R3 whose wall clocks differ, When both apply a write for T's title stamped 2 years ahead, Then both store it with that exact stamp and show its title. R1's next write to another task is stamped no later than its wall clock + 24 h. R1's next rename of T is stamped above the far-future stamp, and once exchanged both replicas show R1's rename. | acceptance |
| AC-14 | One change event per effective batch | Given a subscriber on `WatchChanges` of R1, When R1 applies a batch that changes T and U, Then the revision goes up by exactly 1 and one event arrives with `origin_client_id = "sync:<source replica>"` listing T and U. | acceptance |
| AC-15 | No command logic and no undo for remote writes | Given R2 completed a parent P (its subtasks completed too) and an occurrence of a series, When R1 applies only P's `status` write and the occurrence's `status` write, Then on R1 P is done, its subtasks are unchanged and no successor occurrence is generated. And a local client's `Undo` on R1 never reverts the remote change. | acceptance |
| AC-16 | Malformed batch is rejected whole | Given R1, When R1 applies a batch where one write is malformed (undecodable value, missing ID, title over the API limit), Then the call fails with an invalid-argument error, and R1's tasks, registers, clock, revision and outbox are unchanged. | acceptance |
| AC-17 | Unknown data is kept and merged | Given R1, When R1 applies writes for an unknown entity kind, an unknown task group, and a schema-version-2 `title` write, Then every read is unchanged, those writes are stored with their stamps and survive a restart, and a newer write to the same unknown group replaces the stored one while an older one is ignored. | acceptance |
| AC-18 | Subtask cycle normalizes the same everywhere | Given A and B are top-level on the same day on R1 and R2, When R1 nests A under B and R2 nests B under A offline, and they exchange outboxes, Then on both replicas the task with the newer `position` stamp shows top-level and the other shows nested under it. The stored parents are unchanged and no outbox entry is written. | acceptance |
| AC-19 | Second level normalizes | Given A, B, C top-level on one day on R1 and R2, When R1 nests A under B and R2 nests B under C, and they exchange, Then on both the newer of the two nestings is ignored (that task shows top-level), and the older holds. | acceptance |
| AC-20 | Parent that isn't live or is on another day is ignored | Given P with subtask C on R1 and R2, When R1 deletes P while R2 adds subtask D under P (or R1 moves P to another day while R2 adds D), and they exchange, Then D shows top-level on its own day on both replicas. | acceptance |
| AC-21 | Blocks-link cycle normalizes | Given A, B, C on R1 and R2, When R1 links A blocks B and B blocks C and R2 links C blocks A offline, and they exchange, Then on both replicas the newest link of the cycle is absent from every read, the rest are present, and blocked states follow the remaining links. (Two tasks can't form a cycle: a link's register is the unordered pair, so "A blocks B" and "B blocks A" written concurrently converge on the newer one, which both replicas show. Amended at build.) | acceptance |
| AC-22 | Rank ties sort by ID | Given two tasks on the same day and parent with equal ranks after a merge, Then `ListTasks` orders them by ID on every replica. | acceptance |
| AC-23 | Merged violations don't block commands | Given a merge left a done parent P with an open subtask C , When the user renames P, edits C, completes C, or reopens P, Then each command succeeds. P stays shown as done with the open subtask until one of those commands resolves it. Moving P to another day (C carried) also succeeds. Nesting another open task under a different done parent still fails with FAILED_PRECONDITION. With two open occurrences X and S of one series, renaming X, editing S and completing S succeed, and both stay open until then. (Series case narrowed at build: completing the older occurrence is not specified.) | acceptance |
| AC-24 | A local write stores the effective value | Given AC-18's state on R1, where A's parent is ignored, When the user renames A on R1, Then R1's outbox holds a `position` write for A with no parent, as well as the `title` write. After exchange, both replicas show A top-level whatever happens to B later. | acceptance |
| AC-25 | Effective state is stable across restarts and never written | Given a replica in any normalized state (AC-18 to AC-22), When it restarts, Then reads are identical (ignoring `updated_at`), and its registers and outbox are unchanged. | acceptance |
| AC-26 | Reviving a successor never fails on a link cycle | Given the occurrence-ids scenario (a deleted successor S whose kept link closes a blocks cycle once S is live again), When the user completes the occurrence again, Then the command succeeds, S is live, and the effective links have no cycle. | acceptance |
| AC-27 | Property test: convergence and validity | Given 2–3 replicas and a random history of concurrent local commands (create, edit, move, nest, link and unlink, complete and reopen, delete and undo, reminders, series), When outbox writes are exchanged in random orders, partitions and duplicates until quiescent, Then every replica has identical registers and an identical effective state, and every effective state satisfies: depth ≤ 1, no parent cycle, parents live and on the same day, no blocks cycle, a total order. After every local command, the parent and link writes the command made are effective. Concurrent completion of the same occurrence converges on one task with one creation time. `updated_at` is ignored, and only schema-version-1 writes are generated. The test runs a few hundred histories under fixed seeds within ~10 s in `make test`, an environment variable raises the iteration count or picks a seed, and a failure prints its seed. | acceptance (`convergence_test.go`) |
| AC-28 | ApplyRemote reports what it changed | Given R1, When it applies a batch where some writes win and some lose, Then the result lists exactly the entities whose stored register changed. | acceptance |
| AC-29 | Single-replica behaviour unchanged | Given the existing unit, acceptance and e2e suites, Then they pass unchanged, except where a test asserted the old rank-tie order or clock-clamp behaviour, which the changes to those rules explicitly replace. | existing suites (`make test`, `make test-e2e`) |
