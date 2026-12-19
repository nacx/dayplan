# Handoff: mac-hub-pairing

**Mode:** lean (user: all mobile features run lean). **Target branch:** `mobile` (PR targets `mobile`).

## Source
Feature 7 of the mobile/sync roadmap. Implements ADR 0030's hub mode, pairing UX and discovery on the Mac:

- **Hub mode:** the Mac app embeds the sync worker (the `syncworker` package from #70) and is itself a replica
  of it (sync client from #71 talking to the local worker). It listens on a fixed, configurable port with the
  worker's self-signed cert. The first device (this Mac) creates the sync key and registers locally (no setup
  code). Hub runs while the app runs (the app stays alive with its window closed, ADR 0016).
- **Discovery:** advertise `_dayplan-sync._tcp` over mDNS/Bonjour with worker ID + cert fingerprint in TXT
  (pure-Go lib, e.g. zeroconf, alongside macOS's responder). Info.plist gains `NSLocalNetworkUsageDescription`
  and `NSBonjourServices`. Client-side discovery order (last known → mDNS → manual addresses → Tailscale name)
  applies to the desktop client here and is reused on Android later; Tailscale is only the last resort
  (user decision — never the default or only transport).
- **Pairing UI (Mac):** "Pair a device" shows a QR code with: worker addresses (LAN IPs, manual address,
  Tailscale name if any), cert fingerprint, a one-time pairing code (10 min, single use) and the sync key
  (key carried now so feature 17 needs no re-pair; values still plaintext until 17). Also: list paired devices,
  revoke one, show "last synced" and quiet sync status where status already lives (a notice only after
  >1 day of failures — ADR 0030 "failures are quiet").
- Choosing between hub mode on this Mac vs joining an existing worker (standalone/another Mac) via the existing
  `dayplan sync pair` path — spec decides the minimum UX.

## UI design rule (user preference)
This feature is UI-visible: present **3 visual design options in an interactive HTML prototype** (pairing
dialog/QR, devices list, sync status placement) and let the user pick before the design gate.

## Context
- sync-service (#70, ADR 0034): worker package exposes list/revoke for the hub; pairing codes 128-bit base32,
  ≤5 outstanding; Pair needs no token; setup code only for standalone; limits; slog never logs tokens/codes.
- sync-client (#71, ADR 0035): `dayplan sync pair --url --fingerprint --code`, `sync status`, `sync unpair`;
  running app picks up pairing within ~5 s; Status() API; storage ports Store/Pairings wired by main; pairing
  resets cursor and pushes full state; UNAUTHENTICATED stops syncing.
- Read `.factory/features/sync-service/` and `.factory/features/sync-client/` settled/design, ADRs 0016, 0024
  (notification permission pattern), 0030, 0034, 0035, and the tenets (in-place UX, never wait, minimal+polished).
- Sync key storage: macOS Keychain vs the DB — spec/design decide; it is a secret.

## Out of scope
Reminders hold (8), Android (9+; it will scan the QR), encryption of values (17), key rotation, cloud (18).
Security specialist should run in review (pairing codes, sync key, listening socket, mDNS TXT contents).

First step: Run the spec phase.
