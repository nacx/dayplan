---
slug: mac-hub-pairing
title: Mac as sync hub, QR pairing and discovery
source: ADR 0030 (hub mode, pairing, discovery), mobile roadmap feature 7
size: large
max_rounds: 5
mode: lean
phase: done
gates: { spec: approved, design: approved, plan: approved }
branch: mac-hub-pairing
target: mobile
base: 0a537bd62a6850b40fcc1807eb4e04ecd92d813b
slice: 14
review_round: 2
pr: https://github.com/nacx/dayplan/pull/72
created: 2026-12-19
updated: 2026-12-19
---
## Log
- 2026-12-19: worktree created at origin/mobile 0a537bd (target mobile), after sync-client (#71) merged.
- 2026-12-19 spec: mode unset → lean (requested)
- 2026-12-19 spec: spec approved (31 ACs, full format, size large) → design
- 2026-12-19 design: approved (option A, ADR 0036 written in build, migrations 0010/worker 0002) → plan
- 2026-12-19 plan: approved in lean mode (17 slices); full-mode recommendation declined
- 2026-12-19 build: base up to date with origin/mobile (0a537bd) → build
- 2026-12-19 build: slice 0 contracts committed (38f7d3c)
- 2026-12-19 build: slices E1, E2, 1-9 committed (bdbe535..eafb7d7); all 28 Go acceptance tests green; acceptance tests ed30189
- 2026-12-19 build: slices 10-14 committed (cbacaad, 682fdbd, 4bf79fa); full toolchain green (lint, test, 407 e2e, check) → review
- 2026-12-19 review r1: FIX (PRAC-1 mDNS discover under deadline, PRAC-2 port-less addresses, SPEC-1 logs, CONS-1 sanitiser); 15 items deferred
- 2026-12-19 review r1: fixes 83af15e; r2: DONE (2 minor deferred) → learn
- 2026-12-19 learn: promoted architecture (syncctl/synchub/synclink/mdns, cgo rule), abstractions (sync packages, syncfake/harness.Mac, UI sync panel), conventions (local API package rule, _at timestamps, proto contract checked with buf; CLI test helpers due to move), project learning (fakes model the real environment; links carry the issuer port), global learning (OS-call adapters under the caller deadline; untrusted discovery) → done
- 2026-12-19 pr: opened https://github.com/nacx/dayplan/pull/72 (into mobile)
