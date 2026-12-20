## Summary

The Android app had a full local replica but never synced, so a fresh install showed an empty day. This makes the phone a syncing replica of the Mac hub (or a standalone worker): pair by scanning the Mac's QR code, find the hub on the home network, sync at battery-friendly moments, and show quietly when it last synced.

**How:**
- Kotlin decides *when*: a process-scoped sync driver runs the Go loop only while the app is in the foreground and schedules a WorkManager job (15 min, connected network) while paired; each background run is one bounded pass and never retries in a loop.
- The bridge gains three small calls Kotlin can't do safely: `SyncNow` (a pass under a Go deadline, or joining the live loop), a Kotlin `NsdDiscoverer` fed to the sync client's discovery, and `ParseLink` (Go's parser for showing a link's addresses). The sync client never runs two passes at once.
- Pairing reuses `JoinWorker`: QR scan on device (CameraX + ZXing, no Google Play services), paste, or a `dayplan://` link that only fills the field. Camera and (Android 17+) local network access are asked only from user actions. Status is a glyph at the end of Today's date row, tinted by state, with the Mac's attention dot.
- The debug-only sample-day seed is retired; a host test peer (`make android-peer`) backs the instrumented end-to-end tests. Decision recorded in ADR 0040 (amends 0038 and 0030).

## Review

2 review rounds; 16 findings raised (one raised by two reviewers counted once), 7 fixed (one of them partly), 9 deferred, 1 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (architecture, consistency, practices, tests, spec) | Opus 5.5 | 1, 2 | Every AC traced through the Go bridge/sync client and the Kotlin driver, worker, NSD browser, camera source and screens; races in the driver, camera and NSD paths | 4 / 5 / 1 |
| Security | Opus 5.5 | 1 | The VIEW intent filter, paste/QR inputs, NSD answers, bridge entry points, permissions, debug network config, new dependencies, the test peer | 2 / 1 / 0 |
| UX | Sonnet 5.5 | 1, 2 | Sync page, header entry, pairing flows, error wording and actions, TalkBack, viewfinder | 1 / 3 / 0 |

### Approver verdict: **DONE** (round 2, Opus 5.5)

> All four round-1 fixes verified against the code (background stop during start, camera release after an early close, one-at-a-time NSD resolves below Android 14, Allow after a failed scan); the UX specialist found nothing new; every check green and every AC met on the full range.

<details><summary>Deferred items (9)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | Below Android 14, a resolve running at the deadline can make the next discovery's first resolve fail | Rare; the next trigger recovers |
| minor | The "pairing succeeded" log has no device ID | The Go client logs it when the loop starts |
| minor | A tapped link doesn't ask for local network access before Pair | Recoverable: the failure offers Allow |
| minor | No feedback for a link opened while removed; edited text keeps the old link's addresses | Edge polish |
| minor | Keyboard personalized learning isn't explicitly off on the paste field | Autocorrect and capitalization are off; Compose exposes no learning flag |
| minor | Choices stay tappable while a scanned link joins | Unconfirmed; existing guards cover part of it |
| minor | Unpair confirmation isn't announced to TalkBack | Accessibility polish |
| minor | Viewfinder has no TalkBack description | Optional |
| minor | No perf-suite run paired to a hanging hub | Off-main design and StrictMode; cold start measured by hand (~885 vs ~930 ms) |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/android/app/src/androidTest/java/dev/nacx/dayplan/sync/SyncEntryTest.kt#L50) | Unpaired, the header entry invites to set up sync and opens Scan / Paste |
| [AC-2](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/android/app/src/androidTest/java/dev/nacx/dayplan/sync/PairingTest.kt#L79) | A pasted link pairs; the hub's tasks show on Today within 10 s, header "Synced" |
| [AC-3](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/test/acceptance/android-sync/pairing_test.go#L36) | Pairing pushes the phone's tasks and pulls the other replica's |
| [AC-4](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/android/app/src/androidTest/java/dev/nacx/dayplan/sync/ScanTest.kt#L97) | A scanned pairing QR pairs with no further input and releases the camera |
| [AC-5](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/android/app/src/androidTest/java/dev/nacx/dayplan/sync/ScanTest.kt#L108) | Another QR says it isn't a dayplan code, keeps scanning, no join |
| [AC-6](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/android/app/src/androidTest/java/dev/nacx/dayplan/sync/ScanTest.kt#L137) | Camera denied: the page offers Paste link (and settings when permanent) |
| [AC-7](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/android/app/src/androidTest/java/dev/nacx/dayplan/sync/ScanTest.kt#L121) | The camera runs only while the viewfinder shows |
| [AC-8](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/android/app/src/androidTest/java/dev/nacx/dayplan/sync/PairingTest.kt#L98) | An opened link fills the field with the hub's addresses; nothing pairs until Pair |
| [AC-9](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/android/app/src/androidTest/java/dev/nacx/dayplan/sync/PairingTest.kt#L113) | A link while paired changes nothing and says to unpair first |
| [AC-10](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/test/acceptance/android-sync/pairing_test.go#L141) | A setup link makes the phone a standalone worker's first device |
| [AC-11](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/test/acceptance/android-sync/pairing_test.go#L177) | Join failures carry their codes; wording in place, text kept |
| [AC-12](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/test/acceptance/android-sync/discovery_test.go#L32) | A moved hub is found over NSD and used first next time |
| [AC-13](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/test/acceptance/android-sync/discovery_test.go#L75) | Another worker on the LAN is ignored; no token sent to it |
| [AC-14](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/test/acceptance/android-sync/discovery_test.go#L130) | Discovery runs only during failing attempts, bounded by 3 s |
| [AC-15](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/test/acceptance/android-sync/discovery_test.go#L233) | Address order: last working, NSD, then the link's addresses |
| [AC-16](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/android/app/src/androidTest/java/dev/nacx/dayplan/sync/TriggersTest.kt#L66) | Coming to the foreground shows the hub's new task within 5 s, then live |
| [AC-17](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/android/app/src/androidTest/java/dev/nacx/dayplan/sync/TriggersTest.kt#L82) | A collapse on the phone reaches the hub within 5 s |
| [AC-18](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/test/acceptance/android-sync/triggers_test.go#L68) | Leaving the foreground ends the live connection |
| [AC-19](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/android/app/src/androidTest/java/dev/nacx/dayplan/sync/BackgroundTest.kt#L91) | A background run pulls the hub's task; the job is 15 min, connected network |
| [AC-20](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/android/app/src/androidTest/java/dev/nacx/dayplan/sync/BackgroundTest.kt#L107) | The job follows the pairing; a removed device's run cancels it |
| [AC-21](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/test/acceptance/android-sync/triggers_test.go#L103) | With the hub hanging, a pass ends within its deadline and records the failure |
| [AC-22](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/test/acceptance/android-sync/triggers_test.go#L163) | Unpaired means no sync request, no NSD, no job |
| [AC-23](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/android/app/src/test/java/dev/nacx/dayplan/sync/SyncViewModelTest.kt#L197) | Status wording on the page and header follows the core live |
| [AC-24](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/android/app/src/androidTest/java/dev/nacx/dayplan/sync/SyncScreenTest.kt#L82) | A day of failures marks the entry (and TalkBack says so) |
| [AC-25](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/test/acceptance/android-sync/triggers_test.go#L202) | A removed device stops syncing and offers Pair again, tasks kept |
| [AC-26](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/test/acceptance/android-sync/triggers_test.go#L244) | Sync now runs or joins one pass |
| [AC-27](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/test/acceptance/android-sync/triggers_test.go#L298) | Unpair confirms in place and keeps every task |
| [AC-28](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/android/app/src/test/java/dev/nacx/dayplan/sync/NsdBrowserTest.kt#L67) | Local network access is asked only on Android 17+ when pairing starts |
| AC-29 | Opening never waits on sync |
| [AC-30](https://github.com/nacx/dayplan/blob/d256ddcedcbaa860c729a099fb9119250e16c9b2/android/scripts/check-apk.sh#L69) | The debug seed receiver is gone |

AC-29 is covered by debug StrictMode across every instrumented test plus a manual cold-start comparison; AC-28's prompt/deny/Allow flow and AC-6's real denial were checked by hand on an Android 17 emulator (revoking a permission kills the instrumented process); NSD with a real hub and scanning with a real camera are checks on a phone.

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
