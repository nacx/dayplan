## Reviewer: consistency & duplication
## Scope checked
Round-2 fix commit 57eb783 and the merge at 88b2d72. I compared the feature as a whole against main with `git diff --stat origin/main...HEAD` and `git diff --stat e13839d..HEAD`, and read the code diffs for `order.ts`, `tasks.svelte.ts` and `TaskList.svelte`. I also grepped the acceptance directories for leftover helper duplication and compared the harness against the conventions.md "Shared acceptance helpers" line. I did not read the e2e specs or the other new UI files.
## Findings
No findings.

- The shared acceptance helpers now live once in `test/acceptance/harness/helpers.go`. The feature folders keep only feature-specific helpers: `moveReq`, `move`, `wantOrder` and `sameDay` in drag-reorder, `isToday`, `updateReq`, `setTitle` and `setNotes` in today-list, and `pendingCount` and `watchCount` in dock-badge. I found no remaining copies of the generic helpers.
- `compareTasks` in `ui/src/lib/stores/tasks.svelte.ts` is a single extraction. It replaces the inline sort in `dayOrder` and is reused by the new `dayTasks`. It mirrors the core's `core.compareTasks` and says so in its doc comment. This is deliberate and consistent with the settled "no Go mirror" decision, because it is the sort order and not the landing rule.
- `dayOrder` and `dayTasks` differ in what they filter (a view with carry-over versus one day's full order), so they are not duplicates.
- Naming and layout follow the neighbouring code. ADR 0017 is referenced consistently in `order.ts`. I did not check the other files that cite the ADR number.
## Learnings candidates
- none. The conventions.md "Shared acceptance helpers" line matches the code. It was already edited and marked confirmed.
