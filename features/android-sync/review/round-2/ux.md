## Reviewer: UX
## Scope checked
I read the round-2 diff (c91dba4) and the related user-facing code in SyncScreen.kt, PasteLink.kt and SyncViewModel.kt. I compared the new Allow button on the choices screen with the existing paste-mode Allow button. I did not run the app or the tests.
## Findings
None.
- **Allow after a failed scan:** the new Allow button (SyncScreen.kt:139) uses the same `errorOffersAllow` flag, the `sync_allow` string and the `allowLan` action as the paste path (PasteLink.kt:105). The flag is cleared on mode change, text edit and re-join (SyncViewModel.kt:113, 139, 169), so the button does not linger. `ac28_allowAfterAFailedScan` covers it.
- **Paste field:** turning off autocorrect and capitalization and using the URI keyboard suits a link that carries a key. It adds no copy or flow change.
- **Camera:** the camera no longer binds after the scan is closed, so there is no stray preview or camera-in-use indicator.
- **androidpeer:** this is a test-only host tool. The `--port` and `--control` help text now says loopback, which matches the new bind to 127.0.0.1.
## Learnings candidates
- none
