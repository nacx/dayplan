## Reviewer: UX
## Scope checked
I read spec.md and settled.md, then SearchOverlay.kt and SearchModel.kt in full. I also read the EntryBar.kt and strings.xml diffs and website/docs/android/search.md. I did not build or launch the app, so nothing here was run on a device. Settled items (option B, the entry-bar magnifier, the AC-13 expanded-parent look) were not re-raised.

## Findings
### UX-1 [minor] A failed search leaves the previous query's results on screen
- Where: android/app/src/main/java/dev/nacx/dayplan/today/SearchModel.kt:127 and :166
- Rule: spec "Live results" (a result list always belongs to the current query); Web UI checklist (every flow has an error state).
- Evidence: `fetch` returns null on a `ConnectException`, logs a warning, and the flow does `return@flow` without emitting anything. `stateFlow` keeps its old value. If the user types "rent", sees results, then types "rents" and that call fails, the field says "rents" but the list and count are still the "rent" results. Tapping one of them works normally, so nothing marks the list as stale. The core is local, so this should be rare. I could not confirm it with a failing fake.
- Fix: on a failed first page, emit a visible state, for example a short "Search failed, keep typing to retry" row. At the least, emit `Hint` or an empty state so old results are never shown under a different query.

### UX-2 [minor] The result count is not announced to TalkBack as the results change
- Where: android/app/src/main/java/dev/nacx/dayplan/today/SearchOverlay.kt:193-198
- Rule: Web UI checklist (accessibility); the same file already puts a live region on the "gone" notice (line 358).
- Evidence: the count text is only marked as a heading. Results update live while typing and the focus stays in the field. A TalkBack user gets no spoken feedback that the count changed, or that there are no matches.
- Fix: add `liveRegion = LiveRegionMode.Polite` to the count text and to the "No tasks match" message. If that is too chatty while typing, debounce the announcement.

### UX-3 [minor] The user docs list the status twice, and a result row has no button role
- Where: website/docs/android/search.md (the "Each result shows" list); SearchOverlay.kt:303 (`.clickable(onClick = onClick)`)
- Rule: copy consistency; accessibility (role).
- Evidence: the first bullet says "the task's status, and its title" and the second says "its status (when it isn't To do)". The first refers to the status glyph and the second to the meta line, so a reader sees the same word twice. The result rows are clickable without `Role.Button`, although the "Show more" row at line 276 sets it.
- Fix: reword the first bullet to "its status icon and its title, with what you typed highlighted". Add `role = Role.Button` to the row's `clickable`.

## Learnings candidates
- none
