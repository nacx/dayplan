# Design: Swipe horizontally to move to the previous or next page
Spec: ./spec.md · Exemplar feature: calendar-views (#29, `0253546`): App-owned UI state classes (`Grace`, `Filter`, `ViewState`), Svelte attachments in `ui/src/lib` (`dnd.ts` `scrollOnDrag`), WAAPI motion gated on `cssMs("--motion")` (`flip.ts`).
Visual option: **A · Follow and snap** (chosen by the user from `design-options.html`, prototype v3; see "Visual design").
Revision 3: addresses architecture reviews r1 (ARCH-1…12) and r2 (ARCH-1…8).

## Overview
This is a UI-only feature. The Go core, the API and storage do not change.

1. **`SwipeGesture`** (`ui/src/lib/swipe.ts`) is a pure recogniser. It turns wheel events into signals:
   - The axis locks after 6 px.
   - A gesture commits once, at 80 px.
   - A gesture ends at a **30 ms gap between event timestamps** (`WheelEvent.timeStamp`), not with a wall-clock timer. This matters because touching the trackpad stops the momentum, so the next swipe always starts after a gap. The user tuned the value on their trackpad. Since timestamps record when events happened, main-thread work (mounting a page) can't split one swipe into two (ARCH-1).
2. **`swipeable(o)`** (same module) is an attachment on App's `<main>`. It:
   - adds a non-passive `wheel` listener;
   - ignores excluded targets: a drag in progress, a focused text field under the pointer, a popover;
   - blurs a focused text field before a commit, as a ‹ › press does;
   - runs an idle timer, used only to settle a swipe that stopped before the threshold;
   - forwards every signal to the pager.
3. **`Pager`** (`ui/src/lib/pager.svelte.ts`, one per app, owned by App like `Grace`) is the single way to change page. `go(dir)` calls `view.step(dir)` **at once**, then plays the slide. While a swipe is live, `follow(travel)` moves the page with the fingers.
4. **`PageTrack.svelte`** (new component) wraps the paged part of each view and takes over that part's place in the flex layout:
   - The live page renders as usual.
   - The neighbouring page renders **only while `pager.peek` is set**: inert, `aria-hidden`, positioned out of flow, capped to the rows that can show, and with no live-only state.
5. **`ViewState`** gains `neighbour(dir)`, which `step` uses too, plus a pure `periodOf(mode, day)`. This lets a view compute the neighbouring page's days with the same rule that `step` applies (ARCH-2).

The ← / → keys and the ‹ › buttons call `pager.go` instead of `view.step` (AC-17). Every side effect of a step stays where it is today: the `$effect.pre` blocks on `view.offset` / `period` in TaskList and CalendarGrid. A swipe and a key therefore have identical effects (AC-14).

## Diagrams

Placement. Legend: **new** = solid accent, **changed** = dashed accent, **existing** = grey. Everything is inside the UI layer, and dependencies run one way: swipe → pager → view.
```mermaid
flowchart LR
  subgraph UI["UI layer: ui/src"]
    App["App.svelte"]:::changed
    subgraph lib["lib/"]
      Swipe["swipe.ts: SwipeGesture, swipeable"]:::new
      Pager["pager.svelte.ts: Pager"]:::new
      View["view.svelte.ts: PageDir, ViewState.step, neighbour, periodOf"]:::changed
      Dnd["dnd.ts: watchDrags"]:::changed
      Keys["keys.ts: isTextField"]:::existing
      Motion["motion.ts: cssMs, cssVar"]:::existing
    end
    subgraph comp["lib/components/"]
      Track["PageTrack.svelte"]:::new
      List["TaskList.svelte"]:::changed
      Grid["CalendarGrid.svelte"]:::changed
    end
    Store["stores/tasks.svelte.ts: TaskStore (prefetched)"]:::existing
  end
  App -->|"attach swipeable"| Swipe
  App -->|"owns; keys and buttons call go()"| Pager
  Swipe -->|"follow / go / settle"| Pager
  Swipe -->|"PageDir"| View
  Swipe --> Dnd
  Swipe --> Keys
  Pager -->|"step"| View
  Pager --> Motion
  List --> Track
  Grid --> Track
  List -->|"neighbour, periodOf"| View
  Grid -->|"neighbour, periodOf"| View
  Track -->|"offset, peek, bind"| Pager
  List --> Store
  Grid --> Store
  classDef new fill:#f2541b,color:#fff,stroke:#f2541b
  classDef changed fill:#fff,color:#18181b,stroke:#f2541b,stroke-dasharray:4 3
  classDef existing fill:#e4e4e7,color:#18181b,stroke:#a1a1aa
```

Types and who uses them. The names and signatures match "Interfaces & contracts".
```mermaid
classDiagram
  class SwipeGesture {
    +constructor(o?: Partial~SwipeOptions~)
    +wheel(dx: number, dy: number, t: number) SwipeSignal
    +idle() SwipeSignal
  }
  class Pager {
    +offset: number
    +peek: PageDir | null
    +constructor(view: PagerView)
    +bind(track: HTMLElement) () => void
    +follow(travel: number) void
    +go(dir: PageDir, travel?: number) void
    +settle() void
  }
  class PagerView {
    <<interface>>
    +step(dir: PageDir) void
  }
  class ViewState {
    +step(dir: PageDir) void
    +neighbour(dir: PageDir) Date
  }
  class PageTrack {
    <<component>>
    +pager: Pager
    +fill?: boolean
    +live?: HTMLElement (bindable)
    +page: Snippet~[PageDir | 0]~
  }
  class swipeable {
    <<attachment factory>>
    +swipeable(o: SwipeTarget) Attachment
  }
  ViewState ..|> PagerView
  Pager --> PagerView : step
  swipeable --> SwipeGesture : wheel / idle
  swipeable --> Pager : follow / go / settle
  PageTrack --> Pager : offset, peek, bind
```

Happy path for AC-1 (swipe to the next day, with motion), plus the failure path (released before the threshold) and an ignored target.
```mermaid
sequenceDiagram
  participant WK as WKWebView (wheel)
  participant SW as swipeable (App main)
  participant G as SwipeGesture
  participant P as Pager
  participant V as ViewState
  participant T as PageTrack (TaskList)
  alt target is a focused text field, a dialog, or a drag is active
    WK->>SW: wheel
    SW-->>WK: ignored (default kept)
  else horizontal swipe
    WK->>SW: wheel(e)
    SW->>G: wheel(dx, dy, e.timeStamp)
    G-->>SW: {kind: "track", travel: 34}
    SW->>WK: preventDefault()
    SW->>P: follow(34)
    P-->>T: offset = -34, peek = 1 (next day, inert, capped)
    WK->>SW: wheel(e), total dx >= 80
    SW->>G: wheel(dx, dy, e.timeStamp)
    G-->>SW: {kind: "commit", dir: 1, travel: 80}
    SW->>SW: blur a focused text field
    SW->>P: go(1, 80)
    P->>V: step(1) (state and header change now)
    P-->>T: peek = -1 (old day), WAAPI slide from W-80 to 0 over --motion
    WK->>SW: momentum wheel(e), each < 30 ms after the last
    SW->>G: wheel(dx, dy, e.timeStamp)
    G-->>SW: {kind: "consumed"} (preventDefault, nothing else)
    T-->>P: slide finished: peek = null
  else stopped before 80 px
    Note over SW,G: idle timer, 30 ms after the last event
    SW->>G: idle()
    G-->>SW: {kind: "cancel"}
    SW->>P: settle()
    P-->>T: WAAPI slide back to 0, then peek = null
  end
```

The gesture's lifecycle in `SwipeGesture`. Every `wheel` whose `t` is more than `pause` after the previous event's starts a new gesture from `Undecided`.
```mermaid
stateDiagram-v2
  [*] --> Undecided: wheel, gap > pause
  Undecided --> Undecided: wheel, |Σdx|+|Σdy| < 6 (signal "pending")
  Undecided --> Vertical: |Σdy| >= |Σdx|
  Undecided --> Tracking: |Σdx| > |Σdy|
  Vertical --> Vertical: wheel (signal "scroll")
  Tracking --> Tracking: wheel, |Σdx| < 80 (signal "track")
  Tracking --> Committed: |Σdx| >= 80 (signal "commit")
  Committed --> Committed: wheel (signal "consumed")
  Tracking --> Tracking: idle() (signal "cancel", state kept)
  Vertical --> Undecided: wheel, gap > pause
  Tracking --> Undecided: wheel, gap > pause
  Committed --> Undecided: wheel, gap > pause
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `PagerView`, `Pager` | `ui/src/lib/pager.svelte.ts` | new | The single way to change page: `go` = `view.step`, then slide. Owns the `offset`/`peek` runes, the WAAPI slide (`transform` only) and the reduced-motion skip. Gets the track's width from `bind(track)` |
| `SwipeGesture`, `SwipeSignal`, `SWIPE` | `ui/src/lib/swipe.ts` | new | Pure recogniser (no DOM, no timers): timestamp-gap gesture boundaries, axis lock, threshold, one commit per gesture |
| `swipeable(o)` | `ui/src/lib/swipe.ts` | new | Attachment: `{passive:false}` wheel listener, guards, `deltaMode` to px, the blur before a commit, the idle timer for `cancel`, signals to `Pager` |
| `PageTrack.svelte` | `ui/src/lib/components/` | new | The paged area's layout and slide: live pane in flow (`data-page="live"`), peek pane out of flow (`data-page="peek"`, `inert`, `aria-hidden`), `transform` on an inner wrapper. Exposes the live pane (`bind:live`) |
| `watchDrags(on)` | `ui/src/lib/dnd.ts` | changed (extend) | Reports drag start and drop for task drags, via `monitorForElements` + the private `isDrag` |
| `PageDir`, `ViewState.neighbour`, `periodOf` | `ui/src/lib/view.svelte.ts` | changed (extend) | `PageDir` sits next to `ViewMode` (step already takes `-1 \| 1`). One rule for the next or previous page. `step` = `focusDay(neighbour(dir))`; `#period` = `periodOf(mode, focused)` |
| `App.svelte` | `ui/src/` | changed | `pager = new Pager(view)`; `{@attach swipeable({ pager })}` on `<main>`; ←/→ and ‹ › call `pager.go(±1)`; passes `pager` to TaskList and CalendarGrid |
| `TaskList.svelte` | components | changed | `<PageTrack {pager} bind:live page={page}>` around the rows. The rows move into `{#snippet page(dir)}`. A `$derived` peek day (`view.neighbour(pager.peek)`) and its rows are computed only while `pager.peek` is set. Flip finds its list through `live` |
| `CalendarGrid.svelte` | components | changed | The same for the month's region and the week's columns (`fill`). A `$derived` peek period (`periodOf(mode, view.neighbour(pager.peek))`) runs through the same `cellsOf` as the live one |
| e2e helpers | `test/e2e/calendar.ts` | changed | Locators scoped to `[data-page="live"]` (ARCH-6) |

## Interfaces & contracts
```ts
// ui/src/lib/pager.svelte.ts
import type { PageDir } from "./view.svelte";

/** What a pager steps. ViewState satisfies it. */
export interface PagerView {
  step(dir: PageDir): void;
}

export class Pager {
  /** The slide wrapper's translateX, in px (negative = moved towards the next page). */
  offset: number;            // $state, 0 at rest
  /** Which neighbouring page is rendered beside the live one; null at rest and always under reduced motion. */
  peek: PageDir | null;      // $state
  constructor(view: PagerView);
  /** PageTrack calls this on mount with its slide wrapper (the WAAPI target; the slide distance is the
   *  wrapper's width plus the 2 × --space-1 bleed). Returns the unbind function, which finishes any running
   *  slide and resets offset = 0 and peek = null (a view switch mid-slide never leaves a stale peek).
   *  With no bound track (before the first mount, between views), go() only steps and follow()/settle() do nothing. */
  bind(track: HTMLElement): () => void;
  /** The page follows the fingers: offset = -travel at once; peek = sign(travel) from the next frame (rAF;
   *  slice 5 budget fallback, user-approved). A reversal drops the shown peek at once. A no-op when cssMs("--motion") is 0. */
  follow(travel: number): void;
  /** Changes page now: view.step(dir), then slides from where the page is (travel px, default 0) to rest
   *  over --motion/--ease, with the old page as peek = -dir; at the end peek = null. A slide still running
   *  finishes at once first (never wait). When --motion is 0: step only (no peek, no animation). */
  go(dir: PageDir, travel?: number): void;
  /** A swipe stopped before the threshold: slides back to 0 over --motion-fast, then peek = null. */
  settle(): void;
}
```
```ts
// ui/src/lib/swipe.ts
import type { Pager } from "./pager.svelte";
import type { PageDir } from "./view.svelte";

/** Tuned on a real trackpad in the prototype (settled.md). */
export const SWIPE = {
  /** Total horizontal travel, in px, that commits a page change. */
  threshold: 80,
  /** Travel, in px, after which the gesture locks to its dominant axis. */
  axisLock: 6,
  /** A gap, in ms between event timestamps, that starts a new gesture (touching the trackpad stops momentum). */
  pause: 30,
} as const;

export type SwipeOptions = { threshold: number; axisLock: number; pause: number };

export type SwipeSignal =
  | { kind: "none" }                                  // idle() with nothing to settle
  | { kind: "pending"; horizontal: boolean }          // before the axis locks; horizontal = this event is mostly horizontal
  | { kind: "scroll" }                                // a vertical gesture: leave the event alone
  | { kind: "track"; travel: number }                 // live Σdx (sign = direction; > 0 = next)
  | { kind: "commit"; dir: PageDir; travel: number }  // crossed the threshold now
  | { kind: "consumed" }                              // the rest of a committed gesture: swallow it
  | { kind: "cancel" };                               // idle() while tracking below the threshold

export class SwipeGesture {
  constructor(o?: Partial<SwipeOptions>);
  /** dx, dy in px (dx > 0 = towards the next page; WebKit's deltaX already follows the system scroll
   *  direction). t = WheelEvent.timeStamp: a gap > pause since the previous call starts a new gesture. */
  wheel(dx: number, dy: number, t: number): SwipeSignal;
  /** Called by the attachment's timer ≥ pause ms after the last event. "cancel" while tracking below the
   *  threshold, else "none". It does not end the gesture: the next wheel() decides by its timestamp, so a
   *  late timer (main thread busy) can't split a swipe. */
  idle(): SwipeSignal;
}

export type SwipeTarget = {
  pager: Pick<Pager, "follow" | "go" | "settle">;
  /** Test seam; defaults to SWIPE. */
  options?: Partial<SwipeOptions>;
  /** Test seam; defaults to watchDrags (dnd.ts). */
  drags?: (on: (dragging: boolean) => void) => () => void;
};
/** On App's <main>. A wheel event is ignored (default kept, not passed to the gesture) when its target is
 *  inside [role="dialog"], or is a text field that is document.activeElement, or while watchDrags reports
 *  a drag. preventDefault() for "track" | "commit" | "consumed" and for "pending" when horizontal (AC-10).
 *  On "commit", blurs document.activeElement when it is a text field (a ‹ › press does this natively),
 *  then calls pager.go(dir, travel). deltaMode 1 (lines) × 16 px; 2 (pages) × the target's width. */
export function swipeable(o: SwipeTarget): Attachment<HTMLElement>;
```
```ts
// ui/src/lib/view.svelte.ts (added)
/** -1 = previous page, 1 = next page. */
export type PageDir = -1 | 1;
/** The days a view shows around `day`: the day (list), its week, or its month's grid. #period uses it. */
export function periodOf(mode: ViewMode, day: Date): Period;
// in ViewState:
/** The focused day one page away: ±1 day, ±7 days, or the same day of the next/previous month, clamped.
 *  step(dir) is focusDay(neighbour(dir)). */
neighbour(dir: PageDir): Date;
```
```ts
// ui/src/lib/dnd.ts (added)
/** Calls on(true) when a task drag starts and on(false) when it ends. Returns the cleanup function. */
export function watchDrags(on: (dragging: boolean) => void): () => void;
```
```svelte
<!-- ui/src/lib/components/PageTrack.svelte -->
<!-- page(0) is the live page; page(±1) the peek. fill: grow to the height left over (week columns);
     otherwise shrink to content (list, month), as the wrapped region did. -->
<PageTrack {pager} fill={false} bind:live page={page} />
```

### PageTrack layout contract (ARCH-5)
- **The flex role.** The root takes the flex role of the element it wraps as a child of `main`:
  - without `fill`, `flex: 0 1 auto` (list and month: a short list keeps the hints right under its last row);
  - with `fill`, `flex: 1 1 auto` (the week's columns fill the window).
- **Every level is a shrinkable column.** The root, the slide wrapper and the live pane are all `display: flex; flex-direction: column; min-height: 0`, with the root's `flex`. Without that, a flex item's default `min-height: auto` would stop the region from scrolling and stop the week from filling the window.
- **Clipping and the bleed.** The root clips horizontally only, with `overflow-x: clip` (slice 1 deviation: clipping both axes cut the wide week card's `--bar-shadow` at the bottom), so a transformed page never adds a horizontal scroll. It reproduces `ScrollRegion`'s side bleed: `margin-inline: calc(-1 * var(--space-1)); padding-inline: var(--space-1)`. Rows' tints, drop lines and the week's raised-card shadow therefore keep their outer `--space-1` and aren't cut at the clip edge.
- **The slide wrapper** is `position: relative` and carries the `transform`, so the live and peek panes move together. `pager.bind` gets this wrapper.
- **The live pane** (`data-page="live"`) is in flow, so the track's height always follows the live page and the hints don't jump.
- **The peek pane** (`data-page="peek"`, `inert`, `aria-hidden="true"`) comes after the live pane in the DOM, with:
  - `position: absolute; top: 0; height: 100%; width: 100%`;
  - `left: calc(dir * (100% + 2 * var(--space-1)))`, so it starts past the clip edge, and the slide distance matches;
  - `overflow: hidden`.
- **Regression guards.** The existing AC-29 scroll e2e checks, the check that hints sit under a short list, and a new check that a selected row's tint (and the wide week column's shadow on a Monday) keeps its full width inside the track.

### Live-only state (ARCH-3)
A snippet called with `dir !== 0` renders the **content** only. Everything that belongs to one instance stays with `dir === 0`:
- **Flip targets.** There is no `bind:this` inside the snippet. `createFlip(() => live?.querySelector(".list"))` in TaskList and `createFlip(() => live?.querySelector(".grid"))` in CalendarGrid read the live pane from `bind:live`.
- **Reveal.** Only the live list calls `reveal.rows(tasks)`. The peek renders `tasks.slice(0, FIRST_ROWS)` (ARCH-4).
- **Live-only props.** Selection, editing, the expanded notes, the drop indicator (`dropAt`), the new-task line below a row or at the end, "+N more" expansion and the week expansion are all live-only. The peek passes none of them, and its row callbacks are no-ops (the pane is inert).
- **Regions and drag monitors.** In the list and month peeks the content sits in a plain clipped div, not a `ScrollRegion`, so it gets no `scrollOnDrag` monitor (ARCH-10). The week peek's `DayCell`s keep their own column region; they are inert and live for at most one slide (≤ 160 ms + the swipe). ADR 0021 records this as an amendment to ADR 0020.

### Peek cost cap (ARCH-4)
- A list peek renders at most `FIRST_ROWS` (60) rows.
- A week peek renders at most 60 rows per column.
- A month peek is already capped by `MONTH_CAP` (4 per card) and computes `echoes` only for those cards.
- The peek data (`$derived`) is computed only while `pager.peek !== null`.

### Contract notes
- **Data.** The peek's rows come from the same `TaskStore` reads (`forDay` filtered, or `cellsOf` for a period) for `view.neighbour(peek)`. That data is already loaded (App's `cover` / `coverRange` ±1 period, ADR 0011), so a peek never fetches (AC-16). After a commit, the peek is the old page: `neighbour(-dir)` of the new focus has the same period, and in the list and week views it is exactly the old day.
- **Duplicate DOM during a slide.** While a peek exists, `[data-day]`, `[data-region]` (week only) and row IDs can appear twice. The peek is after the live pane, so `getElementById` / `aria-activedescendant` resolve to the live page. Every e2e helper in `test/e2e/calendar.ts` that uses a CSS locator is scoped to `[data-page="live"]`: `cell`, `cellRows`, `cellRow`, `region`, `columnRegion`, `scrollTops`, `cellDays`, `selectedRow`. Role locators (`listRows`) already skip `aria-hidden` content. This covers every existing spec that pages with ←/→ or ‹ ›, which now slide too (AC-17): `calendar-views`, `calendar-drag`, `days` and `keyboard` (ARCH-6).

## Visual design
The user tried 3 options in `design-options.html` (published as a private Artifact) and **chose A · Follow and snap**:
- While the fingers move, the paged area (rows or grid; not the command bar, header or hints) translates by the travel, 1:1. The neighbouring page sits flush beside it, so it shows as soon as there is travel.
- At 80 px the page commits: the state changes at once, and the page glides the rest of the way over `--motion` (160 ms, `--ease`). The momentum is swallowed.
- If the fingers stop before 80 px, the page springs back over `--motion-fast` (120 ms).
- ←/→ and ‹ › play the same glide from 0 (AC-17).
- Reduced motion: no follow and no peek. The page switches instantly when the swipe commits, and keys switch instantly too (AC-15).
- Rejected: B (nudge then slide) and C (edge hint). The user preferred seeing the neighbouring page.

## Data model & migrations
None.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Change page (day/week/month, clamp, side effects) | **Reuse** | `ViewState.step` and the existing `$effect.pre` blocks on offset/period | AC-14: exactly the key's effect |
| The next/previous page's day and period | **Extend** | `ViewState.neighbour(dir)` (used by `step`), `periodOf(mode, day)` (used by `#period`) | One rule for `step` and the peek (ARCH-2) |
| A grid period's cells | **Extract (within CalendarGrid)** | a local pure `cellsOf(days)` used by the live `cells` `$derived` and the peek's | The peek must show the same cells as the live page |
| Rows of a page | **Extract (within each view)** | a `{#snippet page(dir)}` in TaskList and in CalendarGrid, replacing the inline markup | Same rows as the live page, not a copy. Live-only state is listed above |
| Text-field guard | **Reuse** | `isTextField` (`keys.ts:18`) | The keys' rule |
| Popover detection | **Reuse** | `Popover.svelte`'s `role="dialog"` | The one overlay component (tenet 2) |
| Drag in progress | **Extend** | `dnd.ts`: `watchDrags(on)` on `monitorForElements` + `isDrag`, like `scrollOnDrag`; the start is reported on `onGenerateDragPreview` (slice 4: `onDragStart` comes a frame late) | pragmatic-dnd stays in `dnd.ts` (ADR 0007) |
| Motion timing and reduced motion | **Reuse** | `cssMs("--motion")`, `cssVar("--ease")`; skip when 0 (the `flip.ts` idiom) | The project's reduced-motion idiom |
| First-slice row cap | **Reuse** | `FIRST_ROWS` (`reveal.svelte.ts:24`) | The same "render what shows" cap |
| Wheel gesture recognition | **New** | `SwipeGesture` (`swipe.ts`) | Nothing similar exists; pure and table-tested |
| Page slide and track | **New** | `Pager` + `PageTrack` | Nothing similar exists; App-owned like `Grace`/`Filter` |

## Architecture compliance
| Rule | How this design honors it |
|---|---|
| The UI reaches the core only through `client.ts` | No new data access; the peek reads prefetched `TaskStore` data |
| The Wails runtime only for window concerns | Webview wheel events only. WKWebView back/forward gestures stay off (`main.go` is unchanged) |
| One drag mechanism (ADR 0007) | `watchDrags` lives in `dnd.ts` |
| ADR 0020: only the mounted view registers keys and a monitor | Unchanged for keys and `monitorTasks`. Two bounded exceptions are recorded in ADR 0021: the inert week peek's column regions, and App's passive `watchDrags` observer |
| Tenets 2 and 7: one screen, minimal chrome | No new controls or overlays |
| Tenet 9: never wait | `view.step` runs at commit, before the animation; a new page change finishes a running slide at once; no fetches; the peek is capped |
| design.md: only `transform`/`opacity` animate; reduced motion | The slide animates `transform` only; skipped when `--motion` is 0 |
| Conventions: scroll regions, not the document (AC-29) | PageTrack's layout contract keeps the regions' flex roles; `overflow: clip` |
| Abstractions: `Hints` is the only footer | Hints are unchanged |

## AC → component map
**How the e2e tests drive gestures (no wall-clock sleeps, per conventions).** A helper (`swipe(page, deltas, { t, step = 8 })`, in `fixtures.ts`) dispatches one burst of synthetic `WheelEvent`s on `main` inside one `page.evaluate`. Before dispatching, it gives each event an explicit timestamp, `Object.defineProperty(ev, "timeStamp", { value: t + i * step })`, because the fake clock doesn't control `timeStamp`. Consecutive swipes are later bursts with `t` past the previous burst's last stamp plus 31 ms. Nothing waits on real time, so AC-6 and AC-7 are deterministic. The idle timer that settles an uncommitted swipe is a `setTimeout`, advanced with `page.clock.runFor(31)`. The `swipeable` unit tests in jsdom use the same `defineProperty` stamps. The scroll ACs (AC-9, AC-10) use trusted `page.mouse.wheel(dx, dy)` single events, so the default scroll really happens.

| AC | Components | Test level |
|---|---|---|
| AC-1, AC-2 list next/prev | swipeable → SwipeGesture → Pager.go → ViewState.step | e2e (`swipe.spec.ts`), unit (`swipe.test.ts`) |
| AC-3 week, AC-4 month (clamp) | the same; `ViewState.neighbour` | e2e; unit (`view.test.ts`: neighbour == step for each mode, including Jan 31 → Feb 28) |
| AC-5 direction | SwipeGesture sign | unit (table), e2e (negative dx) |
| AC-6 one page per gesture | SwipeGesture `consumed` across a long momentum tail with gaps < 30 ms, including a **simulated stall** (a 60 ms late call whose `t` still shows a 16 ms gap) | unit; e2e (one long burst) |
| AC-7 consecutive swipes | timestamp gap > 30 ms → new gesture | unit (3 bursts separated by 31 ms gaps = 3 commits; one with 29 ms gaps = 1), e2e (3 bursts with stamped gaps of 31 ms, no sleeps) |
| AC-8 below the threshold | `idle()` → `cancel` → Pager.settle | unit, e2e (`clock.runFor`, no page change, peek gone) |
| AC-9 vertical unchanged, AC-10 drift not scrolled | axis lock; `pending` horizontal and later horizontal signals get preventDefault | unit; e2e (trusted wheel, `scrollTop` equal before and after for AC-10, changed for AC-9) |
| AC-11 during a drag | swipeable + `watchDrags` | unit (the `drags` seam), e2e (a burst while a row is held, using the `calendar-drag` press/move helpers) |
| AC-12 focused text field | swipeable guard | unit (jsdom), e2e (title edit focused, pointer over it) |
| AC-13 over a popover | swipeable guard (`[role=dialog]`) | e2e (link popover via `l`) |
| AC-14 same side effects | Pager.go → ViewState.step; existing effects | e2e (expanded month week and selection: swipe vs →) |
| AC-15 reduced motion | Pager (`cssMs` 0): no follow, no peek, no animation | unit (`pager.test.ts`, which also covers `go` with no bound track, and an unbind mid-slide resetting peek/offset), e2e (`reducedMotion: "reduce"`: no `[data-page=peek]`, no animations) |
| AC-16 no waiting | prefetch (ADR 0011); `go` steps before the slide | e2e with `setDelay`: rows visible right after the swipe |
| AC-17 keys and buttons | App → Pager.go | unit (Pager), e2e (→ and › start a slide with the old page as peek; instant under reduced motion) |
| Regression | PageTrack layout, live-only flip target | e2e: the existing AC-29 scroll/hint checks; a reorder (Alt+↓) after a swipe still slides (flip target intact) |
| Perf (tenet 9) | peek cap | e2e frame timing (`fakeClock: false`): first wheel → first transformed frame < 16 ms, and commit → new page painted < 50 ms, on the worst list (~500 carried-over rows today) and on a busy month |

## Security considerations
None: local UI input handling. No new data, storage, IPC or permissions.

## Alternatives considered
### Detect a new swipe by deltas rising again during momentum — rejected
Prototype v2 did this. On the user's real trackpad, one swipe moved several pages depending on its speed (settled.md).
### End a gesture with a wall-clock timer — rejected (review r1, ARCH-1)
The commit mounts a page synchronously. A 30 ms `setTimeout` that is overdue by then can run between queued momentum events and split one swipe into two. Event timestamps record when the input happened.
### Keep the neighbouring pages always mounted — rejected
That triples the steady-state rows, works against the 50 ms view-switch budget, and leaves duplicate `[data-day]` and row IDs in the DOM at rest.
### A second TaskList / CalendarGrid instance for the neighbour — rejected
Each one installs `svelte:window onkeydown`, a drag monitor and drop targets (`TaskList.svelte:442`, `CalendarGrid.svelte:530`).
### A separate read-only "preview" row component — rejected
It would copy TaskRow's look. The snippet reuses the real rows.
### Animate first, then step at the end of the slide — rejected
State and header would lag 160 ms behind (tenet 9), and AC-14 tests would wait on motion.
### Native NSEvent gesture phases via Wails — rejected
Wails is for window concerns only, and the timestamp rule works in the webview.

## Risks & open points
- **Mouse Shift+wheel (ARCH-11).** A stepped mouse wheel may send notches more than 30 ms apart that never reach 80 px each, so Shift+wheel might never page. The spec lists it as an edge case. It is a human check on a real mouse during verification. If it fails, the spec edge case is narrowed to "trackpad and Magic Mouse", and it is not worked around.
- **WebKit merging wheel events under load (r2 ARCH-8).** If WebKit merges momentum events while the page is busy (a commit mounting a busy month), a merged event carries a newer timestamp, and the gap to the previous one could exceed 30 ms. That would start a new gesture and could commit a second page. It is a **real-app check** during verification: a fast, long swipe on the busiest month must move exactly one page. If it fails, the documented fallback is to start a new gesture on a gap only when that first event's |dx| is below the threshold (a merged momentum delta is large, while a new swipe's first delta is small). That fallback would get a unit case.
- **Popovers inside the track.** A `transform` breaks `position: fixed` for descendants. LinkPopover renders outside the track (`TaskList.svelte:503`). Scheduling's future date popover must render outside `PageTrack` too; this will be noted for that feature.
- **Parallel features.** subtasks (#8) and scheduling (#9) touch `TaskList.svelte`. Moving the rows into a snippet is a mechanical slice of its own, so rebases stay simple. TaskRow is not touched.
- **The pause value was tuned on one trackpad** (30 ms). It is one constant (`SWIPE.pause`).
- **Wheel during a native drag.** WebKit may send no wheel events during an HTML5 drag; the guard is tested anyway.

## Proposed ADRs
- **`docs/adr/0021-swipe-paging.md`.** It is the next free number (main and subtasks reach 0020, scheduling has none above 0016); re-check every branch and worktree before writing it. It records:
  - every page change goes through one `Pager`: step first, then the slide;
  - wheel gestures are split by a 30 ms gap in event timestamps and commit once at 80 px;
  - neighbouring pages render only during a slide: inert, capped, from the view's own row snippet with live-only state excluded;
  - it **amends ADR 0020** in two ways:
    - during a slide, an inert copy of the week's day columns may exist beside the mounted view;
    - App holds one passive, observe-only drag watcher (`watchDrags`, for the swipe guard), while drop handling stays with the mounted view's `monitorTasks`.
