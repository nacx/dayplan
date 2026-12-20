## Reviewer: security
## Scope checked
I reviewed diff 760e9e3..0eede0e against the spec's Security & privacy section, settled.md and stacks/go.md Security. There is no Kotlin stack file. I mapped five trust boundaries:
- **The exported VIEW intent filter:** dayplan://pair and dayplan://setup links opened from any app (MainActivity.take, SyncViewModel.fillFromLink and pair).
- **The paste and QR inputs:** PasteLink, the scanned() path, CameraQrSource and decodeQr.
- **NSD answers:** NsdBrowser and PlatformBrowser on the Kotlin side, mobile/bridge/nsd.go nsdAdapter and nsdURLs, and the syncclient session's maxDiscovered cap and DiscoveryTimeout.
- **Bridge entry points:** SyncNow (timeout clamped), ParseLink (the LinkInfo it returns carries no code or key) and the syncErr mapping.
- **Build, manifest and test surfaces:** manifest permissions, the debug network_security_config, the WorkManager startup provider change, the new Gradle dependencies, and the test/androidpeer host peer.

I grepped every Log call in android/.../sync, core/Streams.kt and core/GoCore.kt: none logs the link, code, sync key or token. Review was read-only and I ran nothing.

What holds:
- A link never pairs by itself. fillFromLink only fills the field, and both fillFromLink and pair() refuse while paired (AC-8 and AC-9).
- NSD answers only add https candidates. The session caps them at 4, the early stop waits for a matching TXT fingerprint, and the pinned TLS check still guards every address.
- The cleartext exception is debug-only and limited to 10.0.2.2.
- CAMERA and ACCESS_LOCAL_NETWORK are requested only from user actions.
- Camera frames stay in memory.
- All new dependencies (CameraX 1.6.2, ZXing 3.5.3, WorkManager 2.11.2, lifecycle-process 2.11.1) are pinned to exact versions, are maintained, and are each needed by the design.

## Findings
### SEC-1 [minor] The androidpeer test peer serves an unauthenticated control API and its worker on every interface
- Where: /Users/nacx/src/git-worktrees/dayplan-android-sync/test/androidpeer/main.go:83 and :92 (`net.Listen("tcp", fmt.Sprintf(":%d", port))`, `http.Server{Addr: fmt.Sprintf(":%d", control)}`); routes at :186-196
- Rule: stacks/go.md Security, plus the principle that unsafe defaults are a finding.
- Evidence: While a developer runs the instrumented tests, anyone on the same Wi-Fi can reach the control API on port 7544:
  - `GET /link` mints a fresh pairing code and returns a link carrying that worker's sync key.
  - `POST /add`, `/revoke`, `/clear` and `/hang` change the worker's state.
  
  This lets a LAN principal pair with the throwaway test worker or disrupt a test run. The impact is bounded: the data is test data in a temp dir, and it is a dev-only binary. Binding to all interfaces isn't needed either: the emulator's 10.0.2.2 maps to the host's loopback, so a 127.0.0.1 bind still serves the emulator.
- Fix: Listen on `127.0.0.1:<port>` for both the worker and the control API. If you keep a flag to widen it (for example `-bind`), make loopback the default.

### SEC-2 [minor] The paste field holding the sync key doesn't opt out of keyboard suggestions and learning
- Where: /Users/nacx/src/git-worktrees/dayplan-android-sync/android/app/src/main/java/dev/nacx/dayplan/sync/PasteLink.kt (the `BasicTextField`, which sets no `keyboardOptions`)
- Rule: spec.md "Security & privacy considerations": the pairing link "is never logged, never persisted except as the resulting pairing".
- Evidence: The field takes the full link, including the sync key and the one-time code, with default keyboard options. Autocorrect and the IME's personalised learning stay on, so a keyboard may keep fragments of a link the user types or edits in its user dictionary or history. Pasted text already passes through the clipboard, so this is defense in depth only. To confirm, check whether the target IME (Gboard) records committed text when the field doesn't set IME_FLAG_NO_PERSONALIZED_LEARNING.
- Fix: Set `keyboardOptions = KeyboardOptions(autoCorrectEnabled = false, keyboardType = KeyboardType.Uri, capitalization = KeyboardCapitalization.None)`. Also add the no-personalised-learning IME flag through `PlatformImeOptions`, or use a `KeyboardType` that implies it, if the Compose version exposes one.

## Learnings candidates
- A dev or test helper that serves secrets or mutating endpoints (like the test/androidpeer control API) binds to loopback by default; the Android emulator reaches the host's loopback through 10.0.2.2, so all interfaces is never needed for AVD tests.
- Kotlin/Android has no stacks/kotlin.md Security section. Candidates for one: IME learning flags on secret-bearing text fields, `android:exported` together with intent-filter data validation, permission requests only from user actions, and network_security_config limited to debug builds.
