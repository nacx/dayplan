# Handoff: android-sync

**Mode:** lean (user: all mobile features run lean). **Target branch:** `mobile` (PR targets `mobile`).

## Source
Feature 11 of the mobile roadmap, added after android-skeleton found Android sync had no owner. Make the phone a
syncing replica of the Mac hub (or a standalone worker), per ADR 0030:

- **QR pairing:** scan the Mac's "Pair a device" QR (mac-hub-pairing #72): worker addresses, pinned cert
  fingerprint, one-time pairing code, sync key. Camera permission only while scanning; a paste-the-link fallback
  (the hub already offers a pairing link). Pairing/status/unpair go through the existing `SyncControlService`
  over the bridge (skeleton decision); hub RPCs answer FAILED_PRECONDITION on the phone.
- **Discovery** in ADR 0030 order: last address that worked → NSD (`NsdManager`, `_dayplan-sync._tcp`, check
  fingerprint/ID from TXT) → addresses from the QR / entered by hand → Tailscale name last (user: Tailscale is
  only the last resort). Discovery runs only when a sync is about to happen, never continuously.
- **Triggers** (battery): on foreground; a couple of seconds after local writes while online; every ~15 min via
  WorkManager (network constraint, prefer unmetered); `Watch` only while in the foreground. No FCM / Google
  services. The bridge already exposes StartSync/StopSync/SyncOnce (skeleton) — Kotlin drives them.
- **Status:** "last synced" + quiet status where it fits the Today screen chrome; notice only after >1 day of
  failures (ADR 0030; Mac chose in-app attention mark + "Not synced since <date>: <reason>", no OS notification).
  Unpair from a settings/sync screen.
- Remove/retire the debug-only seed from android-today if sync makes it pointless (that spec called it throwaway).

## UI design rule (user preference)
UI-visible (pairing/scan screen, sync status, settings): present **3 visual design options in an interactive
HTML prototype** (phone-sized) and let the user pick before the design gate. android-today chose option A
"Desk list" (https://claude.ai/artifact/3VQB3tnhZvHCSuSDbFASSW) — stay consistent with it.

## Context
- Read `.factory/features/android-skeleton/` and `android-today/` (settled, design), `mac-hub-pairing/` (QR payload
  format, pairing link, devices, status UX), `sync-client/` (client behaviour: UNAUTHENTICATED stops, pairing resets
  cursor and pushes full state, Status()), ADRs 0030, 0035, 0036, 0038, 0039.
- Device name passed to bridge Open (skeleton). Zone set at Open (android-today).
- Security: sync key and device token at rest on Android (Keystore-backed encryption vs app-private DB) — spec
  decides; local-network permission (Android 16+ `NEARBY_WIFI_DEVICES`/local network access rules) — check
  current Android requirements for NSD. Security specialist should run in review.
- Battery: measuring on a real phone is still an open gate (no device); keep the design conservative.

## Out of scope
Editing (12), alarms (13), end-to-end encryption of values (18; carry the key now), cloud worker (19).

First step: Run the spec phase.
