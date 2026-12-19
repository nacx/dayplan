## Reviewer: security
## Scope checked
I read the diff range 0a537bd..4bf79fa from the source only, together with the spec's security section and settled.md. I mapped five trust boundaries:
- **Pasted link to Join to Pair:** synclink Parse and CheckAddress, syncctl/pairing.go, syncclient/pairing.go.
- **mDNS TXT/SRV from the LAN to the client's discovery and the Join hints:** mdns_darwin.go cgo buffers, session.call, LastURL persistence.
- **Hub listener on all interfaces:** synchub.Start, Worker.NewServer (the Pair decoded-size cap is kept via w.Handler), touch/last_seen.
- **Local sync-control API:** it is served only through the Wails asset middleware with no TCP socket. apphttp logs only the path and status, never bodies.
- **Secrets:** key generation uses crypto/rand. Key, code and link are kept out of slog lines; there is no UI storage or console use. The worker directory is 0700 and the DB 0600.

I also checked:
- The pinned transport covers discovered URLs: the TLS pin is checked before the bearer token is written, and ErrFingerprint is classed offline, so a spoofed advert can't become LastURL.
- `dayplan sync pair` and `unpair` refuse to run on a hub.
- Reset only removes a directory that holds sync.db.
- New dependencies `uqr` 0.1.2 (runtime) and `jsqr` 1.4.0 (dev only) are pinned to exact versions.

I ran no commands beyond reading and grepping the source.

## Findings
### SEC-1 [minor] Anyone on the LAN can fill or slow mDNS discovery
- Where: internal/adapter/mdns/mdns_darwin.go (dp_browse_cb, DP_MAX 32; Browse resolve loop), internal/adapter/mdns/mdns.go `matching`, internal/adapter/syncclient/session.go:150-158
- Rule: spec Discovery: "mDNS browsing is bounded (a few seconds per attempt) and never blocks other addresses longer than that"; AC-27.
- Evidence: The fingerprint in TXT is public: the hub advertises it on the LAN. Any host on the LAN can advertise up to 32 `_dayplan-sync._tcp` instances carrying the real hub's `fp` and pointing at hosts that accept TCP and then stall the TLS handshake. Two effects follow:
  - dp_browse_cb drops every instance after 32, so the real hub may never be resolved, which defeats AC-27.
  - `matching` returns every URL whose TXT matches, with no cap and no dedupe. session.call then tries each one with the per-call timeout, and the dial and TLS timeouts are 10 s each. That delays the pairing's own URLs by up to roughly 32 × 10 s on every pass where the last working URL fails. DiscoveryTimeout bounds only the browse, not the attempts.

  The pin means nothing is ever trusted or leaked, so this is delay and denial of rediscovery only. It needs a LAN attacker and only matters while the last URL is failing.
- Fix: Cap the number of discovered URLs tried per pass (for example 4) and bound the whole discovered phase by one total budget before falling through to the pairing's URLs. Alternatively, prefer instances whose resolved address is on the same subnet.

### SEC-2 [minor] Reset sync can leave the deleted sync key in free SQLite pages or the WAL
- Where: internal/store/sqlite/syncstate.go `ResetSync` and `Unpair` (DELETE FROM sync_pairing), internal/store/sqlite/migrations/0010_sync_hub.sql
- Rule: spec Security: "the key lives in the planner DB (0600, with -wal/-shm)"; spec Reset sync: "forgets the key".
- Evidence: `secure_delete` is not set anywhere (grep internal/sqlitedb, internal/store/sqlite). The deleted row's 32-byte `sync_key` can stay in freed pages or in the -wal file until those are checkpointed or reused, so a copy of the DB file taken after a reset can still yield the key. Values are plaintext until feature 17, so this has no impact today.
- Fix: Run `PRAGMA secure_delete = ON` on the planner DB, or a targeted `UPDATE sync_pairing SET sync_key = zeroblob(32)` before the DELETE followed by a WAL checkpoint. Alternatively, record it in ADR 0036 as deferred to feature 17 alongside the Keychain move.

No blocking findings. The new local API is not reachable over the network. Spoofed mDNS answers can't take over the connection or get the bearer token, because the TLS pin is checked before any request is written. The hub listener keeps the existing auth and Pair size caps.

## Learnings candidates
- A discovery source whose matching key is public (an mDNS TXT fingerprint) is untrusted input: cap and time-box the candidates it adds to a connection try list as a whole, not only the browse itself.
