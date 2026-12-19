## Summary

Sync worked end to end, but turning it on meant running a standalone worker and pairing with a hand-copied URL, fingerprint and code; nothing showed whether sync worked or which devices were paired, and there was no way to add a phone. The Mac app can now be the sync hub itself, pair devices with a QR code or a pasted link, join another hub or a standalone worker, list and revoke devices, and show a quiet sync status.

**How:**
- `internal/adapter/syncctl` owns the sync role (off, hub, joined) and every command, served to the app's own UI only as `dayplan.v1.SyncControlService` (beside the planner API, never on the network). It composes the sync client and a new host, `internal/synchub`, which runs the worker on a movable TLS port and advertises `_dayplan-sync._tcp` while it listens.
- `internal/synclink` (stdlib only, shared with `dayplan-sync` and the future Android core) is the pairing/setup link the QR code carries: addresses (LAN, `.local`, manual, Tailscale), certificate fingerprint, one-time code and the sync key, which is stored with the pairing (migration 0010). The worker gains an ID and per-device last seen (its migration 0002); `dayplan-sync` prints a setup link.
- `internal/adapter/mdns` uses the system responder (`dns_sd`, cgo, darwin only); clients rediscover a moved worker by its pinned fingerprint after the last working address fails. Info.plist declares local network access and the Bonjour service.
- UI: a Sync button in the corner strip opens an in-place panel (status line, pair with QR and Copy, join, devices, hub settings, reset). Extracted: `syncclient.Pair` (shared by the CLI and the app) and `Worker.NewServer` (shared by both hosts). ADR 0036.

## Review

2 review rounds; 22 findings raised, 5 fixed, 17 deferred, 0 rejected (one raised by two reviewers, counted once).

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (spec, architecture, consistency, practices, tests) | Opus 5.5 | 1, 2 | Every AC traced through the controller, hub, client, store and UI; ran the mDNS adapter against the real responder under the client's deadline | 4 / 5 / 0 |
| Security | Opus 5.5 | 1, 2 | Pasted-link and mDNS trust boundaries, the hub listener, the sync key and codes in logs and at rest, the local-only API, new npm deps | 1 / 1 / 0 |
| API design | Opus 5.5 | 1 | `SyncControlService`: buf lint/format/breaking, error codes per RPC, validation, paging, streams | 0 / 3 / 0 |
| UX | Sonnet 5.5 | 1 | The sync panel's flows and messages and the `dayplan-sync` CLI changes | 0 / 5 / 0 |
| UI | Sonnet 5.5 | 1 | The panel components against the existing popovers, tokens and states | 0 / 3 / 0 |

Round 1 fixed:
- mDNS rediscovery returned nothing in the real app: the browse used the client's whole 3 s deadline before resolving anything (a fake in the acceptance tests hid it; a new darwin test calls it as the client does).
- A manual address without a port reached joiners as port 7443 instead of the hub's port.
- Missing log lines (worker found on the network, the revoked device's name), a duplicated device-name sanitiser, and a cap of 4 discovered addresses tried per attempt.

### Verdict: **DONE** (round 2, Opus 5.5)

> All round-1 fixes are resolved and tested; AC-6, AC-17, AC-27 and AC-28 are now met along with every other AC, and all checks are green. The one remaining security finding is minor (delay only) and deferred.

<details><summary>Deferred items (17)</summary>

| Severity | Title | Reason |
|---|---|---|
| major | Hub port applies on Enter only | As designed; a visible Apply is polish for the busy-port recovery |
| major | Button/hint/error styles repeated across the panel components | No shared popover button exists yet; a cross-cutting UI extraction |
| minor | Discovery's early stop can end on a non-matching advert | Delay only; the certificate pin blocks takeover and the client falls back to its own addresses |
| minor | "Worker found" log is once per session, not per process | Within the spec's intent |
| minor | LAN hosts can slow discovery | Delay only; capped at 4 discovered addresses |
| minor | The deleted sync key may remain in free SQLite pages | No impact while values are plaintext; with the Keychain move |
| minor | Proto comment cites an ADR number | Polish (needs regeneration) |
| minor | A device page token breaks if its device is revoked mid-listing | Needs more than 50 devices and a revoke during listing |
| minor | Undocumented no-address error; a code is created before that check | Low impact |
| minor | Devices list: no loading state, no retry (two reviewers) | Polish |
| minor | A failed Copy is silent | Polish |
| minor | "hub"/"worker" wording; the join hint doesn't mention setup links | Polish |
| minor | Focus lost after New code and after a confirmed action | Accessibility polish |
| minor | `#fff` on the primary button | Polish |
| minor | Synchronous mDNS calls hold locks while running | Bounded in time |
| minor | An in-flight pass can restore an old last address | Costs one failed attempt |
| minor | A hub that fails to open at launch shows a bare "Offline" | Rare |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/hub_test.go#L39) | Making the Mac the hub listens with a self-signed certificate, syncs, and a paired device receives its tasks |
| [AC-2](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/hub_test.go#L97) | After a relaunch the hub serves on the same port with the same fingerprint, devices and key |
| [AC-3](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/hub_test.go#L135) | With no UI attached the hub stores and applies a device's change |
| [AC-4](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/hub_test.go#L155) | `dayplan sync pair/unpair` show up in the status within ~5 s; both are refused on a hub |
| [AC-5](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/links_test.go#L42) | Pair a device gives a one-line link with addresses, fingerprint, a one-time 10-minute code and the key |
| [AC-6](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/links_test.go#L88) | Link addresses are LAN, `.local`, manual (with the hub's port), then Tailscale; never loopback |
| [AC-7](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/e2e/sync-panel.spec.ts#L84) | An expired code is shown as expired and New code replaces it |
| [AC-8](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/links_test.go#L144) | A joined Mac shows links for its worker with a fresh code and the same key |
| [AC-9](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/internal/synclink/link_test.go#L32) | Links round-trip; other versions and missing fields are refused |
| [AC-10](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/join_test.go#L40) | Joining with a pairing link stores the key, merges both Macs' tasks and lists the Mac on the hub |
| [AC-11](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/join_test.go#L72) | Joining a fresh `dayplan-sync` with its setup link makes the Mac its first device with a new key |
| [AC-12](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/join_test.go#L110) | Not-a-link, used/expired codes and unreachable workers are refused distinctly; the role stays off |
| [AC-13](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/join_test.go#L199) | Hubs found on the network are listed while Join is open |
| [AC-14](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/devices_test.go#L41) | Devices list this Mac first, with last seen; `dayplan-sync devices` prints it too |
| [AC-15](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/devices_test.go#L107) | Revoking a device ends its stream, refuses its calls and marks it removed |
| [AC-16](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/devices_test.go#L160) | With no other device only this Mac is listed (empty state in e2e) |
| [AC-17](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/settings_test.go#L37) | A new port is listened on, advertised and put in links; a paired Mac finds it via mDNS |
| [AC-18](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/settings_test.go#L86) | A busy port shows a listen error with attention, and a free port recovers |
| [AC-19](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/settings_test.go#L136) | Bad ports and addresses are refused and nothing changes |
| [AC-20](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/settings_test.go#L205) | A stopped hub doesn't listen or advertise, stays stopped across restarts, and resumes with no re-pair |
| [AC-21](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/settings_test.go#L254) | Reset sync forgets the key, pairing and hub data and keeps the tasks |
| [AC-22](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/status_test.go#L46) | A syncing Mac reports its last success with no attention |
| [AC-23](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/status_test.go#L73) | Failures under a day stay quiet |
| [AC-24](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/status_test.go#L95) | Over a day of failures draws attention; a success clears it |
| [AC-25](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/status_test.go#L122) | A revoked Mac shows it was removed, with attention |
| [AC-26](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/discovery_test.go#L77) | The hub advertises its worker ID, fingerprint and version, nothing secret; not while stopped |
| [AC-27](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/discovery_test.go#L121) | A device finds a moved hub by fingerprint, remembers it, and never uses another certificate |
| [AC-28](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/discovery_test.go#L214) | After the last address fails: mDNS matches, then the pairing's addresses, then Tailscale |
| [AC-29](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/Makefile#L148) | Both Info.plists declare local network access and the Bonjour service (`make plist-check`) |
| [AC-30](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/hub_test.go#L209) | With sync off nothing listens and no mDNS call is made until Join or Make hub |
| [AC-31](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/acceptance/mac-hub-pairing/standalone_test.go#L31) | `dayplan-sync` prints a keyless setup link while no device is registered |

The real mDNS responder is tested on macOS ([mdns_darwin_test.go](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/internal/adapter/mdns/mdns_darwin_test.go#L94)); the panel flows in [sync-panel.spec.ts](https://github.com/nacx/dayplan/blob/83af15e183a719185dce668afc4e867b5f11da3b/test/e2e/sync-panel.spec.ts#L70). Manual checks on the installed app: the Local Network prompt (allow/deny), `dns-sd -B _dayplan-sync._tcp`, joining from a second device, serving with the window closed.

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
