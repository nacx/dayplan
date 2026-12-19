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

# Per-device undo that drops steps touched by remote changes: acceptance criteria

Every acceptance criterion of the device-undo feature and where it is tested. The tests are in
this folder (package `deviceundo_test`, each test marked with a `// AC-n: ...` comment). A
"replica" is a `harness.Replica`: the real stack (SQLite store + core + Connect API) on its own
SQLite file, with its own replica ID and settable clock. Local commands, `Undo` and `Redo` go
through the generated client with explicit client IDs (fixtures are made by a separate `seed`
client); remote writes enter through the core (`Stack.Planner().ApplyRemote`) as hand-built group
writes stamped above (winning) or below (losing) the stored ones. "Changes nothing" means the
response lists no task and carries the revision from before, the tasks are unchanged, and no
`WatchChanges` event is published before a marker edit's.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Remote task change drops the undo step | Given replica R1 where client C renamed task T and then renamed unrelated task U, When R1 applies a remote write that wins on T's `status` group, Then C's first Undo reverts U's rename, and C's second Undo changes nothing (same revision, no event), and T keeps the remote status and the local rename. | acceptance (`TestAC1_RemoteTaskChangeDropsTheUndoStep`, `drop_test.go`) |
| AC-2 | Remote change drops redo steps | Given C renamed T, then undid it (the rename is on C's redo stack), When R1 applies a winning remote write for T, Then C's Redo changes nothing and T keeps the remote value. | acceptance (`TestAC2_RemoteChangeDropsRedoSteps`, `drop_test.go`) |
| AC-3 | Unrelated steps are untouched | Given C renamed T and U (two steps), When R1 applies a winning remote write for another task V only, Then C's two Undos revert U's and then T's rename, as without the remote change, and C's two Redos re-apply them. | acceptance (`TestAC3_UnrelatedStepsAreUntouched`, `drop_test.go`) |
| AC-4 | Steps sharing an entity with a dropped step are dropped | Given C made, in order: step 1 renaming W, step 2 renaming T1, step 3 completing T1, which completes its open subtask T2 (one step holding T1 and T2), step 4 renaming U, When R1 applies a winning remote write for T2 only, Then C's first Undo reverts step 4, the second reverts step 1, and a third changes nothing. T1 keeps its local rename and stays done, and T2 stays its done subtask with the remote change applied. (Amended at build: a nest step holds only the nested task.) | acceptance (`TestAC4_StepsSharingAnEntityWithADroppedStepAreDropped`, `drop_test.go`) |
| AC-5 | A losing remote write drops nothing | Given C renamed T, When R1 applies a remote write for T that loses the merge (stamp ≤ the stored one), Then C's Undo reverts the rename. | acceptance (`TestAC5_LosingRemoteWriteDropsNothing`, `drop_test.go`: an older stamp, and the stored write again) |
| AC-6 | Same-value winning write drops the step | Given C renamed T to "b", When R1 applies a winning remote `title` write for T whose value is also "b", Then C's Undo changes nothing. | acceptance (`TestAC6_SameValueWinningWriteDropsTheStep`, `drop_test.go`) |
| AC-7 | Normalization-only changes drop nothing | Given C blocks B and B blocks A on R1, and client C renamed A (one step holding A only), When R1 applies a winning remote write linking A blocks C (closing a cycle: only that link's register changes, no task's), so the newest link (B blocks A) is ignored on read and A shows unblocked, Then C's Undo reverts A's rename. (Amended at build, see below.) | acceptance (`TestAC7_NormalizationOnlyChangesDropNothing`, `drop_test.go`) |
| AC-8 | Entity kinds match by kind | A reminder change on S keeps a step renaming S (C's Undo reverts the reminder step R on T, then the rename N of S); a winning remote write for a link pair drops the step that linked it; one for a series drops the step that made T repeat; a reminder write for T drops the step that set T's reminder. | acceptance (`TestAC8_EntityKindsMatchByKind`, `kinds_test.go`, four subtests) |
| AC-9 | Every client on the replica | Given clients C1 and C2 on R1 both renamed T (one step each), and C2 also renamed U, When R1 applies a winning remote write for T, Then C1's Undo changes nothing, and C2's Undo reverts U's rename and then changes nothing. | acceptance (`TestAC9_EveryClientOnTheReplica`, `drop_test.go`) |
| AC-10 | No coalescing into a dropped step | Given C is in a notes edit session on T, When R1 applies a winning remote write for T mid-session and C then edits T's notes again in the same session, Then C's Undo restores T's notes to the value they had after the remote write, and a second Undo changes nothing. | acceptance (`TestAC10_NoCoalescingIntoADroppedStep`, `drop_test.go`) |
| AC-11 | Remote writes never become steps (unchanged) | Given a fresh client C on R1 with no history, When R1 applies any remote batch, Then C's Undo and Redo change nothing. | acceptance (`TestAC11_RemoteWritesNeverBecomeSteps`, `drop_test.go`) |
| AC-12 | UI mirror drops what a sync event lists | Given the UI store has mirror steps holding T, and holding U, When it receives a `WatchChanges` event with origin `sync:<replica>` listing T, Then its next Undo predicts U's step, not T's. An event from another (non-sync) client drops nothing. The shared-entity rule applies as in AC-4. | unit (vitest, `tasks.test.ts`) |
| AC-13 | Single-replica behaviour unchanged | Given the existing unit, acceptance and e2e suites, Then they pass unchanged, except where a test asserts undo of a step that this rule now drops. Any such change is named in the build report. | existing suites (`make test`, `make test-e2e`) |

## AC-7: why the scenario is a link cycle

The first scenario (a nesting ignored after a remote nesting of its parent) couldn't be run, for two reasons:

- With A nested before B is nested remotely (A's `position` older), normalization ignores the
  *newer* nesting (apply-remote AC-19), which is B's: B shows top-level and A stays nested, so
  A's visible state doesn't move.
- With A's nesting made newer, A does show top-level, but C's kept step holds A's whole before
  value (parent B), and undoing it nests A under B, now a subtask: Undo fails with
  FAILED_PRECONDITION instead of reverting the rename.

The test keeps the AC's point (a task whose visible state moves only through normalization drops
no step holding it): C blocks B and B blocks A are linked locally after the remote stamp, C
renames A, and a remote "A blocks C" closes the cycle. Only the A–C link register changes; the
newest link (B blocks A) is ignored on read, so A is no longer blocked; C's Undo reverts A's
rename.
