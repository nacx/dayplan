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

# 18. Task links: live-derived relations on reads

**Status:** accepted (2026-12-02), refines [0011](0011-api-pagination-and-intent-rpcs.md) and
[0013](0013-undo-steps.md); amended by [0025](0025-status-notes-and-reopen-restore.md): a task whose status is Blocked is blocked too; amended by [0033](0033-remote-merge-and-effective-state.md): cycle checks run on the effective
links, and generation writes a revived link that would close a cycle as absent

**Context.** Tasks can wait on other tasks: a hard "blocked by" link or a soft "depends on" link.
Blocked is derived, a hard link must never close a cycle, and a deleted task's links must be
hidden while it is deleted and come back when the delete is undone. Link and unlink are user
intents (ADR 0011), so they need undo (ADR 0013), but undo steps only record task states. The UI
renders glyphs and an expanded row from whatever tasks it holds, which may not include the other
end of a link (another day). The link popover searches tasks by title as the user types; it shows
at most 20 results and nobody pages through them.

**Decision.**
- **Storage.** A link joins two different tasks and is stored once per unordered pair, with the
  direction prerequisite → dependent (`task_links.from_id` is the prerequisite, `to_id` the
  dependent) for both kinds. Linking a linked pair again replaces the link. Link rows are
  hard-deleted on unlink; deleting a task keeps its link rows.
- **Live links.** A link is live while both its tasks are live. "Hidden while deleted" is a core
  read rule, not a row state, so undoing a delete restores the same links with no link writes.
- **Undo steps (refines 0013).** A step records the before and after state of every task **and
  every link pair** it touched. Links are keyed by unordered pair; a link-only step holds no task
  states. Undo and redo of link changes go through `Service.apply` like any other step.
- **Cycles.** `apply` rejects any resulting state with a cycle of live blocks links
  (`FAILED_PRECONDITION`), for commands, undo and redo alike (e.g. undoing a delete that would
  bring a cycle back). A failed undo or redo keeps its step.
- **Derived relations on reads.** Blocked (any live blocks prerequisite unfinished) and each
  task's live links are derived by the core, never stored, and carried on every `Task` the API
  returns. `apply` widens each change event with the live neighbours whose relations changed, so
  a completed blocker streams its dependents. *(Amended by ADR 0025: a task is also blocked while
  its own status is Blocked; that status never blocks its dependents.)*
- **Related tasks.** Each `GetSnapshot` page carries `related`: the live tasks at the other end of
  the page's links that aren't in the page. It is bounded by the page's links, not by
  `page_size`.
- **Bounded type-ahead (refines 0011).** A query capped at a small fixed number of results
  (≤ 20) that nobody pages through is not list-like. It takes a bounded `page_size` (clamped,
  never rejected) and no page token. `SearchLinkCandidates` is the first one.

*(Amended by ADR 0033: after a merge, the stored links may form a Blocks cycle. The graph holds
the effective links: taken oldest link stamp first, a link that would close a cycle with those
kept so far is absent from every read and check, and a command that writes its pair stores its
value explicitly. When generation brings a deleted occurrence back, each of its stored links that
would close a cycle is unlinked in the same step, so completing an occurrence never fails on a link
another client added meanwhile; undoing a delete still fails on such a cycle, as before.)*

**Consequences.** Every command response, undo, redo and change event can carry tasks the command
didn't write (both ends of a link, dependents of a completed task), and clients upsert them like
any other task. `taskToProto` takes the task's relations, so every new read path must say where
they come from. The cycle check and event widening cost O(degree) per command, guarded by
benchmarks with 10k tasks and 5k links.
