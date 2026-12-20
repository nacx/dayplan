# Handoff: android-today

**Mode:** lean (user: all mobile features run lean). **Target branch:** `mobile` (PR targets `mobile`).

## Source
Feature 10 of the mobile roadmap: the first real Android screen. A **read-only** Today view in Jetpack Compose,
driven by the Go core through the bridge and the generated connect-kotlin client (ADR 0028). No editing (feature
12 android-editing), no gestures (14), no calendar (15), no notes/links/subtasks/series detail beyond what's needed
to render the list (16). Android sync (pairing/NSD/triggers) is the next feature, android-sync (11) — not here.

- Show today's tasks as the desktop's Today view does: order (day, rank, ID per effective state), status/phase,
  priority, subtasks (one level) with collapse state as displayed state, blocked indicators if cheap, overdue /
  postponed carry-over as the desktop shows it. Spec decides exactly which visual elements map to mobile.
- Live: subscribe to `WatchChanges` (and snapshots/paging as the desktop UI does) so remote changes and core
  changes appear without refresh. Never wait (tenet): no blocking the main thread (StrictMode guard exists).
- Day navigation (previous/next day, back to today) if cheap and read-only — spec decides.
- Port only what's needed of the desktop's optimistic overlay store (ADR 0014) for reads; the write path comes
  with editing.

## UI design rule (user preference)
UI-visible: present **3 visual design options in an interactive HTML prototype** (phone-sized) and let the user
pick before the design gate. The skeleton deferred this rule to this feature. The Material 3 color scheme mapped
from `ui/src/styles/tokens.css` (skeleton decision) is the baseline.

## Context
- android-skeleton (#74, ADR 0038) settled: applicationId dev.nacx.dayplan; proto Java prefix dev.nacx.dayplan.proto;
  generated Kotlin/Java committed and checked by `make check`; AAR built by make, git-ignored; `android` CI job
  required; instrumented tests local via a make target on the `dayplan-spike` AVD; perf budgets (10k tasks: open
  ≤ 100 ms, first 500-task page ≤ 50 ms); logcat tag "dayplan"; DB excluded from backup; core-failed state.
  The shell currently shows today's date and the live open-task count. Read `.factory/features/android-skeleton/`
  (spec, design, settled) and the brain's Android conventions.
- Desktop Today view (Svelte, `ui/`) is the behavioural reference; the core API is the contract — no product rule
  in Kotlin (ADR 0028).

First step: Run the spec phase.
