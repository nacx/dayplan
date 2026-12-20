## Reviewer: UX
## Scope checked
I read the spec, `settled.md` and the Compose UI files in the sync package: `SyncScreen.kt`, `SyncEntry.kt`, `SyncLabels.kt`, `PasteLink.kt`, `QrScanner.kt`, plus the pairing and join paths of `SyncViewModel.kt` and the new strings. The baseline was the Mac wording the spec names (`statusLine`, `joinError`) and the chosen option A. Nothing was run: this is an Android UI that needs an emulator, and the review is read-only.

## Findings
### UX-1 [major] A scanned link that fails because the hub is unreachable shows no Allow action
- Where: `/Users/nacx/src/git-worktrees/dayplan-android-sync/android/app/src/main/java/dev/nacx/dayplan/sync/SyncScreen.kt:137`, with `SyncViewModel.kt:240-241` and `:193`
- Rule: AC-28 and spec "Local network access": "if denied and the join then fails as unreachable, the error says local network access is off and offers Allow". Spec Pairing: "a scanned link failure returns to the choices".
- Evidence:
  - `scanned()` sets the mode to CHOICES and then calls `pair("scan", text)`.
  - On UNAVAILABLE with the LAN denied, `pair()` sets `errorOffersAllow = true` and the error text ends "Local network access is off for dayplan."
  - The CHOICES branch of `Unpaired` renders only `ErrorText(it)` and never reads `errorOffersAllow`.
  - Only `PasteLink.kt:96` renders the Allow `TextButton`.
  - So on Android 17+, a user who denies the permission and then scans gets a message to allow local network access with no way to do it on that screen.
  - The user would have to go to Paste link, or to system settings, to recover.
- Fix: in the CHOICES branch, render the Allow `TextButton` (wired to `actions.allowLan`) when `pairing.errorOffersAllow` is true, as `PasteLink` does. Add a UI test for the scan path.

### UX-2 [minor] Choices stay tappable while a scanned link is joining
- Where: `SyncScreen.kt:138-153`
- Evidence:
  - While `pairing.joining` is true in CHOICES mode, the only feedback is a small "Pairing…" line above the intro text.
  - The Scan and Paste rows stay clickable.
  - Tapping Scan during a join reopens the viewfinder and sets `error = null`, so a join failure arriving afterwards is shown over the viewfinder.
  - This is unconfirmed. The `scanned()` guard `mode != SCAN` and the `joining` guard in `pair()` may cover part of it. Opening the viewfinder mid-join on the emulator would confirm it.
- Fix: ignore `choose()` while `joining`, or dim and disable the rows. Also put "Pairing…" in a polite live region.

### UX-3 [minor] Focus and TalkBack on the in-place unpair confirmation
- Where: `SyncScreen.kt:169-181`
- Evidence:
  - Pressing Unpair removes the Unpair row and the confirm block appears below it.
  - Nothing moves focus to the confirm block, and the block has no live region.
  - A TalkBack user whose focus was on the removed row gets no announcement that a confirmation appeared.
- Fix: make the confirm block a polite live region, or request focus on its title.

### UX-4 [minor] Viewfinder has no description for TalkBack
- Where: `QrScanner.kt:91-107`
- Evidence: the preview box carries only a test tag. The "Point at the QR code on your Mac" text is a sibling that TalkBack does read. The notice is a live region, which is good, but a user who cannot see the preview gets no state announcement such as "Camera open".
- Fix: add a `contentDescription` (for example "Camera viewfinder. Point at the QR code on your Mac.") to the box. This is optional.

## Learnings candidates
- A failure message that offers an action ("with Allow") needs a check that every screen that can show the error renders the action, not only the main path. A scan reuses the join path but shows its error on a different screen (the choices screen).
