## Summary

On a Mac, the natural way to page through time is a two-finger horizontal swipe, but Dayplan only paged with ←/→ and the ‹ › buttons. A horizontal swipe now moves to the previous or next day in the list, week in the week view and month in the month view, with exactly the same effect as the keys.

**How:**
- A recogniser (`ui/src/lib/swipe.ts`) turns wheel events into page changes. One swipe moves exactly one page. A new swipe starts after a 30 ms pause in the events' timestamps, a value tuned on a real trackpad (touching the trackpad stops the momentum). Swipes are ignored during a drag, over a focused text field and over a popover. Vertical scrolling is unchanged.
- A `Pager` (`ui/src/lib/pager.svelte.ts`) is now the only way to change page. It steps the view first, then slides. Keys, ‹ › and swipes all go through it, so they share one transition. Reduced motion switches instantly.
- `PageTrack` wraps each view's paged area. The page follows the fingers with an inert, row-capped copy of the neighbouring page beside it, rendered from the view's own row template. The "one page away" rule (`ViewState.neighbour`) is extracted so keys and the neighbouring page use the same one.
- On busy days the first-rows limit now applies on every page change, not only on mount. This fixes a slow step onto a day with ~500 carried-over tasks (57–64 ms before, 11–20 ms now). ADR 0021 records the design.

Closes #36

## Review

2 review rounds; 12 findings raised, 3 fixed, 7 deferred, 2 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Architecture | opus 5.5 | 1 | Dependency direction, placement of Pager/PageTrack/swipe, and the ADR 0020 amendment | 0 / 1 / 0 |
| Consistency | sonnet 5.5 | 1, 2 | Duplication with existing helpers: neighbour rule, drag primitives, e2e date helpers | 0 / 2 / 0 |
| Practices | opus 5.5 | 1, 2 | Gesture state machine, timer paths, and duplicate DOM during a slide | 1 / 2 / 0 |
| Security | opus 5.5 | 1 | New input surface: local wheel/key events only, no new sinks, storage or dependencies | 0 / 0 / 0 |
| Tests | sonnet 5.5 | 1, 2 | Every AC mapped to tests, test strength, no wall-clock sleeps | 1 / 2 / 0 |
| Spec | sonnet 5.5 | 1, 2 | Each AC and edge case traced through the code, plus scope creep | 0 / 0 / 2 |
| UX | sonnet 5.5 | 1 | Keyboard parity, reduced motion, editing and popover behaviour | 0 / 0 / 0 |
| UI | sonnet 5.5 | 1, 2 | Component reuse, tokens, layout clipping and the peek's visual states | 1 / 0 / 0 |

### Approver verdict: **DONE** (round 2, opus 5.5)

> All checks green. The round-1 fixes were checked against the code: an abandoned short swipe always springs back, the drag-guard e2e now fails if the guard breaks, and an empty day's incoming page shows its message. Only two minor test findings remain, and neither is worth another round.

<details><summary>Deferred items (7)</summary>

| ID | Severity | Title | Reason |
|---|---|---|---|
| ARCH-1 | minor | The inert neighbouring page's rows still register drag sources and drop targets | Inert, so they are never hit-tested, and they live for one slide at most. Follow-up: a static prop on the row and cell components |
| PRAC-2 | minor | The month's neighbouring page duplicates task element ids during a slide | Latent: the only document-level id lookup is in the list, which never shares a task with its neighbour |
| CONS-1 | minor | No-op callback declared in two components | One-liner; extract it on a third use |
| PRAC-3 | minor | Cell branch repeated in the month grid snippet | Cosmetic |
| CONS-2 | minor | `localDay` repeats `plusDays`'s formatting in the e2e helpers | Cosmetic test-helper duplication |
| TEST-1 (r2) | minor | No e2e for the neighbouring page's "today" or "No matches." empty wording | Same shared template and helper as the live page; coverage gap only |
| TEST-2 (r2) | minor | The swipe perf spec is timing-based and can fail under machine load | Load, not logic. Serialise or retry it in CI, never loosen the budget |

</details>

## Acceptance tests

| AC | Test | What it checks |
|---|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/81b2c030d9e3e22486c86af2e3404bc7725d0046/test/e2e/swipe.spec.ts#L259) | `AC-1: a swipe next in the list shows the next day` | One swipe shows the next day, as → does |
| [AC-2](https://github.com/nacx/dayplan/blob/81b2c030d9e3e22486c86af2e3404bc7725d0046/test/e2e/swipe.spec.ts#L273) | `AC-2: a swipe previous in the list shows the previous day` | One swipe shows the previous day, as ← does |
| [AC-3](https://github.com/nacx/dayplan/blob/81b2c030d9e3e22486c86af2e3404bc7725d0046/test/e2e/swipe.spec.ts#L284) | `AC-3: swipes step the week view by a week each way` | The week view moves one week each way |
| [AC-4](https://github.com/nacx/dayplan/blob/81b2c030d9e3e22486c86af2e3404bc7725d0046/test/e2e/swipe.spec.ts#L303) | `AC-4: swipes step the month view and clamp the focused day` | The month view moves one month and clamps the focused day like the keys |
| [AC-5](https://github.com/nacx/dayplan/blob/81b2c030d9e3e22486c86af2e3404bc7725d0046/test/e2e/swipe.spec.ts#L334) | `AC-5: the sign of the horizontal delta picks the direction` | A positive delta goes next, a negative one previous |
| [AC-6](https://github.com/nacx/dayplan/blob/81b2c030d9e3e22486c86af2e3404bc7725d0046/test/e2e/swipe.spec.ts#L349) | `AC-6: a long fast swipe moves exactly one page` | A long swipe with momentum moves exactly one page |
| [AC-7](https://github.com/nacx/dayplan/blob/81b2c030d9e3e22486c86af2e3404bc7725d0046/test/e2e/swipe.spec.ts#L375) | `AC-7: consecutive swipes each move one page` | Back-to-back swipes each move one page |
| [AC-8](https://github.com/nacx/dayplan/blob/81b2c030d9e3e22486c86af2e3404bc7725d0046/test/e2e/swipe.spec.ts#L397) | `AC-8: a short sideways movement settles back` | Below the threshold the page stays and springs back |
| [AC-9](https://github.com/nacx/dayplan/blob/81b2c030d9e3e22486c86af2e3404bc7725d0046/test/e2e/swipe.spec.ts#L454) | `AC-9: a mostly vertical gesture scrolls and doesn't page` | Vertical scrolling works as before |
| [AC-10](https://github.com/nacx/dayplan/blob/81b2c030d9e3e22486c86af2e3404bc7725d0046/test/e2e/swipe.spec.ts#L475) | `AC-10: a mostly horizontal swipe pages without scrolling` | Vertical drift during a swipe doesn't scroll the list |
| [AC-11](https://github.com/nacx/dayplan/blob/81b2c030d9e3e22486c86af2e3404bc7725d0046/test/e2e/swipe.spec.ts#L495) | `AC-11: a swipe during a drag in the list is ignored` (+ week) | No page change while a task is dragged; the drag still lands |
| [AC-12](https://github.com/nacx/dayplan/blob/81b2c030d9e3e22486c86af2e3404bc7725d0046/test/e2e/swipe.spec.ts#L592) | `AC-12: a swipe over … is the field's` (+ 2 more) | A focused field keeps the swipe; an edit elsewhere ends like a › click |
| [AC-13](https://github.com/nacx/dayplan/blob/81b2c030d9e3e22486c86af2e3404bc7725d0046/test/e2e/swipe.spec.ts#L651) | `AC-13: a swipe over an open popover is the popover's` | No page change over an open popover |
| [AC-14](https://github.com/nacx/dayplan/blob/81b2c030d9e3e22486c86af2e3404bc7725d0046/test/e2e/swipe.spec.ts#L671) | `AC-14: a swipe in a month with an expanded week is →` (+ 2 more) | The resulting state matches pressing → |
| [AC-15](https://github.com/nacx/dayplan/blob/81b2c030d9e3e22486c86af2e3404bc7725d0046/test/e2e/swipe.spec.ts#L719) | `AC-15: a swipe switches the page instantly` | With reduced motion, the page changes with no slide |
| [AC-16](https://github.com/nacx/dayplan/blob/81b2c030d9e3e22486c86af2e3404bc7725d0046/test/e2e/swipe.spec.ts#L767) | `AC-16: a swipe shows the prefetched tasks at once` | The destination's tasks show at once, even with a slow server |
| [AC-17](https://github.com/nacx/dayplan/blob/81b2c030d9e3e22486c86af2e3404bc7725d0046/test/e2e/swipe.spec.ts#L816) | `AC-17: keys, buttons and swipes slide the same in the …` (+ reduced motion) | Keys and ‹ › play the same slide as a swipe; instant under reduced motion |

Also covered: layout regression guards (row tint and week shadow not clipped, reorder animation after a page step), an empty day's incoming page, and frame-budget perf specs for the worst list and a busy month. Verified by hand on a real trackpad. AC-13 is tested with the link popover only, since the date popover doesn't exist yet.

---
🤖 Generated with [Claude Code](https://claude.com/claude-code)
