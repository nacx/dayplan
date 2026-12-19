# Merge remote group writes (ApplyRemote) and normalize invariants on read
Source: ADR 0029 (`docs/adr/0029-sync-model.md`), mobile roadmap feature 3 · Size: large · Format: full

## Problem
Every replica records its local changes as stamped group writes in an outbox (ADR 0029/0032), but
nothing can take another replica's writes in. Two replicas that edit offline must converge without
conflict prompts, and the merged registers can break invariants that each replica enforced
locally: subtask cycles or a second level of nesting, blocks-link cycles, rank ties, a done parent
with open subtasks. The core today assumes the stored state is always valid: it checks only a
command's own changes and never validates on load.

## Goals
- `ApplyRemote`: merge a batch of other replicas' group writes into the store and the in-memory
  graph, last-writer-wins per group by stamp. The merge is commutative, associative and idempotent.
- An **effective state**: a pure function of the stored registers, cached in memory and never
  written. Every read, the API and every invariant check see it.
- A clock that stays causal across replicas without letting a wrong device clock break convergence.
- Property tests that show that 2–3 replicas exchanging random concurrent edits, in random orders
  and with duplicates, end with identical registers and a valid effective state.
- No change to single-replica behaviour.

## Non-goals
- Per-device undo invalidation (feature 4). This feature only reports which entities a merge changed.
- `SyncService`, the worker, transport, pairing, encryption (features 5+). No public API or proto changes.
- The late-reminder hold of ADR 0031 (feature 8). Tombstone collection.
- Keeping the losing value of a conflict as a recoverable copy.
- Automatic repair writes. A merge never writes by itself. The only exception: a local command whose own write would lose to an override also writes the current overrides out (design gate).

## Behavior

### ApplyRemote
- It is a core operation, also a `core.Store` port operation, taking a batch of group writes
  (entity, ID, group, value, schema version, stamp) and the **source replica ID** of the batch.
  No public API exposes it. Tests reach it through the core and the acceptance harness.
- **Validation first.** If any write in the batch is malformed (unknown shape, missing ID, group or
  stamp replica, an undecodable value, or a value that a local write could not produce for a known
  group at schema version 1, such as a title over the API limit or an unknown phase), the whole
  batch is rejected with an error wrapping `ErrInvalid` and nothing changes: no store row, register,
  clock, revision or event.
- **Merge per group.** Each write is compared with the stored stamp of its (entity, ID, group). A
  strictly higher stamp replaces the value and the stamp. Any other write, including an equal stamp
  (a duplicate) or an older one, is ignored. Writes within one batch merge the same way, in any order.
- **Unknown data is kept.** A write for an entity kind or group this app doesn't know, or with a
  schema version above 1, is stored and merged last-writer-wins by stamp like any group, survives
  restarts, and is never interpreted. If the winning write of a known group has a version this app
  can't read, reads keep showing the last value of that group it could read. A later local write to
  the group replaces it as usual.
- **Early writes are kept.** Writes arrive in any order. Groups of a task whose `alive`, `position` and `title` groups haven't
  all arrived are stored, but the task isn't visible until they have (revised at the design gate). A link, reminder or series group referring to
  tasks that aren't live here is stored but has no effect. Each becomes visible once complete,
  with the merged values.
- **No command logic.** No cascades (completing a parent remotely doesn't complete its subtasks
  here), no occurrence generation, no undo step. Only the received writes change.
- **Not re-sent.** Merged writes are not added to the local outbox.
- **Clock.** Stamps are stored exactly as received. After a batch, the local clock is past every
  received stamp, but never ahead of the local wall clock + 24 h (`MaxSkew`). Every local write to a
  group is stamped above that group's stored stamp, even if the clock is behind it, so a local edit
  always wins over what it replaced. The clock state persists across restarts.
- **Publishing.** A batch that changes the effective state bumps the local revision once and
  publishes one `WatchChanges` event with `origin_client_id = "sync:<source replica>"`, listing every
  task whose effective state changed. A batch that changes no register publishes nothing and keeps
  the revision. A batch that changes only registers with no visible effect (unknown groups, early
  writes, losing writes) publishes nothing either.
- **Result.** `ApplyRemote` returns the entities (kind, ID) whose stored register changed, for
  feature 4's undo invalidation.
- **Reminders.** A merged reminder change reschedules delivery. A remote `present = false` means
  this replica never delivers that reminder from then on. A remote reminder for a live open task is
  delivered when due, like a local one.

### Effective state (normalized on read)
Derived from the stored registers whenever they change, identically on every replica:
- **Parents** (ADR 0019 rules). Tasks are taken in increasing `position` stamp order. A task keeps
  its stored parent only when, given the parents kept so far, the parent is a live task, is on the
  same day, is itself top-level, and the task has no kept subtasks of its own. Otherwise the
  parent is ignored and the task shows top-level on its own day. With a two-task cycle or a
  second-level chain, the newer `position` loses.
- **Blocks links** (ADR 0018). Live links between live tasks are taken in increasing link stamp
  order. A link that would close a cycle with the links kept so far is treated as absent: in a
  single cycle the newest link loses.
- **Order.** Tasks are ordered by (day, rank, ID) as today, so rank ties sort by ID (revised at the design gate: ADR 0029's wording is corrected).
- **Done parent with open subtasks**, **two open occurrences of one series**: shown as stored.
- The effective state is never written: merging, loading or restarting never produces an outbox
  entry or a changed register.
- An ignored parent or absent link is re-evaluated whenever the registers change, so it can take
  effect again when what blocked it changes (e.g. the other side of a cycle is un-nested), unless a
  local write replaced it first.

### Local commands on the effective state
- Commands, reads and invariant checks (ADR 0018/0019/0022) use the effective state.
- **Never blame the step.** A command fails an invariant check only for what it changes. An
  existing violation that came from a merge (a done parent with open subtasks, two open
  occurrences) never makes an unrelated command fail. Completing the subtask or reopening the
  parent resolves it the normal way.
- **Writing effective values.** Any local command that writes a task stores that task's effective
  values. A task whose parent is ignored gets its parent cleared in the store with a new stamp, even
  when the command only edited its title. Any command that writes a link pair stores its value
  explicitly. These are ordinary local writes (outbox, undo), never sync writes.
- **Own writes stay effective.** If a structural local command (one that changes a parent, a day, a
  liveness or a link) would otherwise have its own parent or link write overridden by a stored
  override, it also writes the current overrides as their effective values. These are ordinary
  local writes, outside undo history.
- Generating an occurrence that revives a deleted successor (ADR 0029, occurrence-ids) never fails
  because the successor's kept links would close a blocks cycle. The effective state treats the
  offending link as absent.

## Acceptance criteria
Tests drive replicas through the API plus a harness hook that calls `ApplyRemote` and reads the
outbox, registers and clock through the store port. A "replica" is a full stack (store + core) with
its own database and replica ID.

- **AC-1** Newer remote write wins
  Given task T titled "a" on replica R1, When R1 applies a remote `title` write "b" for T with a higher stamp, Then reads of T show "b" and every other field of T is unchanged.
- **AC-2** Older or duplicate write is ignored
  Given T's title stamp S on R1, When R1 applies a `title` write with a stamp ≤ S (older, or the exact write again), Then T keeps its title, the revision is unchanged and no `WatchChanges` event is published.
- **AC-3** Concurrent edits to different groups both survive
  Given R1 and R2 share T, When R1 renames T and R2 moves T to another day offline, and each applies the other's outbox, Then both replicas show the new title on the new day.
- **AC-4** Concurrent edits to the same group converge on the newer stamp
  Given R1 and R2 share T, When both rename T offline and each applies the other's outbox, Then both show the title with the higher stamp.
- **AC-5** Order and duplication don't matter
  Given a fixed set of remote writes, When it is applied to fresh replicas as one batch, as several batches in different orders, and with repeats, Then every replica ends with identical registers and identical `ListTasks` results (ignoring `updated_at`, which is replica-local).
- **AC-6** A remote task materialises
  Given R2 created task N (with notes, priority, a reminder), When R1 applies R2's writes for N, Then `ListTasks` on R1 shows N on its day with all its fields, and N's creation time is the one R2 recorded.
- **AC-7** Early writes wait for their entity
  Given R1 has none of N, When R1 applies N's `title` and `position` writes without `alive`, Then N is not visible and no event is published. And when N's `alive` write arrives later, N appears with the earlier title and position. Likewise a link to a task R1 doesn't have takes effect once that task is live.
- **AC-8** Remote delete and undelete
  Given T on R1, When R1 applies a newer `alive = false` for T, Then T disappears from every read. And when a still older `title` write arrives, T stays deleted. And when a newer `alive = true` arrives, T reappears with the merged values.
- **AC-9** Remote unlink and series stop
  Given a blocks link and a series on R1, When R1 applies newer `present = false` writes for them, Then the tasks show no link and the series no longer recurs (completing its open occurrence generates no successor).
- **AC-10** Remote reminder consumption stops delivery
  Given a reminder on R1 for an open task, due in the future, When R1 applies a newer reminder write with `present = false`, Then R1 never delivers it, and when a remote reminder with a future instant arrives for another open task, R1 delivers it at that instant.
- **AC-11** Remote writes are not re-sent
  Given R1 with an empty outbox, When R1 applies a batch of remote writes, Then R1's outbox is still empty.
- **AC-12** Local writes after a merge stay causal
  Given R1 applied a remote write stamped S (within 24 h of R1's clock), When R1 then edits any task, Then the new outbox entry's stamp is greater than S. The same holds after restarting R1.
- **AC-13** A far-future stamp is kept, and the clock is capped
  Given replicas R1 and R3 whose wall clocks differ, When both apply a write for T's title stamped 2 years ahead, Then both store it with that exact stamp and show its title. R1's next write to another task is stamped no later than its wall clock + 24 h. R1's next rename of T is stamped above the far-future stamp, and once exchanged both replicas show R1's rename.
- **AC-14** One change event per effective batch
  Given a subscriber on `WatchChanges` of R1, When R1 applies a batch that changes T and U, Then the revision goes up by exactly 1 and one event arrives with `origin_client_id = "sync:<source replica>"` listing T and U.
- **AC-15** No command logic and no undo for remote writes
  Given R2 completed a parent P (its subtasks completed too) and an occurrence of a series, When R1 applies only P's `status` write and the occurrence's `status` write, Then on R1 P is done, its subtasks are unchanged and no successor occurrence is generated. And a local client's `Undo` on R1 never reverts the remote change.
- **AC-16** Malformed batch is rejected whole
  Given R1, When R1 applies a batch where one write is malformed (undecodable value, missing ID, title over the API limit), Then the call fails with an invalid-argument error, and R1's tasks, registers, clock, revision and outbox are unchanged.
- **AC-17** Unknown data is kept and merged
  Given R1, When R1 applies writes for an unknown entity kind, an unknown task group, and a schema-version-2 `title` write, Then every read is unchanged, those writes are stored with their stamps and survive a restart, and a newer write to the same unknown group replaces the stored one while an older one is ignored.
- **AC-18** Subtask cycle normalizes the same everywhere
  Given A and B are top-level on the same day on R1 and R2, When R1 nests A under B and R2 nests B under A offline, and they exchange outboxes, Then on both replicas the task with the newer `position` stamp shows top-level and the other shows nested under it. The stored parents are unchanged and no outbox entry is written.
- **AC-19** Second level normalizes
  Given A, B, C top-level on one day on R1 and R2, When R1 nests A under B and R2 nests B under C, and they exchange, Then on both the newer of the two nestings is ignored (that task shows top-level), and the older holds.
- **AC-20** Parent that isn't live or is on another day is ignored
  Given P with subtask C on R1 and R2, When R1 deletes P while R2 adds subtask D under P (or R1 moves P to another day while R2 adds D), and they exchange, Then D shows top-level on its own day on both replicas.
- **AC-21** Blocks-link cycle normalizes
  Given A, B, C on R1 and R2, When R1 links A blocks B and B blocks C and R2 links C blocks A offline, and they exchange, Then on both replicas the newest link of the cycle is absent from every read, the rest are present, and blocked states follow the remaining links. (Two tasks can't form a cycle: a link's register is the unordered pair, so "A blocks B" and "B blocks A" written concurrently converge on the newer one, which both replicas show. Amended at build.)
- **AC-22** Rank ties sort by ID
  Given two tasks on the same day and parent with equal ranks after a merge, Then `ListTasks` orders them by ID on every replica.
- **AC-23** Merged violations don't block commands
  Given a merge left a done parent P with an open subtask C , When the user renames P, edits C, completes C, or reopens P, Then each command succeeds. P stays shown as done with the open subtask until one of those commands resolves it. Moving P to another day (C carried) also succeeds. Nesting another open task under a different done parent still fails with FAILED_PRECONDITION. With two open occurrences X and S of one series, renaming X, editing S and completing S succeed, and both stay open until then. (Series case narrowed at build: completing the older occurrence is not specified.)
- **AC-24** A local write stores the effective value
  Given AC-18's state on R1, where A's parent is ignored, When the user renames A on R1, Then R1's outbox holds a `position` write for A with no parent, as well as the `title` write. After exchange, both replicas show A top-level whatever happens to B later.
- **AC-25** Effective state is stable across restarts and never written
  Given a replica in any normalized state (AC-18 to AC-22), When it restarts, Then reads are identical (ignoring `updated_at`), and its registers and outbox are unchanged.
- **AC-26** Reviving a successor never fails on a link cycle
  Given the occurrence-ids scenario (a deleted successor S whose kept link closes a blocks cycle once S is live again), When the user completes the occurrence again, Then the command succeeds, S is live, and the effective links have no cycle.
- **AC-27** Property test: convergence and validity
  Given 2–3 replicas and a random history of concurrent local commands (create, edit, move, nest, link and unlink, complete and reopen, delete and undo, reminders, series), When outbox writes are exchanged in random orders, partitions and duplicates until quiescent, Then every replica has identical registers and an identical effective state, and every effective state satisfies: depth ≤ 1, no parent cycle, parents live and on the same day, no blocks cycle, a total order. After every local command, the parent and link writes the command made are effective. Concurrent completion of the same occurrence converges on one task with one creation time. `updated_at` is ignored, and only schema-version-1 writes are generated. The test runs a few hundred histories under fixed seeds within ~10 s in `make test`, an environment variable raises the iteration count or picks a seed, and a failure prints its seed.
- **AC-28** ApplyRemote reports what it changed
  Given R1, When it applies a batch where some writes win and some lose, Then the result lists exactly the entities whose stored register changed.
- **AC-29** Single-replica behaviour unchanged
  Given the existing unit, acceptance and e2e suites, Then they pass unchanged, except where a test asserted the old rank-tie order or clock-clamp behaviour, which the changes to those rules explicitly replace.

## Edge cases & errors
- Duplicate or older writes, and writes from this replica's own ID echoed back: ignored (AC-2).
- Equal stamps never conflict, since stamps include the replica ID. An equal stamp is the same write.
- A batch mixing replicas: merged per write. The event origin is the batch's source replica (AC-14).
- An empty batch: no-op, no event.
- Malformed input: AC-16. A store failure during the merge leaves nothing applied: the batch is
  atomic, so the caller can retry it.
- A deleted parent, or one on another day or missing: AC-20. A deleted task's own writes still merge
  and show if it is undeleted (AC-8).
- Overlapping cycles: the greedy oldest-first rule (Behavior) is the definition. AC-27 covers it.
- Far-future and far-past stamps: AC-13. A far-past stamp just loses, or wins only where nothing newer exists.
- A remote reminder for a done or deleted task: stored, not delivered (existing rule).
- A series' `open` pointer to a task that isn't live: stored, shown as stored, never blames a later command (AC-23).
- Concurrent postpones count once (ADR 0029). This is not a bug.

## Open questions
None.

## Users & scenarios
- One person with a Mac and a phone who edits offline on both. Most edits don't overlap. When they
  do, the newer edit to the same field group wins, edits to different groups both survive, and
  structure never ends up broken in the UI.
- Future callers: the sync worker (feature 5) calls `ApplyRemote` with pulled writes. Undo
  invalidation (feature 4) uses its result.

## Rollout & migration
- No user-visible change until a transport exists: nothing calls `ApplyRemote` in production.
- One store migration may be needed to keep unknown or newer-version writes and remote values
  (design decides). It must keep every existing database working and leave the outbox semantics of
  ADR 0032 intact.
- ADRs are updated in the slices that change the mechanism. 0009: ApplyRemote, the effective state.
  0029/0032: the clock-skew rule (stored stamps unclamped, the clock capped, the per-group floor) and
  the order including parent. 0018/0019/0022: checks run on the effective state and judge only a
  command's own changes.

## Observability & success metrics
- `ApplyRemote`'s result carries the batch's counts (received, won, ignored, held). The sync worker
  (feature 5) logs a debug line per batch and a warn per rejected batch. Rejection errors name the
  key and the rule, never the value (titles and notes are private). Revised at the design gate: the
  core has no logger.
- Success: AC-27 green in CI, and no existing test regresses (AC-29).

## Security & privacy considerations
- Remote writes are untrusted input: they are validated with the same domain rules as local writes
  before anything is applied (AC-16), so a buggy or hostile peer can't inject invalid state or
  oversized values into the graph.
- Unknown-group values are stored opaque and never decoded or executed. Their size is bounded by
  the same per-value limit as known groups (design sets it).
- Logs never include group values.
