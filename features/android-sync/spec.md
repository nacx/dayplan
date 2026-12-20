# Android sync (QR pairing, NSD discovery, sync triggers, status)
Source: mobile roadmap feature 11 (added by android-skeleton's settled roadmap gap), ADR 0030 · Size: large · Format: full

## Problem
The Android app has a full local replica (android-skeleton, android-today) and the Go sync client is
wired into the bridge, but nothing on the phone ever pairs or syncs. A fresh install shows an empty
day unless a developer runs the debug seed. The phone has to become a syncing replica of the Mac hub
(or of a standalone worker): pair by scanning the Mac's "Pair a device" QR, find the worker on the home
network, sync at battery-friendly moments, and show quietly when it last synced.

## Goals
- Pair the phone with a worker from a pairing link: by scanning the QR, pasting the link, or tapping a
  `dayplan://` link. Setup links make the phone the first device of a standalone worker.
- Find the worker in ADR 0030's order: last address that worked → NSD (`_dayplan-sync._tcp`, matched
  by certificate fingerprint) → the link's addresses (LAN, manual) → Tailscale. Discovery runs only
  when a sync is about to happen.
- Sync when the app comes to the foreground, live while it is in the foreground (including a few
  seconds after local writes), and about every 15 minutes in the background through WorkManager on any
  connected network. No push notifications, no Google services.
- Show sync quietly: a sync entry in Today's header (set up / last synced / attention mark) opening a
  sync screen with status, "Sync now", and unpair. A notice only after more than a day of failures,
  in-app only.
- Remove android-today's debug-only seed.

## Non-goals
- Editing tasks on the phone (feature 12), alarms (13), end-to-end encryption of values (18: the key
  is carried and stored now), a cloud worker (19).
- Hub mode on the phone, listing or revoking devices from the phone, showing a pairing QR on the phone
  (a phone can't create pairing links in this feature).
- Keystore wrapping of the sync key and device token (deferred to feature 17, like the Mac).
- Android OS notifications of any kind; FCM or any Google Play services dependency.
- Pull-to-refresh on Today; a continuous background connection; continuous NSD browsing.
- Editing the device name (the phone registers with its model name, as android-skeleton set).
- Battery measurement on a real phone (ADR 0028's open gate; no device). The design stays conservative.

## Users & scenarios
- **First pairing at home.** The user opens "Pair a device" on the hub Mac, opens the phone's sync
  screen from Today, scans the QR, and within seconds the phone shows the Mac's tasks.
- **Daily use.** The user opens the app on the way to work (off the home network): the phone tries,
  fails quietly, and shows today's data with "Offline · last synced 2 h ago". Back home, opening the
  app (or the next background run) syncs it.
- **Hub moved address.** The Mac's DHCP address changed; the phone finds it again over NSD.
- **Standalone worker.** A home server runs `dayplan-sync`; the user pastes its setup link on the phone,
  which becomes the worker's first device and creates the sync key. The phone can't create pairing
  links, so until a device that can (a Mac) joins with a link of its own, the phone is the worker's
  only device.
- **Phone revoked on the hub.** The phone stops syncing, says it was removed, and offers to pair again.
- **Phone left in a drawer.** Background runs keep it near-current while a network exists; after more
  than a day without a successful sync the next app open shows the attention mark.

## Behavior

### Sync entry in Today's header
- Today's header gains one quiet sync entry, always present once the core is ready (not while
  starting, not in the core-failed state). Its exact look comes from the design's 3 options,
  consistent with android-today's option A "Desk list".
- What it says, from the sync status (the same rules as the Mac's status line):
  - unpaired: an invitation to set up sync (e.g. "Set up sync");
  - paired, synced: last synced, relative ("Synced 5 min ago"); may be shown as a glyph with the text
    on the sync screen if design prefers, but the attention mark is always visible in the header;
  - paired, offline, not yet a day: quiet offline wording ("Offline · last synced 2 h ago");
  - attention (failing more than a day, or this device removed): an attention mark on the entry.
- Tapping the entry opens the sync screen. The entry is a TalkBack button whose description includes
  its status (and "needs attention" when marked).
- The entry follows status changes live while visible (a pass completing updates it without action).

### Sync screen
- One screen, opened from the header entry (or from a `dayplan://` link). Back returns to Today.
- **Unpaired**: explains in one line what pairing does, and offers **Scan QR code** and **Paste link**.
- **Paired**: shows
  - the status line and its secondary line, with the same wording as the Mac (`statusLine`): "Synced
    <relative>", "Offline · last synced <relative>" / "Changes are kept and sync when the hub is back.",
    "Waiting for first sync", "N changes waiting", "Not synced since <short date>" / "Not synced yet"
    with the last error as the reason (attention), "This device was removed from sync";
  - **Sync now**: runs one pass right away (discovery included). While it runs, the action shows it is
    in progress (no modal, no spinner over the screen); when it ends the status line reflects the
    outcome. A pass already running is not doubled: the press joins it.
  - **Unpair**: confirmed in place (no modal dialog); unpairing stops sync, forgets the pairing, the
    device token and the sync key, cancels background runs, and keeps every local task. The screen then
    shows the unpaired state.
  - When local network access is denied (Android 17+ only): a quiet hint that dayplan can't reach
    the Mac on this network and only tries addresses outside it (such as Tailscale), with Allow.
- **Removed (unauthorized)**: "This device was removed from sync", with **Pair again**, which unpairs
  (keeping tasks) and shows the pairing choices.

### Pairing
- **Scan**: opens the camera viewfinder in place (on the sync screen, not a separate app). The camera
  permission is requested only when the user taps Scan, and the camera runs only while the viewfinder
  is shown. The first QR that holds a `dayplan://pair` or `dayplan://setup` link is used; a QR with
  anything else shows "This QR code isn't a dayplan pairing code" and keeps scanning. Cancel/back
  closes the viewfinder.
  - Camera permission denied (or permanently denied): the screen says the camera isn't available and
    offers Paste link (and a way to the app's settings when permanently denied). Pairing never requires
    the camera.
- **Paste**: a text field accepting the link (whitespace ignored, up to the link format's 4096 bytes),
  with Pair. The clipboard is read only when the user pastes.
- **Tap a link**: opening a `dayplan://pair?…` or `dayplan://setup?…` link on the phone (from a
  message, a note, a browser) opens dayplan on the sync screen with the link filled in, showing the
  hub's addresses from the link, and waits for the user to press Pair (a link never pairs on its own).
  Opening a link while already paired doesn't pair: the screen says the
  phone is already paired and must be unpaired first.
- **Joining** sends the link to the core (the existing JoinWorker). While joining, the Pair action
  shows progress in place; on success the screen switches to Paired and the first sync starts
  immediately (the core resets the cursor and pushes the phone's full state, then pulls everything,
  as the sync client already does). On failure the reason is shown in place, with the Mac's wording
  (`joinError`):
  - not a dayplan link (INVALID_ARGUMENT);
  - code expired, already used or wrong (PERMISSION_DENIED): "ask for a new code on your Mac";
  - worker unreachable or certificate mismatch (UNAVAILABLE): try on the same network as the hub;
  - already paired (FAILED_PRECONDITION).
  The pasted text is kept so the user can retry; a scanned link failure returns to the choices.
- **Local network access (Android 17+ only).** On Android 17 and later every connection to the local
  network (LAN addresses, `.local` names, NSD) needs the `ACCESS_LOCAL_NETWORK` runtime permission. It
  is requested when pairing starts (on Scan or Paste, before any join call), with a one-line reason
  ("to reach dayplan on your Mac over Wi-Fi"). If denied, pairing still tries (a Tailscale address may
  answer); if it then fails, the error says local network access is off, with Allow. On Android 16 and
  earlier nothing is asked (the platform grants LAN access with INTERNET). It is never requested from
  the background job. *(Amended at design: the platform gates all LAN traffic, not only NSD.)*
- The device registers with the phone's model name (android-skeleton), "Android phone" if unknown.

### Discovery
- Every sync attempt (foreground, Sync now, background) reaches the worker by trying, in order: the last
  address that worked; addresses found over NSD for `_dayplan-sync._tcp` whose TXT `fp` matches the
  pinned fingerprint (others are ignored, whatever their name); the pairing link's addresses (LAN,
  `.local`, manual, Tailscale, in the link's order). The pinned certificate and device token apply to
  every address.
- NSD browses only during an attempt that reaches the NSD step, for at most a few seconds (the sync
  client's existing 3 s discovery window), and stops as soon as a matching service is resolved or the
  window ends. There is no browsing while idle, in the background between runs, or while unpaired.
- An address found by NSD that works becomes the "last address that worked" for the next attempt.
- Without local network access (Android 17+, denied or revoked), no LAN address can be reached (last
  address, NSD, the link's LAN and `.local` addresses); the attempt still tries the other addresses
  (Tailscale). With no Wi-Fi, NSD finds nothing and the attempt goes on with the link's addresses.

### Triggers
- **Foreground**: when the app comes to the foreground while paired, sync starts: one pass right away,
  then live while the app stays in the foreground (the Go loop with its Watch stream; local writes are
  pushed a couple of seconds after they happen). When the app leaves the foreground, the live loop and
  its Watch stream stop within a few seconds; work in flight is cancelled and retried at the next
  trigger (sync is idempotent). *(Amended at design: the sync client's Stop cancels, it doesn't drain.)*
- **Background**: while paired, a periodic WorkManager job runs about every 15 minutes (the platform
  minimum, subject to Doze/standby batching) with a "connected network" constraint. Each run does one
  pass and ends; it gives up after at most 60 s. It doesn't run a pass while the app is in the
  foreground (the live loop covers it). It survives app restarts and device reboots; it is scheduled on
  pair and on app start when paired, and cancelled on unpair or when the device is removed
  (unauthorized).
- **After pairing**: the first pass starts immediately (see Pairing).
- **Unpaired**: no sync, no job, no network, no NSD.
- **Unauthorized**: once the worker answers UNAUTHENTICATED, nothing retries (the client parks); the
  status says the device was removed until the user pairs again.
- Opening the app never waits on sync: Today shows local data at once (tenet: never wait), and the
  first screen's budget from android-today is unchanged.

### Remote changes on screen
- Changes pulled by any pass (foreground, Sync now, background) show on Today live if it is visible,
  through the existing day view (android-today), with no extra action.

### Debug seed removal
- android-today's debug-only seed (receiver, seed code, debug manifest entry, README section) is
  removed. android-today's AC-21 is retired (struck through in its acceptance README).

## Acceptance criteria
Tests that need a worker use the real worker package with TLS in the test (Go side) or a test worker
reachable from the emulator (Android side); design decides the harness.

- **AC-1** Header sync entry, unpaired
  Given a fresh install with the core ready
  When Today is shown
  Then the header shows the sync entry inviting to set up sync, no attention mark, and tapping it opens
  the sync screen in its unpaired state with Scan QR code and Paste link.
- **AC-2** Pair by pasting a pairing link
  Given an unpaired phone and a fresh pairing link from a worker that already holds tasks for today
  When the link is pasted (with surrounding whitespace) and Pair is pressed
  Then the sync screen shows the paired state, and within 10 s Today lists the worker's tasks for today
  and the header shows "Synced …".
- **AC-3** Pairing pushes the phone's existing data
  Given an unpaired phone with local tasks (collapse state changed on one) and a worker with other tasks
  When the phone pairs
  Then within 10 s a second replica paired with the same worker sees the phone's tasks and the phone
  sees the second replica's tasks.
- **AC-4** Pair by scanning
  Given an unpaired phone whose camera (or test camera source) shows a QR encoding a valid pairing link
  When the user taps Scan QR code and grants the camera permission
  Then the phone pairs as in AC-2 without further input, and the camera is released once the QR is read.
- **AC-5** Scanning a non-dayplan QR
  Given the viewfinder is open
  When it reads a QR with any other content (a web URL, plain text)
  Then it shows "This QR code isn't a dayplan pairing code", keeps scanning, and makes no join call.
- **AC-6** Camera permission denied
  Given an unpaired phone
  When the user taps Scan QR code and denies the camera permission
  Then the sync screen says the camera isn't available and offers Paste link; when permanently denied
  it also offers opening the app's settings; pasting still pairs.
- **AC-7** Camera only while scanning
  Given the camera permission granted
  When the sync screen is shown without the viewfinder, after the viewfinder is cancelled, and after a
  successful scan
  Then the camera is not in use; the app never requests the camera permission except on a Scan tap.
- **AC-8** Pair by tapping a dayplan:// link
  Given an unpaired phone (app running or not)
  When a `dayplan://pair?…` link is opened from another app
  Then dayplan opens on the sync screen with the link filled in and the link's addresses shown, makes
  no join call until Pair is pressed, and then pairs as in AC-2.
- **AC-9** A link while already paired
  Given a paired phone
  When a `dayplan://pair?…` link is opened, or pasted
  Then the phone doesn't pair or change its pairing, and the sync screen says it is already paired and
  must be unpaired first.
- **AC-10** Setup link makes the phone the first device
  Given a standalone worker with no devices and its setup link
  When the setup link is pasted on an unpaired phone
  Then the phone pairs, holds a sync key, and its local tasks reach the worker within 10 s.
- **AC-11** Join failures are explained in place
  Given an unpaired phone
  When Pair is pressed with (a) text that isn't a dayplan link, (b) a link whose code was already used,
  (c) a link whose addresses are all unreachable, (d) a link whose fingerprint doesn't match the worker
  Then the screen shows, in place, (a) not a dayplan link, (b) the code expired or was used and to ask
  for a new one on the Mac, (c)/(d) the hub couldn't be reached and to try on the same network; the
  phone stays unpaired and the pasted text stays in the field.
- **AC-12** Discovery finds a moved hub over NSD
  Given a phone paired with a worker whose link addresses and last working address no longer answer,
  and the worker advertised over NSD as `_dayplan-sync._tcp` with the matching `fp` at a new address
  When a sync attempt runs
  Then the attempt succeeds through the advertised address, and the next attempt uses that address
  first.
- **AC-13** Discovery ignores other workers
  Given a phone paired with worker A, and only worker B (different fingerprint, same service type, even
  the same instance name) advertised over NSD, while A's addresses don't answer
  When a sync attempt runs
  Then no request carrying the phone's token reaches B, and the status is offline.
- **AC-14** Discovery is bounded and only on demand
  Given a paired phone
  When the app is idle in the foreground between attempts, in the background between job runs, or
  unpaired
  Then no NSD browse is active; during an attempt, browsing stops within the discovery window (3 s) or
  as soon as a matching service resolves.
- **AC-15** Address order
  Given a paired phone whose last working address, an NSD-advertised address and the link's addresses
  all answer
  When a sync attempt runs
  Then it is served by the last working address; when that stops answering, by the NSD address; when
  NSD finds nothing, by the link's addresses in their order.
- **AC-16** Foreground sync
  Given a paired phone in the background, and a task added on the worker by another replica
  When the app comes to the foreground
  Then the task appears on Today within 5 s, and while the app stays in the foreground a further task
  added by the other replica appears within 5 s without user action.
- **AC-17** Local writes sync from the foreground
  Given a paired phone in the foreground
  When a task is collapsed (the phone's one write today)
  Then the other replica sees the collapse within 5 s.
- **AC-18** Leaving the foreground stops the live connection
  Given a paired phone in the foreground with a live sync connection
  When the app goes to the background
  Then within 5 s no Watch stream is open and no further sync request is made until the next trigger.
- **AC-19** Background periodic sync
  Given a paired phone with the app in the background
  When the periodic job runs (forced in the test)
  Then it runs one pass (pulls the worker's new tasks into the DB, pushes pending local writes) and
  completes; the job is periodic (~15 min) with a connected-network constraint, and exists only while
  paired.
- **AC-20** Background job lifecycle
  Given a paired phone
  When the app process restarts, then the job is still scheduled; when the user unpairs, or the worker
  answers UNAUTHENTICATED, then the job is cancelled; when the phone pairs again, then it is scheduled.
- **AC-21** Background run bounded and offline-quiet
  Given a paired phone whose worker is unreachable
  When the job runs
  Then it ends within 60 s, reports success to WorkManager (no retry storm), records the failure in the
  sync status, and shows nothing to the user.
- **AC-22** Unpaired means no network
  Given an unpaired phone
  When the app comes to the foreground, stays there, and goes to the background
  Then no sync request, NSD browse or periodic job happens.
- **AC-23** Status on the sync screen and header
  Given a paired phone
  When the status is, in turn: synced 5 minutes ago; synced with 3 changes waiting; offline for 2 hours
  after a success; never synced yet
  Then the sync screen shows "Synced 5 min ago" (wording per the Mac's relative time), "3 changes
  waiting", "Offline · last synced 2 h ago" with "Changes are kept and sync when the hub is back.",
  "Waiting for first sync"; the header shows the quiet status with no attention mark; status changes
  update both without user action.
- **AC-24** More than a day failing
  Given a paired phone whose last successful sync was more than 24 h ago and whose attempts since have
  failed
  When Today is shown
  Then the header entry carries the attention mark (announced by TalkBack), and the sync screen shows
  "Not synced since <short date>" with the last error as the reason; no Android notification is posted.
  After the next successful pass the mark disappears.
- **AC-25** Removed from sync
  Given a paired phone revoked on the worker
  When a sync attempt runs
  Then the header carries the attention mark, the sync screen says "This device was removed from sync"
  with Pair again, no further sync request is made by any trigger, local tasks remain; Pair again
  returns to the unpaired choices with the tasks kept.
- **AC-26** Sync now
  Given a paired phone in the foreground and a task added on the worker by another replica after the
  last pass
  When Sync now is pressed
  Then the action shows it is in progress in place, the task appears on Today within 5 s, and the status
  line updates; pressing it again while a pass runs doesn't start a second pass.
- **AC-27** Unpair keeps tasks
  Given a paired phone with synced tasks
  When the user presses Unpair and confirms in place
  Then the screen shows the unpaired state, the header invites to set up sync, every task remains on
  Today, no further sync request or job run happens, and the pairing, token and key are gone (a new
  pairing link is needed to sync again). Cancelling the confirmation changes nothing.
- **AC-28** Local network access asked when pairing starts *(amended at design)*
  Given Android 17 or later and no local network access granted
  When the user taps Scan QR code or Paste link
  Then `ACCESS_LOCAL_NETWORK` is requested before any join call (never from the background job); if
  denied and the join then fails as unreachable, the error says local network access is off and offers
  Allow; a paired phone without the permission shows the hint with Allow on the sync screen and keeps
  trying non-local addresses. On Android 16 or earlier nothing is requested.
- **AC-29** Opening never waits on sync
  Given a paired phone whose worker is unreachable (connections hang)
  When the app is opened
  Then Today's first screen meets android-today's budget (≤ 100 ms after core ready) and the main thread
  never blocks on sync (StrictMode).
- **AC-30** Debug seed removed
  Given the debug build
  When the former seed command (`adb shell am broadcast -n dev.nacx.dayplan.debug/dev.nacx.dayplan.debug.SeedReceiver`)
  is run
  Then nothing is added (the receiver doesn't exist), and the README no longer documents it.

## Edge cases & errors
| Case | Behavior | AC |
|---|---|---|
| Not a dayplan link (paste, QR) | in-place message, nothing sent / keep scanning | AC-11, AC-5 |
| Code expired / used | "ask for a new code on your Mac", stay unpaired | AC-11 |
| Hub unreachable or fingerprint mismatch at pairing | try on the same network, stay unpaired | AC-11 |
| Link opened while paired | refuse, unpair first | AC-9 |
| Setup link | phone becomes first device with a new key | AC-10 |
| Camera denied / permanently denied | paste fallback (+ settings) | AC-6 |
| Local network access denied (Android 17+) | pairing over LAN fails with Allow; paired: non-local addresses only, hint | AC-28 |
| Hub address changed | NSD by fingerprint | AC-12 |
| Another worker on the LAN | ignored by fingerprint | AC-13 |
| Off home network | quiet offline, retried at the next trigger | AC-21, AC-23 |
| Failing > 24 h | attention mark + "Not synced since" | AC-24 |
| Device revoked (UNAUTHENTICATED) | park, mark, Pair again, job cancelled | AC-25, AC-20 |
| Sync now while a pass runs | joins it, no second pass | AC-26 |
| Unpair cancelled | nothing changes | AC-27 |
| Worker hangs at app open | Today not delayed | AC-29 |
| Background run, no network | WorkManager doesn't start it (constraint) | AC-19 |
| Background run, network but hub unreachable | ends ≤ 60 s, no retry storm | AC-21 |
| Pasted link > 4096 bytes | rejected as not a dayplan link (format limit) | AC-11 |
| Core failed to open | no sync entry, no sync, no job run (job exits) | Behavior (unit test in design) |
| Process killed during a background pass | next trigger resumes (sync client is idempotent) | out of scope to test (sync-client guarantees) |
| Pull changes many tasks while Today visible | shown live via the day view | Behavior (covered by android-today AC-14 path) |

## Open questions
None. Deferred: Keystore wrapping of secrets (feature 17); battery measurement on a real phone (ADR
0028 open gate, human check when a device exists).

## Rollout & migration
- Additive app update: existing installs start unpaired (no pairing exists on the phone today) and
  show the set-up entry. No data migration on the phone. No change on the Mac or worker.
- If design needs a bridge addition (the NSD discoverer seam into the Go client), it is additive to
  the gomobile API; no proto change is expected (if one is added it is additive, `make breaking
  BREAKING_BASE=origin/mobile`).
- New Android permissions: camera (runtime, on Scan only), network state (normal), and
  `ACCESS_LOCAL_NETWORK` (runtime on Android 17+, requested when pairing starts; on Android ≤ 16 the
  platform grants LAN access with INTERNET and nothing is requested). No
  POST_NOTIFICATIONS. New dependencies must not pull Google Play services (ADR 0030).
- The debug seed is removed; manual testing pairs with a Mac or a test worker (README updated).

## Observability & success metrics
Logcat tag `dayplan` (no log file), never logging the link, code, key, token or task values:
- pairing started (via scan/paste/link) / succeeded (device ID) / failed (code);
- sync trigger fired (foreground / sync-now / background) and the pass outcome (ok, offline, unauthorized);
- live loop started / stopped (foreground transitions);
- NSD browse started / matched (address) / no match / stopped (and permission missing);
- background job scheduled / cancelled / run result;
- unpaired.
Success: a phone paired at home shows the Mac's tasks within 10 s of pairing; opening the app on the
home network shows the Mac's latest within 5 s; zero sync activity while unpaired.

## Security & privacy considerations
- The pairing link carries the sync key and a one-time code: it is never logged, never persisted
  except as the resulting pairing (token, fingerprint, addresses, key in the app-private DB in
  `noBackupFilesDir`, excluded from backup and device transfer, as today). The paste field is cleared
  after a successful pair.
- The `dayplan://` intent filter accepts links from any app: a link only pairs when the phone is
  unpaired, and pairing pins the fingerprint in the link (a malicious link could pair an unpaired phone
  with an attacker's worker, pushing the phone's local data there). So a tapped link only fills the
  field and shows its addresses; the user must press Pair (AC-8), and it never changes an existing
  pairing (AC-9).
- NSD answers are untrusted: they only add candidate addresses; the pinned fingerprint (TLS) and token
  guard every connection; the token is never sent to a worker whose certificate doesn't match (AC-13).
- Camera frames are processed on device only, kept in memory, never stored or sent.
- The security specialist reviews this feature (secrets, intent filter, permissions, network).
