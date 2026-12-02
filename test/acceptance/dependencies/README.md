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

# Dependencies: acceptance criteria

Every acceptance criterion of the dependencies feature and where it is tested. AC-1..AC-15 are
API-level tests in this folder (package `dependencies_test`, one test per AC, each marked with a
`// AC-n: ...` comment). AC-16..AC-23 drive the real UI against the real core and live in
`test/e2e/links.spec.ts`. Wording: B "blocked by A" means A blocks B (A is the prerequisite).

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Hard link blocks | Given unfinished tasks A and B, When B is linked as blocked by A, Then B is reported blocked and the link appears on both tasks (A: blocks B; B: blocked by A). | `test/acceptance/dependencies/links_test.go` (`TestAC1_HardLinkBlocks`) |
| AC-2 | Completing the blocker unblocks | Given B blocked by A and by C, When A is completed, Then B is still blocked. When C is also completed, Then B is not blocked. When C is uncompleted, Then B is blocked again. | `test/acceptance/dependencies/reads_test.go` (`TestAC2_CompletingTheBlockerUnblocks`) |
| AC-3 | Soft link is informational | Given unfinished tasks A and B, When B is linked as depends on A, Then the link appears on both tasks (B: depends on A; A: needed by B) and B is not blocked. | `test/acceptance/dependencies/links_test.go` (`TestAC3_SoftLinkIsInformational`) |
| AC-4 | Self-link rejected | When a task is linked to itself, Then the call fails with InvalidArgument and no link exists. | `test/acceptance/dependencies/links_test.go` (`TestAC4_SelfLinkRejected`) |
| AC-5 | Cycle rejected | Given A blocks B and B blocks C, When A is linked as blocked by C, Then the call fails with FailedPrecondition and the links are unchanged. When A is instead linked as depends on C, Then it succeeds. | `test/acceptance/dependencies/links_test.go` (`TestAC5_CycleRejected`) |
| AC-6 | One link per pair, replace | Given B depends on A, When B is linked as blocked by A, Then exactly one link exists between them (blocks) and B is blocked. When A is then linked as depends on B, Then exactly one link exists (A depends on B) and B is no longer blocked. | `test/acceptance/dependencies/links_test.go` (`TestAC6_OneLinkPerPairReplace`) |
| AC-7 | Idempotent link and unlink | Given B blocked by A, When the same link is made again, Then it succeeds, nothing changes and no undo step is recorded. When a link that doesn't exist is removed, Then it succeeds and nothing changes. | `test/acceptance/dependencies/links_test.go` (`TestAC7_IdempotentLinkAndUnlink`) |
| AC-8 | Unlink | Given B blocked by A, When the link is removed, Then neither task lists it and B is not blocked. | `test/acceptance/dependencies/links_test.go` (`TestAC8_Unlink`) |
| AC-9 | Undo and redo link changes | Given no links, When B is linked as blocked by A, then replaced with depends on A, then unlinked, Then three Undo calls restore, in turn, depends on, blocked by, and no link, and Redo replays them, with the blocked state following each time. | `test/acceptance/dependencies/undo_test.go` (`TestAC9_UndoAndRedoLinkChanges`) |
| AC-10 | Deleted task links hidden, restored by undo | Given B blocked by A, When A is deleted, Then B lists no link and is not blocked. When the delete is undone, Then B is blocked by A again. | `test/acceptance/dependencies/undo_test.go` (`TestAC10_DeletedTaskLinksHiddenRestoredByUndo`) |
| AC-11 | Unknown or deleted task rejected | When a link names a task that doesn't exist or is deleted, Then the call fails with NotFound and no link exists. | `test/acceptance/dependencies/links_test.go` (`TestAC11_UnknownOrDeletedTaskRejected`) |
| AC-12 | Cross-day links | Given A on a later day and B today, When B is linked as blocked by A, Then B is blocked, and a read of only today's tasks still returns B's link with A's title and day. | `test/acceptance/dependencies/reads_test.go` (`TestAC12_CrossDayLinks`) |
| AC-13 | Changes are streamed | Given a client watching changes, When another client links, replaces or unlinks, or completes a blocker, Then the watcher receives the affected tasks with their updated links and blocked state. | `test/acceptance/dependencies/reads_test.go` (`TestAC13_ChangesAreStreamed`) |
| AC-14 | Candidate search | Given unfinished tasks "Write report" (today), "Report taxes" (in 5 days), a completed "Report old" and a deleted "Report gone", When candidates are searched with "report" for another task, Then the first two are returned and the others aren't. The task itself is never returned, and at most 20 results are returned. | `test/acceptance/dependencies/search_test.go` (`TestAC14_CandidateSearch`) |
| AC-15 | Blocked tasks still pending and actionable | Given B blocked by A, both today, Then the pending count includes B, and B can be started, completed and edited like any task. | `test/acceptance/dependencies/reads_test.go` (`TestAC15_BlockedTasksStillPendingAndActionable`) |
| AC-16 | Link from the keyboard | Given tasks A and B in the day list, When the user selects B, presses `l`, types part of A's title, and presses Enter, Then B shows the blocked glyph at once, the popover stays open with the filter cleared, and Esc closes it with the selection still on B. | `test/e2e/links.spec.ts` |
| AC-17 | Soft link and glyphs | Given tasks A and B, When the user selects B, presses `l`, presses Tab to switch to Depends on, and picks A, Then both A and B show the link glyph and neither shows the blocked glyph. When A is then made to block C, Then C shows the blocked glyph only. | `test/e2e/links.spec.ts` |
| AC-18 | Toggle-unlink in the popover | Given B blocked by A, When the user opens the popover on B, Then A is shown as linked (Blocked by). When the user picks A with the same kind, Then the link is removed and B's glyph disappears. | `test/e2e/links.spec.ts` |
| AC-19 | Cycle candidates disabled | Given A blocks B and B blocks C, When the user opens the popover on A with Blocked by, Then C is shown disabled with "would create a cycle" and Enter on it does nothing. With Depends on, C can be picked. | `test/e2e/links.spec.ts` |
| AC-20 | Links in the expanded row | Given B blocked by A (another day) and B needed by C, When the user expands B, Then a Blocked by group lists A with its day and a Needed by group lists C. When the user clicks the unlink glyph next to A, Then A disappears from the list and B's blocked glyph goes away. | `test/e2e/links.spec.ts` |
| AC-21 | Undo from the keyboard | Given the user just linked B as blocked by A, When the user presses Cmd+Z, Then the link and the glyph disappear. Cmd+Shift+Z brings them back. | `test/e2e/links.spec.ts` |
| AC-22 | Completing the blocker updates the row | Given B blocked by A in the list, When the user completes A, Then B's blocked glyph switches to the link glyph without reloading. | `test/e2e/links.spec.ts` |
| AC-23 | Esc closes without changes | Given the popover open on B with a filter typed, When the user presses Esc, Then the popover closes, no link was made, and list keys work again. | `test/e2e/links.spec.ts` |
