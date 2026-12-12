# Plan: Swipe horizontally to move to the previous or next page
Branch: swipe-navigation · Worktree: /Users/nacx/src/git-worktrees/dayplan-swipe-navigation

UI only (`ui/`, `test/e2e`, `docs/`). No API, core or store change, so there are no acceptance tests in `test/acceptance`. The spec's ACs are covered by e2e (`test/e2e/swipe.spec.ts`) and vitest unit tests, as the design's AC map says.

**Green, for every slice:** `make ui-build` once in a fresh worktree, then `make lint`, `make test-unit`, `make test-e2e` and `make check` (clean tree), then one commit per slice. Not-yet-built e2e cases stay `test.fixme(...)` with an `// AC-n:` comment. The slice that builds an AC turns its fixme into a test and lists it in the tracker.

**Parallel features.** subtasks (#8) and scheduling (#9) edit `TaskList.svelte`. Keep slice E2 a pure move of markup, so a rebase conflict stays mechanical. Don't touch `TaskRow.svelte`.

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: types, signatures and stubs from design.md "Interfaces & contracts", with no behaviour and nothing wired, so the test writer can compile against them.
- Files:
  - `ui/src/lib/view.svelte.ts`:
    - `export type PageDir = -1 | 1`;
    - `export function periodOf(mode: ViewMode, day: Date): Period`, a stub that throws `new Error("not implemented")`;
    - `ViewState.neighbour(dir: PageDir): Date`, a stub;
    - `step(dir: PageDir)` keeps its body.
  - create `ui/src/lib/pager.svelte.ts`: `PagerView`, and `Pager` with `offset`/`peek` `$state`, `bind` returning a no-op unbind, and `follow`/`go`/`settle`. `go` only calls `view.step(dir)` so the type is honest; the rest are empty.
  - create `ui/src/lib/swipe.ts`: `SWIPE`, `SwipeOptions`, `SwipeSignal`, `SwipeTarget` (with the `drags` seam), a `SwipeGesture` whose `wheel`/`idle` return `{ kind: "none" }`, and a `swipeable` that returns a no-op attachment.
  - `ui/src/lib/dnd.ts`: `watchDrags(on)` stub returning `() => {}`.
  - create `ui/src/lib/components/PageTrack.svelte`: the props (`pager`, `fill`, bindable `live`, `page`), rendering `page(0)` in a plain `div`. Not used by any view yet.
- Lint notes:
  - Name unused stub parameters with a leading `_` (svelte-check `--fail-on-warnings`), and rename them back in the slice that implements them.
  - Every new file gets the Apache header (`make license`).
- Done when: green (above). No behaviour changes; every existing test passes.
- Depends on: —

## Slice T — e2e test scaffold (test writer, from spec + design contracts only)
- ACs: AC-1…AC-17 (as fixmes)
- Goal: `test/e2e/swipe.spec.ts`, one test per AC, all `test.fixme` for now, each with `// AC-n:`.
- Helpers in `test/e2e/fixtures.ts`:
  - `swipe(page, deltas: [dx, dy][], { t, step = 8 })` dispatches one burst of synthetic `WheelEvent`s on `main` inside a single `page.evaluate`, stamping each with `Object.defineProperty(ev, "timeStamp", { value: t + i * step })`;
  - `swipeOnce(page, dir)` and `longSwipe(page, dir)` build momentum-shaped bursts on top of it.
- Timing: no wall-clock sleeps. Consecutive swipes use a `t` 31 ms after the previous burst's last stamp. Settling uses `page.clock.runFor(31)`. AC-9/AC-10 use trusted `page.mouse.wheel`.
- Done when: `make lint` and `make test-e2e` pass (all new cases are fixme). Committed.
- Depends on: 0

## Slice E1 — Extract the neighbour rule and the period/cells derivations
- ACs: none (refactor, no behaviour change)
- Goal: one rule for "one page away".
- Files:
  - `ui/src/lib/view.svelte.ts`: implement `periodOf` (move the body of `#period` into it, with `#period` calling it). Implement `neighbour(dir)` (month: `addMonths(focused, dir)`, clamped; week ±7; list ±1). `step(dir)` becomes `this.focusDay(this.neighbour(dir))`.
  - `ui/src/lib/components/CalendarGrid.svelte`: a local pure `cellsOf(days: Date[])` used by the `cells` `$derived`.
- Unit tests (`view.test.ts`, table-driven):
  - `neighbour(±1)` equals what `step(±1)` produces, for each mode;
  - month clamp: Jan 31 → Feb 28 in 2027, and Jan 31 → Feb 29 in a leap year (2028);
  - year rollover Dec → Jan;
  - `periodOf` matches the old `period` for each mode.
- Done when: green, and every existing unit and e2e test is unchanged and passing.
- Depends on: 0

## Slice E2 — Extract the page snippets (no behaviour change)
- ACs: none (mechanical move)
- Goal: move each view's paged markup into `{#snippet page(dir: PageDir | 0)}` and render it once with `{@render page(0)}`. `bind:this`, `reveal.rows` and the live props stay exactly as they are, inside the snippet.
- Files:
  - `TaskList.svelte`: the `ScrollRegion` + `ul.list` block (`:459-502`).
  - `CalendarGrid.svelte`: the month `ScrollRegion` + `.grid.month` block, and the `.grid.week` block (`:580-600`).
- Done when: green, with no DOM change (the existing e2e specs are the guard). Diff ≈ moves plus indentation.
- Depends on: 0

## Slice 1 — PageTrack and Pager for keys and buttons (live page only)
- ACs: none newly green (the keys path is re-routed with the same behaviour). Layout regression guards are added.
- Goal: every page change goes through `Pager.go`, and the paged area lives in `PageTrack` with its layout contract. No peek and no slide yet.
- Files:
  - `PageTrack.svelte`: the full layout contract from design.md "PageTrack layout contract":
    - the root's flex role per `fill`, with `overflow: clip` and the `--space-1` bleed;
    - a `position: relative` slide wrapper calling `pager.bind`;
    - the live pane `data-page="live"`, exposed through `bind:live`;
    - every level a `min-height: 0` flex column.
  - `pager.svelte.ts`:
    - `bind`/unbind: unbind resets `offset = 0` and `peek = null`;
    - `go` = `view.step(dir)`, which works with or without a bound track.
  - `TaskList.svelte` and `CalendarGrid.svelte`: wrap `{@render page(0)}` in `<PageTrack {pager} bind:live>` (`fill` for the week). Replace `bind:this={list|grid}` with flip targets read from `live` (`live?.querySelector(".list")` / `".grid"`). Take the `pager` prop.
  - `App.svelte`: `const pager = new Pager(view)`. ←/→ (`:109-110`) and ‹ › (`:176`, `:197`) call `pager.go(±1)`. Pass `pager` to both views.
  - `test/e2e/calendar.ts`: scope `cell`, `cellRows`, `cellRow`, `region`, `columnRegion`, `scrollTops`, `cellDays` and `selectedRow` to `[data-page="live"]`.
- Unit tests (`pager.test.ts`): `go` with no bound track steps; unbind resets `peek`/`offset`.
- e2e: a regression test in `swipe.spec.ts` ("layout"): a selected row's tint keeps its full width inside the track (list), and the wide week column's shadow isn't clipped when Monday is focused. Plus the existing AC-29 scroll and hint checks, unchanged.
- Done when: green; every existing spec passes with the scoped helpers.
- Depends on: E2

## Slice 2 — Peek pages and the slide (keys and buttons)
- ACs: AC-17, AC-15 (the keys part)
- Goal: `Pager.go` plays the slide with the old page as the peek, and the views render capped, inert peeks with no live-only state.
- Files:
  - `pager.svelte.ts`:
    - `go`: finish any running slide, step, then (when `cssMs("--motion") > 0` and a track is bound) set `peek = -dir`, set `offset` so the old page stays put, and WAAPI-animate `transform` to 0 over `--motion` / `cssVar("--ease")`. At the end, `peek = null`.
    - `settle` and `follow` per the contract: `follow` sets `offset = -travel` and `peek = sign`; `settle` animates to 0 over `--motion-fast` and then clears.
    - The slide distance is the wrapper width plus `2 × --space-1`.
  - `PageTrack.svelte`: the peek pane (`data-page="peek"`, `inert`, `aria-hidden="true"`, absolute at `calc(dir * (100% + 2 * var(--space-1)))`, `overflow: hidden`), rendered `{#if pager.peek}`, with the `transform` taken from `pager.offset`.
  - `TaskList.svelte`:
    - the peek `$derived` (only while `pager.peek`): the day `view.neighbour(pager.peek)`, and its rows `forDay(...)` filtered, sliced to `FIRST_ROWS`;
    - the snippet's `dir !== 0` branch: plain clipped div (no `ScrollRegion`), no selection, editing, notes, drop line, lines or `reveal`, and no-op callbacks.
  - `CalendarGrid.svelte`:
    - the peek period is `periodOf(view.mode, view.neighbour(pager.peek))`, run through `cellsOf` and `echoes`;
    - week columns are capped at `FIRST_ROWS`;
    - the month peek sits in a plain clipped div; the week peek's DayCells keep their regions;
    - no expansion, add lines or selection.
- Unit tests (`pager.test.ts`, with `animate` stubbed as in `flip.test.ts` and tokens set on `documentElement`):
  - `go` steps first, then sets peek/offset and animates;
  - a second `go` mid-slide finishes the first one at once;
  - `--motion` of 0 means step only, with no peek;
  - unbind mid-slide resets;
  - `follow`/`settle`.
- e2e (un-fixme):
  - AC-17: → and › start a slide with a `[data-page=peek]` showing the old page, and after `settled(page)` no peek is left;
  - AC-17 under reduced motion: no peek, no animation;
  - after a step, Alt+↓ still FLIP-slides (the flip target survives).
- Done when: green, including every existing paging spec (calendar-views, calendar-drag, days, keyboard).
- Depends on: 1, E1

## Slice 3 — The swipe gesture
- ACs: AC-1, AC-2, AC-3, AC-4, AC-5, AC-6, AC-7, AC-8, AC-9, AC-10, AC-14, AC-15 (swipe part), AC-16
- Goal: two-finger swipes page, follow the fingers and snap.
- Files:
  - `swipe.ts`:
    - `SwipeGesture`: timestamp-gap boundaries (`pause`), axis lock (`axisLock`), `pending`/`scroll`/`track`/`commit`/`consumed`, and `idle()` → `cancel`;
    - `swipeable`: a `{ passive: false }` wheel listener on the element; `deltaMode` to px; preventDefault for `track`/`commit`/`consumed` and for horizontal `pending`; an idle `setTimeout(pause)` calling `idle()` → `pager.settle()`; `track` → `pager.follow`, `commit` → `pager.go(dir, travel)`.
  - `App.svelte`: `{@attach swipeable({ pager })}` on `<main>`.
- Unit tests (`swipe.test.ts`, table-driven over `(dx, dy, t)` sequences):
  - direction sign;
  - below the threshold → no commit, `idle` → `cancel`;
  - a long momentum tail → 1 commit, then `consumed`;
  - a simulated stall: a call that arrives late but whose `t` shows a 16 ms gap still continues the gesture;
  - 3 bursts with 31 ms gaps → 3 commits; 29 ms gaps → 1;
  - axis lock both ways, with diagonal drift;
  - `pending` horizontal flag;
  - `deltaMode` lines.
  - `swipeable` in jsdom with stamped events: preventDefault per signal, follow/go/settle calls with fake timers (`vi.advanceTimersByTimeAsync`).
- e2e (un-fixme): AC-1…AC-10, AC-14 (expanded month week and selection: swipe vs →), AC-15 (no follow and no peek under reduced motion), AC-16 (`setDelay`: rows visible right after the swipe).
- Done when: green.
- Depends on: 2

## Slice 4 — Where a swipe doesn't page
- ACs: AC-11, AC-12, AC-13
- Goal: the guards and the blur.
- Files:
  - `dnd.ts`: `watchDrags(on)` on `monitorForElements({ canMonitor: isDrag-based, onDragStart, onDrop })`.
  - `swipe.ts` / `swipeable`:
    - subscribe to `o.drags ?? watchDrags`;
    - ignore events while dragging, events whose target is inside `[role="dialog"]`, and events whose target is a text field (`isTextField`) that is `document.activeElement`;
    - on `commit`, blur `document.activeElement` when it is a text field, before `pager.go`.
- Unit tests:
  - `swipe.test.ts`: each guard (the `drags` seam, a dialog target, a focused input versus an unfocused one), and the blur happening before `go`;
  - `dnd.test.ts`: `watchDrags` reports start and drop.
- e2e (un-fixme): AC-11 (a burst while a row is held, with the press/move helpers from `calendar-drag.spec.ts`), AC-12 (title edit focused, pointer over it), AC-13 (link popover via `l`). Also: a swipe with the title focused elsewhere commits the edit, the same as a › click.
- Done when: green.
- Depends on: 3

## Slice 5 — Budgets, ADR and docs
- ACs: none new (perf guard and documentation)
- Files:
  - `test/e2e/swipe-perf.spec.ts` (`test.use({ fakeClock: false })`): from the first wheel event to the first transformed frame in under 16 ms, and from commit to the new page painted in under 50 ms. Measure on the **worst list** (today with ~500 carried-over rows, seeded through the API) and on a busy month. If a budget fails, apply the design's fallbacks (peek on the next rAF; lower the cap) and record the deviation.
  - `docs/adr/0021-swipe-paging.md`. **Re-check the highest ADR number** on `origin/main` and on every local branch and worktree first (`git ls-tree <b> docs/adr/`, `git worktree list`). Copy the HTML-comment license header from a recent ADR. Record the design's decisions and the amendment to ADR 0020 (the inert week peek and App's passive `watchDrags`).
  - `docs/design.md`:
    - **Motion** gets the page slide;
    - **Keys** row "← / →" becomes "← / → or a two-finger swipe";
    - add a line on swipe paging (one page per swipe, follows the fingers).
  - `docs/architecture.md`, if it lists UI lib modules: add `swipe.ts` and `pager.svelte.ts`.
- Done when: green.
- Depends on: 4

## Real-app verification (human steps, before done)
The agent builds the worktree's own bundle (`make build`) and launches it with a scratch DB (learnings: "Verifying shell (Wails) features"). Agents can't send trusted trackpad gestures to the real app, so **the user** runs these on a trackpad:
1. Swipe left and right in the list, week and month views: one page per swipe, following the fingers.
2. Three quick swipes in a row, without moving the pointer: three pages.
3. A fast, long swipe on the busiest month moves exactly one page (design risk r2 ARCH-8).
4. Vertical scrolling is unchanged in the list, a week column and the month.
5. Swipes over a focused title edit, during a drag, and over the link popover don't page.
6. With System Settings → Accessibility → Reduce motion on: instant page changes.
7. Optional: Magic Mouse swipe, and Shift + mouse wheel (design risk ARCH-11). If Shift+wheel doesn't page, narrow the spec's edge case.

## Expected-failing tracker
| AC | Turned green in slice |
|---|---|
| AC-1 list next | 3 |
| AC-2 list previous | 3 |
| AC-3 week | 3 |
| AC-4 month (clamp) | 3 |
| AC-5 direction | 3 |
| AC-6 one page per gesture | 3 |
| AC-7 consecutive swipes | 3 |
| AC-8 below the threshold | 3 |
| AC-9 vertical unchanged | 3 |
| AC-10 drift not scrolled | 3 |
| AC-11 during a drag | 4 |
| AC-12 focused text field | 4 |
| AC-13 popover | 4 |
| AC-14 same side effects | 3 |
| AC-15 reduced motion | 2 (keys), 3 (swipe) |
| AC-16 no waiting | 3 |
| AC-17 keys and buttons | 2 (reduced motion), 3 (motion cases also swipe) |
