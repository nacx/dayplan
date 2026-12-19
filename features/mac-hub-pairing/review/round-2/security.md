## Reviewer: security
## Scope checked
I read the round-2 fix diff (4bf79fa..83af15e) from the source, along with the round-1 security findings, the verdict and settled.md. I focused on the changes that touch trust boundaries:
- the cap on discovered URLs in `internal/adapter/syncclient/session.go` and the new log line there;
- browse/resolve timing and the early stop in `internal/adapter/mdns/mdns_darwin.go`, including the C side of the early flag, the DP_MAX bounds and the `end` deadline;
- `withPort` in `internal/synclink/addresses.go`, and that `cmd/dayplan-sync` `printSetupLink` also goes through `synclink.Addresses`;
- the shared `DeviceName` sanitiser;
- the device name added to the revoke log.

I only read and grepped files. Nothing was executed.

What I checked holds:
- **Discovered URLs:** an advertised URL is still tried only through the pinned client, so a spoofed advert can't get the bearer token. The new Info line is written only after an attempt was accepted, and it logs the URL, not the token. slog quotes the value, so it can't inject log lines.
- **maxDiscovered = 4:** this caps how many discovered URLs one call tries (the optional part of round-1 SEC-1). Each attempt still gets the call's own timeout, so there is no single total budget for the discovered phase. That was optional and deferred in round 1, so I am not raising it again.
- **mdns resolve loop:** it is now bounded by `end` (the ctx deadline, or browse time plus 32 × 2 × 1 s when there is none). `step()` never passes a zero or negative timeout. The early flag only sets `done`, and the `n < DP_MAX` and `strlcpy` bounds are unchanged, so there is no new memory-safety risk.
- **withPort:** it only appends the issuer's port to a host typed by the hub user or the CLI operator. It neither adds an injection path nor removes a validation step, and the reader's `CheckAddress` still runs on parse.
- **DeviceName:** the consolidated version keeps the stricter of the two old behaviours (removes RuneError, strips control characters, caps at 64 characters). The worker-side checks are unchanged.
- **Revoke log:** the device name was already sanitised when it was registered, it is not secret, and slog quotes it.

## Findings
### SEC-1 [minor] Discover's early stop lets the first advertisement batch end the browse before the real hub answers
- Where: `internal/adapter/mdns/mdns_darwin.go:122` (`if (b->early && !(flags & kDNSServiceFlagsMoreComing)) b->done = 1;`) and `mdns_darwin.go:377` (`Discover` uses `early=true`)
- Rule: the spec's Discovery section and AC-27 (a joined device finds its moved hub by the pinned fingerprint); round-1 SEC-1 (discovery answers are untrusted).
- Evidence: in early mode the browse stops at the end of the first callback batch that added any `_dayplan-sync._tcp` instance, whatever its fingerprint. Fingerprints are matched later, in `matching`.
  - **LAN attacker:** a host keeps one instance announced so it is in the responder's cache. Suppose the real hub's record is not cached, for example because the hub just moved, which is exactly when discovery runs. Then the cached instance arrives as its own batch, the browse ends, and the hub is never resolved. Before this round the attacker needed about 32 instances to push the hub out (DP_MAX). Now one may be enough.
  - **No attacker:** the same miss happens with any other dayplan worker on the network, such as a housemate's hub or a `dayplan-sync` box, because its fingerprint doesn't match.
  - The impact is delay or denial of rediscovery only. The certificate pin still blocks takeover and token disclosure, and the client falls through to the pairing's own URLs.
  - I have not confirmed this against a live responder. To confirm it, advertise one instance with another fingerprint, wait until it is cached, then advertise the real one after `Discover` has started, and check whether `Discover` returns `[]`.
- Fix: in early mode, stop only when a batch contains an instance whose TXT fingerprint matches. That means resolving inside the wait loop, or continuing to browse until the browse budget is used up when nothing resolved so far matches. Another option is to stop early only after a successful match in `browse`'s resolve loop and otherwise keep browsing for the remaining browse time. A darwin test that advertises a non-matching instance first would cover it.

No blocking findings.

## Learnings candidates
- A "stop at the first answer" optimisation in discovery that filters on an untrusted public key must stop on the first *matching* answer, not the first answer of any kind. Otherwise one unrelated or spoofed advert can cut the search short (mac-hub-pairing r2 SEC-1).
