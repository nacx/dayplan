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

# Deterministic IDs for generated recurring occurrences: acceptance criteria

Every acceptance criterion of the occurrence-ids feature and where it is tested. The tests are in
this folder (package `occurrenceids_test`, each test marked with a `// AC-n: ...` comment) and drive
the real stack through the generated client. "Two replicas" are two `harness.NewStack` stacks on
separate SQLite files, seeded by a `seed` client with the same client-chosen IDs (`AddTask.task_id`,
`SetRecurrence.series_id`) and the same clock; an Undo by `client` undoes only the command under
test. The series' open occurrence, which the API doesn't expose, is read through the `core.Store`
port of the same store (`Stack.Store().LoadSeries`). Expected IDs come from the frozen domain
contract (`domain.OccurrenceID`, `domain.SubtaskOccurrenceID`) and from golden values. A copied
subtask is matched to its template by title (the fixtures' titles are distinct).

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Complete is deterministic across replicas | Given two replicas with series R whose open occurrence X has two subtasks, When `CompleteTask(X)` runs on each, Then the successor and each copied subtask have the same ID on both. | acceptance: `replicas_test.go` (`TestAC1_CompleteIsDeterministicAcrossReplicas`) |
| AC-2 | SetPhase Done is deterministic | Given the AC-1 setup, When `SetPhase(X, Done)` runs on one replica and `CompleteTask(X)` on the other, Then the successor and subtask IDs are equal. | acceptance: `replicas_test.go` (`TestAC2_SetPhaseDoneIsDeterministic`) |
| AC-3 | Delete (skip) is deterministic and matches complete | Given the AC-1 setup, When `DeleteTask(X)` runs on one replica and `CompleteTask(X)` on the other, Then the successor and subtask IDs are equal. | acceptance: `replicas_test.go` (`TestAC3_DeleteIsDeterministicAndMatchesComplete`) |
| AC-4 | IDs are well-formed and new | Given X is completed, When the successor and its subtasks are returned in the response's `upserted` and in the change event, Then each ID is a canonical lower-case version-5 UUID other than X's, R's or a template subtask's. | acceptance: `replicas_test.go` (`TestAC4_IDsAreWellFormedAndNew`) |
| AC-5 | The chain continues deterministically | Given the AC-1 setup and the successor S completed on both replicas, Then S's successor has the same ID on both, different from S and X. | acceptance: `replicas_test.go` (`TestAC5_TheChainContinuesDeterministically`) |
| AC-6 | A new series over the same task starts a new lineage | Given X completed in R (creating S), reopened, R stopped and `SetRecurrence` on X creating R2, When X is completed, Then it succeeds, the successor's ID differs from S's, and S is unchanged. | acceptance: `lineage_test.go` (`TestAC6_ANewSeriesOverTheSameTaskStartsANewLineage`) |
| AC-7 | Undo, then generate again, revives the same ID | Given X completed (creating S) and the completion undone, When X is completed again (or deleted) a day later, Then the successor has S's ID, is live with content copied afresh from X and S's original `created_at`; current template subtasks' copies have their derived IDs and are live; a first-generation copy with no counterpart stays deleted; the open occurrence is S. | acceptance: `lineage_test.go` (`TestAC7_UndoThenGenerateAgainRevivesTheSameID`, completed again and deleted) |
| AC-8 | Undo and redo of generation are unchanged | Given X completed (creating S), When the step is undone and redone, Then undo removes S and its subtasks and X is the open occurrence again; redo brings them back with the same IDs and S is the open occurrence. | acceptance: `lineage_test.go` (`TestAC8_UndoAndRedoOfGenerationAreUnchanged`) |
| AC-9 | A live task with the derived ID is never touched | Given a live, unrelated task L holds the ID completing X would derive, When X is completed, Then it succeeds, the successor gets a different ID, L is unchanged, and the new successor is the open occurrence. | acceptance: `fallback_test.go` (`TestAC9_ALiveTaskWithTheDerivedIDIsNeverTouched`) |
| AC-10 | A live task with a derived subtask ID is never touched | Given a live task holds the ID a copied subtask would derive, When X is completed, Then it succeeds, that copy gets a different ID, the live task is unchanged, and the other copies keep their derived IDs. | acceptance: `fallback_test.go` (`TestAC10_ALiveTaskWithADerivedSubtaskIDIsNeverTouched`) |
| AC-11 | Pre-existing data keeps its IDs | Given a database whose open occurrence O was generated before this change with a random ID, When the planner is upgraded and O is completed, Then every existing task keeps its ID and O's successor gets the derived ID. | acceptance: `upgrade_test.go` (`TestAC11_PreExistingDataKeepsItsIDs`; the legacy state is written straight to the store, then the stack restarts) |
| AC-12 | The derivation is documented and frozen | ADR 0029 and ADR 0022 state the namespace UUID, the seed layout, the revive rule and the random fallback, and that the derivation never changes; a test pins golden values. | acceptance: `golden_test.go` (`TestAC12_TheDerivationIsFrozen`: golden IDs through the API and the domain functions, and the namespace and seed prefixes in both ADRs); the revive rule, fallback and "never changes" wording: review |
