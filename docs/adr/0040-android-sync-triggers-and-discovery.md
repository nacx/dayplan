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


# 40. Android sync: the app decides when, NsdManager finds the hub, pairing by QR code on the phone

**Status:** accepted (2026-12-20); amends [0038](0038-android-composition-and-build.md) (the bridge
gains a Kotlin `NsdDiscoverer` in `Open`, `SyncNow` and `ParseLink`) and
[0030](0030-sync-transport-and-pairing.md) (Android 17's local network permission; how the phone's
triggers run); refined by [0042](0042-android-reminder-delivery.md): bounded in-process streams may run
during a background run (a reminder wake-up, the sync job's pass)

**Context.** ADR 0030 makes the phone a replica that syncs when the app comes to the foreground, a
couple of seconds after local writes, and about every 15 minutes in the background, finds the hub
on the home network with NsdManager, and pairs by scanning the hub's QR code. ADR 0038 wired the sync
client and `SyncControlService` into the bridge but left the phone idle: nothing started the loop,
nothing scheduled a background run, and the client had no discoverer. Three things only Go can do
safely were missing on the bridge: a pass bounded by a real deadline (Kotlin can't stop a blocked
gomobile thread), a way to feed NsdManager's answers to the client, and parsing a pairing link for
display. Android 17 (API 37, the app's target) also gates every local network connection, pairing
over Wi-Fi included, behind the `ACCESS_LOCAL_NETWORK` runtime permission, not only discovery.

**Decision.**
- **Kotlin decides when; Go syncs.** A process-scoped `SyncDriver` follows the core's sync status
  only while the app is in the foreground (ProcessLifecycleOwner): paired, it starts the Go loop
  (a pass at once, Watch, local writes pushed a moment later) and schedules the background job;
  unpaired or removed, it stops the loop and cancels the job. Leaving the foreground stops the loop
  and the status stream; work in flight is cancelled and retried at the next trigger. Nothing streams
  in the background.
- **One bounded pass for Sync now and the background job.** `Core.SyncNow(timeoutMs)` runs a pass
  under a Go deadline, or, while the loop runs, waits for the loop's next pass (`Attempt`). It maps
  outcomes to fixed messages (not paired, not authorized, timed out, closed). The sync client never
  runs two passes at once: a ctx-aware token is taken before the progress is read, and `Start`
  cancels a `SyncOnce` in flight so the foreground loop takes over at once.
- **The background job is WorkManager periodic work** (unique `dayplan-sync`, 15 minutes, connected
  network): one `SyncNow` of at most 60 s on the process's one core when the app isn't in the
  foreground, always reporting success (no retry storm); a removed device cancels the job.
  WorkManager initializes on demand, off the main thread.
- **NsdManager answers the client's discovery.** `Open` takes a Kotlin `NsdDiscoverer` (nil: none),
  adapted to `syncclient.Discoverer`: the session's bound becomes the Kotlin call's timeout, a
  cancelled call returns at once, and `host:port` lines become `https://` URLs in Go. The Kotlin
  side browses only during a call, matches the TXT `fp` to the pinned fingerprint, prefers IPv4, and
  answers nothing without local network access. Answers are untrusted: the pinned certificate is
  checked before the token is sent. The advertisement's names live in `synclink`, shared with the
  hub.
- **Pairing on the phone** goes through the existing `JoinWorker`: by scanning the QR code (CameraX
  and ZXing on device, no Google Play services), by pasting the link, or by opening a `dayplan://`
  link from another app, which only fills the field: the user presses Pair. `ParseLink` shows the
  link's addresses with Go's parser, never its code or key. Hub RPCs still answer
  FAILED_PRECONDITION on the phone.
- **Permissions are asked by user actions only:** the camera on Scan; on Android 17+, local network
  access when pairing starts (Scan or Paste). A denial still lets pairing try addresses outside the
  local network (Tailscale) and explains the failure with Allow; nothing is asked from the
  background. The sync key and device token stay in the app-private database, as on the Mac.
- **Status** is the core's: a glyph at the end of Today's date row, tinted by the status tone, with
  the Mac's attention dot after a day of failures or once removed; the sync page words the status
  like the Mac's sync panel. No Android notification.

**Alternatives.**
- *Kotlin bounds a pass with `withTimeout`:* it can't stop a blocked gomobile thread.
- *A `SyncNow` RPC in `SyncControlService`:* a proto change only the phone needs; the bridge already
  owns the loop's lifecycle.
- *Starting the loop while unpaired, so pairing's kick runs the first pass:* a DB poll every 2 s on
  every unpaired phone.
- *NsdManager's system picker (no permission):* a dialog per discovery, and background runs could
  never reach the hub.
- *ML Kit barcode scanning:* its Play-services artifact needs Google Play services (ADR 0030).
- *Parsing the link in Kotlin:* a second copy of a product rule (ADR 0028).

**Consequences.**
- The phone syncs when opened, while open, and about every 15 minutes in the background when a
  network exists; Doze batches the background runs. Battery on a real phone is still to be measured
  (ADR 0028's open gate).
- NSD discovery and the camera scan can't be exercised on the emulator; they are human checks on a
  phone with the Mac hub. The instrumented tests pair with a host test peer (`make android-peer`).
- A standalone `dayplan-sync` doesn't advertise over mDNS: the phone reaches it by its link's
  addresses.
