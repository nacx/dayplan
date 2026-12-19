# Mac as sync hub, QR pairing and discovery
Source: ADR 0030 (hub mode, pairing, discovery), mobile roadmap feature 7 · Size: large · Format: full

## Problem
Sync works end to end (worker #70, client #71), but turning it on takes a standalone worker and
`dayplan sync pair` with a hand-copied URL, fingerprint and code. Nothing runs the worker inside the
Mac app, nothing advertises it on the network, and nothing shows the user whether sync works, which
devices are paired, or how to add the phone (which will scan a QR code).

## Goals
- The Mac app can **be the hub**: it embeds the sync worker, is its own first replica, and serves
  other devices while the app runs (window closed included, ADR 0016).
- The Mac app can instead **join an existing worker** (another Mac hub or a standalone
  `dayplan-sync`) by pasting one link.
- Any paired Mac can **pair another device** by showing a QR code and the same content as a
  copyable link: worker addresses, certificate fingerprint, a one-time pairing code and the sync key.
- The hub **advertises** itself over mDNS/Bonjour; the Go sync client **finds** a worker on the LAN
  when its known addresses fail.
- The hub Mac **lists and revokes** devices, with each device's last-seen time.
- **Quiet status**: the app shows when this Mac last synced; only a failure streak over a day draws
  attention, in the app.

## Non-goals
- Android (feature 9+); it will scan the QR / read the link defined here.
- End-to-end encryption of values (feature 17): the sync key is created, stored and carried, but
  values stay plaintext (key ID 0). Key rotation, recovery codes.
- Reminders hold across devices (feature 8); cloud workers (feature 18).
- Keychain storage of the key (revisit in feature 17).
- Listing or revoking devices from a non-hub device; new device-management RPCs.
- A Tailscale CLI/API integration (only interface-address detection).
- Registering a URL scheme so the link opens the app; scanning QR codes on the Mac.
- Keeping the hub reachable while the Mac sleeps or the app is quit.
- Removing the `dayplan sync pair | status | unpair` CLI (it stays and must stay consistent with the UI).

## Users & scenarios
- **S1 – Mac + phone (main case).** The user opens the sync panel on the Mac, chooses "Make this Mac
  the hub", then "Pair a device"; later the phone scans the QR.
- **S2 – Two Macs.** Mac A is the hub. On Mac A the user copies a pairing link; on Mac B they choose
  "Join an existing worker" and paste it. Both datasets merge (existing client behavior).
- **S3 – Home server.** The user runs `dayplan-sync` on a server, copies the setup link it prints and
  pastes it into "Join" on the Mac, which becomes the first device and creates the sync key.
- **S4 – Lost phone.** On the hub Mac the user revokes the phone; it can no longer sync.
- **S5 – Moving the hub.** The user resets sync on a Mac to join a different worker.

## Behavior

### Sync panel and states
The app gains a sync entry point where status already lives (exact placement, glyph and layout are
chosen from 3 visual options at the design phase). It opens an in-place panel (no window, no modal
sheet). What the panel shows depends on this Mac's **sync role**:

| Role | How it's reached | Panel shows |
|------|------------------|-------------|
| **Off** (unpaired) | default; after Reset sync | two choices: *Make this Mac the hub*, *Join an existing worker* |
| **Hub** | *Make this Mac the hub* | status, *Pair a device*, devices list, hub settings (port, manual addresses), *Stop hub* / *Start hub*, *Reset sync* |
| **Joined** | *Join* with a pairing or setup link; or `dayplan sync pair` on the CLI | status, *Pair a device*, *Reset sync* |

The panel reflects changes made from the CLI (`dayplan sync pair | unpair`) within ~5 s, without a
restart.

### Status line
One line, everywhere the role isn't Off:
- syncing normally: "Synced just now" / "Synced 5 min ago" (relative to the last success), plus
  pending local changes when there are any;
- never synced yet: "Waiting for first sync";
- offline / failing for ≤ 24 h: "Offline · last synced <relative>" (no attention styling);
- failing for > 24 h: the entry point shows an attention mark, and the line reads
  "Not synced since <date>: <short reason>";
- not authorized (this device was revoked): "This device was removed from sync" with *Reset sync*;
  the entry point shows the attention mark;
- hub stopped: "Hub stopped"; hub failed to listen: "Can't listen on port <n>: <reason>" with the
  port editable in place.

No OS notification and no modal is ever raised for sync.

### Make this Mac the hub
In one action, with no further input: the app creates the sync key, starts the embedded worker
(its data directory beside the planner database), registers this Mac as the worker's first device,
pairs its own replica with the worker on the loopback address, starts listening on the hub port
(default **7443**, on all interfaces, TLS with the worker's self-signed certificate) and starts
advertising. The role, port, manual addresses and "stopped" flag persist; on later launches the hub
starts by itself unless stopped. The user's existing tasks are pushed to the worker (existing
pairing behavior), so the first device to join receives them.

### Pair a device (Hub or Joined)
Shows a QR code and, under it, the same content as a text **pairing link** with a *Copy* button.
Each time it is opened a fresh pairing code is created (10 min, single use, ≤ 5 outstanding: worker
rules). The view shows when the code expires; after expiry the QR is replaced by an expired state
with *New code*. Closing the view discards the shown code from the UI (it stays valid on the worker
until used or expired).

The pairing link (QR content) is a versioned text payload carrying:
- the worker addresses, in the client's try order: on the hub, every non-loopback LAN address with
  the port, the `<hostname>.local` name, the manual addresses, then a Tailscale address
  (100.64.0.0/10) if the Mac has one; on a joined Mac, the addresses of its own pairing;
- the certificate fingerprint;
- the pairing code;
- the sync key.

A **setup link** has the same format with a setup code instead of a pairing code and **no key**.
The exact encoding is a design decision; it must be printable as one line and fit a QR code a phone
reads easily from a laptop screen.

### Join an existing worker (Off only)
One field: paste a pairing or setup link, then *Join*. Below it, workers found on the LAN via mDNS
are listed by name as a hint ("Found: Studio Mac — ask it for a pairing link"). On *Join* the app
calls `Pair` on the link's addresses (pinned to its fingerprint), stores the pairing and the key
(pairing link) or creates a new key (setup link), and starts syncing; the panel switches to Joined.
Errors are shown in place, the field keeps its text:
- not a dayplan link / unsupported version: "This isn't a dayplan pairing link";
- code expired, used or wrong: "This link has expired or was already used. Ask for a new one.";
- no address answered, or a certificate that doesn't match: "Couldn't reach the worker".

### Devices (Hub only)
Lists every device paired with the hub's worker: name, paired date, **last seen** (relative). This
Mac is listed first as "This Mac" and can't be revoked. Revoking takes an in-place confirmation;
a revoked device disappears from the list, its open streams end within a heartbeat, and its next
call is refused (it then shows "This device was removed from sync"). Empty state (only this Mac):
"No other devices yet" with *Pair a device*.

Last seen is the worker's record of the device's most recent authenticated call, kept with at most
~1 minute of precision. `dayplan-sync devices` prints it too.

### Hub settings, stop, reset (Hub)
- **Port**: editable in place (1024–65535). Applying restarts the listener and the advertisement;
  already paired devices find it through mDNS (and through a manual address that names the port).
- **Manual addresses**: add/remove addresses (host, host:port or https URL; at most 10) included in
  future pairing links, e.g. a MagicDNS name or a DNS name.
- **Stop hub**: stops listening and advertising; worker data, devices, key and this Mac's pairing are
  kept. Other devices go quietly offline. **Start hub** resumes.
- **Reset sync** (Hub or Joined, with an in-place confirmation that names the consequence): this Mac
  unpairs, forgets the key, and (hub) stops and deletes the worker's data and devices; the role
  becomes Off. Local tasks are never deleted.

### Discovery
- The hub advertises `_dayplan-sync._tcp` on its port, instance name = the Mac's name, TXT record
  with the worker ID, the certificate fingerprint and a format version; nothing secret.
- The Go sync client tries addresses in this order: the last address that worked → workers found by
  mDNS whose fingerprint matches the pinned one → the pairing's addresses (LAN, `.local`, manual) →
  the Tailscale address. An mDNS-found address that works becomes the "last working" one.
- mDNS browsing is bounded (a few seconds per attempt) and never blocks other addresses longer than
  that.

### macOS integration
- Info.plist (release and dev) declare `NSLocalNetworkUsageDescription` (a plain sentence on why:
  syncing with your devices on this network) and `NSBonjourServices` = `_dayplan-sync._tcp`;
  `make plist-check` asserts both.
- The Local Network prompt appears only when the user first makes the Mac a hub or joins (never at
  launch for a Mac with sync Off).

### Standalone worker
- `dayplan-sync` prints a setup link on start while no device is registered, and `dayplan-sync
  setup-code` prints it too, alongside the existing code output. Its addresses are the listen port
  with the host's non-loopback addresses (and `--address` values if given).

## Acceptance criteria
Hub, role and persistence
- **AC-1** Make this Mac the hub
  Given a Mac with sync Off and some tasks, When the user chooses *Make this Mac the hub*, Then the
  panel shows the Hub role, the status reaches "Synced …" without further input, the worker listens
  on port 7443 with a self-signed certificate, and a device that pairs with it receives those tasks.
- **AC-2** Hub survives restarts
  Given a hub Mac, When the app quits and launches again, Then the hub serves on the same port with
  the same certificate fingerprint, the same devices are paired and the same key is used.
- **AC-3** Hub runs with the window closed
  Given a hub Mac with its window closed (app still running), When a paired device pushes a change,
  Then the hub stores it and its own replica applies it.
- **AC-4** CLI changes appear in the panel
  Given the panel shows Off, When `dayplan sync pair …` succeeds from the CLI, Then within ~5 s the
  panel shows Joined; and When `dayplan sync unpair` runs, Then within ~5 s it shows Off.

Pairing links and QR
- **AC-5** Pair a device shows a QR and link
  Given a hub Mac, When the user opens *Pair a device*, Then a QR code and a pairing link are shown,
  both decode to the same payload, which holds the addresses, the fingerprint, a valid one-time code
  and the sync key, and *Copy* puts the link on the clipboard.
- **AC-6** Hub link addresses and order
  Given a hub Mac with LAN addresses, a manual address and a 100.64.0.0/10 address, When a link is
  created, Then its addresses are the LAN addresses with the port, the `.local` name, the manual
  addresses, then the Tailscale address, in that order, and no loopback address.
- **AC-7** Code expiry in the UI
  Given *Pair a device* is open, When the code's 10 minutes pass, Then the QR and link are replaced by
  an expired state, and *New code* shows a fresh, valid one.
- **AC-8** Joined Mac can pair others
  Given a Mac joined to a worker, When the user opens *Pair a device*, Then the link holds that
  worker's addresses from the pairing, its fingerprint, a fresh code from it and the same sync key.
- **AC-9** Link format is versioned and round-trips
  Given any pairing or setup link, When parsed, Then every field round-trips; a link with an unknown
  version or missing fields is refused as "not a dayplan pairing link".

Join
- **AC-10** Join with a pairing link
  Given Mac B with sync Off and Mac A a hub, When B pastes a pairing link from A and chooses *Join*,
  Then B shows Joined, stores A's sync key, both Macs' tasks merge, and A's device list shows B.
- **AC-11** Join with a setup link
  Given a fresh standalone `dayplan-sync` and a Mac with sync Off, When the Mac joins with the setup
  link the worker printed, Then the Mac is the worker's first device, holds a newly created sync key,
  and can show a pairing link for that worker.
- **AC-12** Join errors are in place
  Given a Mac with sync Off, When it joins with (a) text that isn't a link, (b) an expired or used
  code, (c) a link whose addresses don't answer or whose certificate doesn't match, Then the panel
  shows, respectively, "This isn't a dayplan pairing link", "This link has expired or was already
  used…", "Couldn't reach the worker", the field keeps its text, and the role stays Off.
- **AC-13** Discovered hubs listed as a hint
  Given a hub advertising on the LAN, When another Mac with sync Off opens Join, Then the hub's name
  is listed as found on the network.

Devices
- **AC-14** Devices list with last seen
  Given a hub with two other devices, one of which synced 2 hours ago, When the user opens the
  devices list, Then "This Mac" is first and not revocable, and each other device shows its name,
  paired date and a last seen matching its last call (± 1 min); `dayplan-sync devices` prints the
  same last seen.
- **AC-15** Revoke a device
  Given a hub with a paired device, When the user revokes it and confirms, Then it disappears from
  the list, its open Watch stream ends within one heartbeat, its next call is refused, and that device
  reports "This device was removed from sync".
- **AC-16** Empty devices list
  Given a hub with no other device, When the devices list shows, Then it reads "No other devices yet"
  with *Pair a device*.

Settings, stop, reset
- **AC-17** Change the port
  Given a hub on 7443, When the user sets the port to another free port, Then the hub listens on the
  new port (not the old one), advertises it, new links carry it, and a paired device that finds it
  via mDNS keeps syncing.
- **AC-18** Port unavailable
  Given another process holds the hub port, When the hub starts, Then the status reads "Can't listen
  on port <n>: …", the app otherwise works, and changing the port to a free one recovers.
- **AC-19** Invalid settings refused in place
  Given the hub settings, When the user enters a port outside 1024–65535, an unparseable address, or
  an 11th address, Then it is refused in place with the reason and nothing changes.
- **AC-20** Stop and start the hub
  Given a hub with a paired device, When the user stops the hub, Then it no longer accepts
  connections or advertises, the device shows Offline without an error notice, the state survives a
  restart as stopped; When started again, the device resumes syncing with no re-pair.
- **AC-21** Reset sync
  Given a hub (or joined) Mac with tasks, When the user resets sync and confirms, Then the role is
  Off, the key and pairing are gone (and on a hub, the worker data and devices), the tasks remain, and
  the Mac can make itself a hub or join again.

Status
- **AC-22** Normal status
  Given a paired Mac, When it last synced 5 minutes ago, Then the status reads "Synced 5 min ago",
  with pending changes shown when any are waiting, and no attention mark.
- **AC-23** Quiet failures up to a day
  Given a paired Mac whose worker is unreachable, When it has failed for less than 24 h, Then the
  status reads "Offline · last synced …" with no attention mark and no notification.
- **AC-24** Failure notice after a day
  Given a paired Mac whose sync has failed for more than 24 h, Then the entry point shows the
  attention mark and the status reads "Not synced since <date>: <reason>"; When a sync succeeds,
  Then both clear.
- **AC-25** Revoked device status
  Given a joined Mac whose device was revoked, When its next call is refused, Then the status reads
  "This device was removed from sync" with the attention mark and offers *Reset sync*.

Discovery
- **AC-26** mDNS advertisement
  Given a running hub, When the LAN is browsed for `_dayplan-sync._tcp`, Then it is found on the hub
  port with the worker ID, the fingerprint and a version in TXT, and no secret; a stopped hub is not
  found.
- **AC-27** Client finds a moved worker
  Given a device paired with a hub whose pairing addresses no longer answer (address changed), When
  it syncs, Then it finds the hub via mDNS by fingerprint, syncs, and remembers the working address;
  an advertised worker with a different fingerprint is never used.
- **AC-28** Address order
  Given a paired device with a last working address, mDNS results, pairing addresses and a Tailscale
  address, When the last working address fails, Then it tries mDNS matches, then pairing addresses,
  then the Tailscale address, in that order.

Packaging and CLI
- **AC-29** Info.plist keys
  Given the release and dev Info.plist, Then both declare `NSLocalNetworkUsageDescription` and
  `NSBonjourServices` with `_dayplan-sync._tcp`, and `make plist-check` fails if either is missing.
- **AC-30** No network at launch while Off
  Given a Mac with sync Off, When the app launches and runs, Then it opens no listening socket and
  does no mDNS advertising or browsing until the user opens Join or makes the Mac a hub.
- **AC-31** Standalone setup link
  Given a fresh `dayplan-sync`, When it starts (and When `dayplan-sync setup-code` runs), Then it
  prints a setup link with its addresses, fingerprint and setup code and no key; once a device is
  registered it prints none.

## Edge cases & errors
- Port in use / permission denied → AC-18.
- Local Network permission denied: listening still works for addresses typed or in links; the panel
  notes that discovery is off and where to allow it (covered by the status line; not separately
  testable in CI — manual check in the real app).
- LAN address changes while running → new links use the new addresses (computed when shown); paired
  devices rediscover via mDNS (AC-27).
- Mac with no LAN address (offline) → link holds `.local`, manual and Tailscale addresses only; the
  view says no network address was found if none.
- Joining while already Hub/Joined → not offered (Join only in Off; AC-21 to switch).
- Same link pasted twice / on two Macs → second Pair gets the expired/used error (AC-12b).
- Joined Mac's worker is a stopped hub → Offline, quiet (AC-20, AC-23).
- Hub's own device revoked via `dayplan-sync`-style tooling → impossible in UI (AC-14); the hub
  never lists itself as revocable.
- Pasted link with surrounding whitespace or line breaks → trimmed before parsing.
- Reset on a hub with other devices paired → confirmation names that they will stop syncing (AC-21).
- App quit → hub unreachable; devices quiet-offline (accepted, ADR 0030).

## Open questions
None. Visual placement and layout of the entry point, panel, QR view and devices list are chosen at
the design phase from 3 options (repo rule).

## Rollout & migration
- New installs and existing users start with sync Off; nothing listens or advertises until the user
  acts (AC-30).
- A Mac already paired through `dayplan sync pair` (feature 6) shows as Joined with no sync key; it
  gets one only by resetting and joining again with a link. Until then its *Pair a device* link
  carries no key, and devices that join with it hold none. Accepted until feature 17, which owns key
  provisioning for such devices (values are plaintext until then).
- The worker's database gains last-seen tracking (a migration of the worker's own DB, applied by
  both hosts); the planner DB gains the role, hub settings and the key (planner migration). Both are
  additive; older workers simply lack last seen.
- The pairing link format is versioned from v1; Android (feature 9) implements the same parser.

## Observability & success metrics
Logs (slog), never containing the sync key, pairing/setup codes, tokens or the link:
- hub start (port, fingerprint, data dir), stop, listen failure (port, error), port change;
- advertising started / failed;
- pairing code created (expiry only), join succeeded (worker fingerprint, role), join failed (kind);
- device revoked (device ID, name), reset sync (role);
- discovery: worker found by mDNS for a pinned fingerprint (address), at Info once per change.
No metrics or telemetry. Success: the user pairs a second device from the panel without the CLI.

## Security & privacy considerations
- The hub listens on all interfaces with TLS; clients pin the fingerprint; every call but `Pair`
  needs a device token (existing worker rules), so being reachable on the LAN exposes only `Pair`
  with 128-bit single-use codes.
- The QR/link carries the sync key: it is shown only while *Pair a device* is open, never logged,
  never in the mDNS TXT; the copied link stays on the clipboard as the user put it there.
- The key lives in the planner DB (0600, with -wal/-shm), the same file as the plaintext data it
  will protect; Keychain is revisited in feature 17.
- mDNS TXT reveals the worker ID, fingerprint and the Mac's name on the LAN; nothing secret.
- Revocation is only on the hub Mac (no remote revoke), so a stolen device's token can't remove
  others.
- Security specialist review is required (pairing codes, key handling, listening socket, mDNS TXT).
