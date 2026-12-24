<!--
  Copyright 2026 Ignasi Barrera

  Licensed under the Apache License, Version 2.0 (the "License");
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
-->

<script lang="ts">
  import { onMount, tick, untrack } from "svelte";
  import { Browser, Events, Window } from "@wailsio/runtime";
  import { createPlannerClient } from "./lib/api/client";
  import { createSyncClient } from "./lib/api/sync";
  import { addDays, dayKey, monthParts, toPbDate } from "./lib/day";
  import { Filter } from "./lib/filter.svelte";
  import { Grace } from "./lib/grace.svelte";
  import { TaskFilters } from "./lib/task-filters.svelte";
  import { isTextField } from "./lib/keys";
  import { setOpener } from "./lib/openurl";
  import { Pager } from "./lib/pager.svelte";
  import type { StatusCounts } from "./lib/phase";
  import { PRIORITY_KEYS } from "./lib/priority";
  import type { FilterCounts } from "./lib/filter-rules";
  import { TaskStore } from "./lib/stores/tasks.svelte";
  import { Minute } from "./lib/minute.svelte";
  import { SyncState } from "./lib/sync.svelte";
  import { wailsShell } from "./lib/shell";
  import { swipeable } from "./lib/swipe";
  import { THEME_SYSTEM_NOTICE, ThemeState } from "./lib/theme.svelte";
  import type { Theme } from "./lib/theme";
  import { Today } from "./lib/today.svelte";
  import { dayName, ViewState } from "./lib/view.svelte";
  import { WindowFit } from "./lib/windowfit";
  import CalendarGrid from "./lib/components/CalendarGrid.svelte";
  import { REGION } from "./lib/components/ScrollRegion.svelte";
  import TaskList from "./lib/components/TaskList.svelte";
  import ViewTabs from "./lib/components/ViewTabs.svelte";
  import FilterStrip from "./lib/components/FilterStrip.svelte";
  import Notice from "./lib/components/Notice.svelte";
  import ErrorPanel from "./lib/components/ErrorPanel.svelte";
  import ShortcutHelp from "./lib/components/ShortcutHelp.svelte";
  import ThemeMenu from "./lib/components/ThemeMenu.svelte";
  import SyncMenu from "./lib/components/SyncMenu.svelte";
  import { errors } from "./lib/errors.svelte";

  // Notes links open in the system's default handler, through the shell (ADR 0023).
  setOpener(Browser);
  const store = new TaskStore(createPlannerClient());
  // The list follows the day: past midnight the heading and the list move to the new today,
  // while selection and editing, kept by task ID, stay as they were.
  const today = new Today();
  // The time of day, by the minute: reminder chips take the accent within the hour.
  const minute = new Minute();
  // Sync (ADR 0036): this device's sync status, kept current while the app runs.
  const sync = new SyncState(createSyncClient());
  // The grace periods and the `/` filter belong to the app, not to a view, so they survive a
  // switch of view.
  const grace = new Grace();
  const filter = new Filter();
  // The priority and status filters, with their own grace periods: a row that stops matching
  // stays a moment. A selection change ends them.
  const filters = new TaskFilters(new Grace());
  // The filter strip under the header: hidden at start (in memory), shown by the filter icon.
  let stripOpen = $state(false);
  const filterCount = $derived(filters.priorities.size + filters.statuses.size);
  // The desktop shell's events (a notification click, the notification permission), behind a
  // seam the views get.
  const shell = wailsShell(Events);
  // The theme (ADR 0027): the user's choice, or the macOS appearance for System, written to the
  // root before mount (the window shows only after the first paint) and handed to the shell so
  // the native window follows.
  const theme = new ThemeState({
    root: document.documentElement,
    scheme: matchMedia("(prefers-color-scheme: dark)"),
    shell,
  });
  // The view shown (list, week or month), its focused day as an offset from today (← and →
  // move it by a period; kept as an offset, so the view of today follows a rollover at midnight)
  // and the selection, shared by every view.
  const view = new ViewState(today);
  // The page turn (ADR 0021): ←/→ and ‹ › change the page through it, so they all slide the same.
  const pager = new Pager(view);
  const day = $derived(view.focused);
  const offset = $derived(view.offset);
  const grid = $derived(view.mode !== "list");
  // What a task added while filtered stays shown for: the list's day, or the grid's period. When it
  // changes, the filters forget the tasks added under it.
  const shownSpan = $derived(
    grid ? `${view.mode}|${dayKey(toPbDate(view.period.days[0]))}` : dayKey(toPbDate(day)),
  );
  $effect(() => {
    void shownSpan;
    untrack(() => filters.forgetAdded());
  });
  const short = (d: Date, o: Intl.DateTimeFormatOptions) => d.toLocaleDateString(undefined, o);
  /** The list's header: "Tue, Dec 1", with "Yesterday" or "Tomorrow" in place of the weekday. */
  const heading = $derived(
    `${offset === -1 ? "Yesterday" : offset === 1 ? "Tomorrow" : short(day, { weekday: "short" })}, ${short(day, { month: "short", day: "numeric" })}`,
  );
  /** What ‹ and › step by: "day", "week" or "month". */
  const unit = $derived(view.mode === "list" ? "day" : view.mode);
  // The list loads around its day; a grid loads its period plus one period each side, so a step
  // never shows an empty grid (ADR 0011).
  $effect(() => {
    if (!grid) return store.cover(day);
    const { from, to } = view.period;
    const span = view.mode === "week" ? 7 : 42;
    store.coverRange(addDays(from, -span), addDays(to, span));
  });

  // The window fits the view shown (AC-28): on launch, before the window first shows, and on
  // every switch of view or month of another height, after the view renders. A manual resize
  // lasts until then. `fitted` is the launch's fit, which the first Show waits for.
  const fit = new WindowFit(Window);
  const weeks = $derived(view.period.days.length / 7);
  let fitted: Promise<void> = Promise.resolve();
  $effect(() => {
    fitted = fit.fit(view.mode, weeks);
  });

  // A switch of view starts its content region at the top, whatever the last view was scrolled
  // to; then the selected row, if any, comes into view. After the new view renders (tick), so
  // its rows exist and their focus has already moved, and again once the window has its new
  // size (WebKit scrolls to the focused element on a resize). Only the regions scroll (AC-29):
  // the list's or the month's one, or each week column.
  const top = () => {
    for (const region of document.querySelectorAll(REGION)) region.scrollTo(0, 0);
    document
      .querySelector("main [role=option][aria-selected=true]")
      ?.scrollIntoView?.({ block: "nearest" });
  };
  $effect(() => {
    void view.mode;
    void tick().then(top);
    void fitted.then(top);
  });

  /**
   * Whether the shortcuts panel and the appearance menu are open: never at launch, at most one at
   * a time, and a view switch closes them.
   */
  let help = $state(false);
  let appearance = $state(false);
  let syncing = $state(false);
  $effect(() => {
    void view.mode;
    help = false;
    appearance = false;
  });

  /** A theme picked in the appearance menu; going back to System says so (it may look the same). */
  function chooseTheme(t: Theme) {
    if (theme.choose(t) && t === "system") store.notify(THEME_SYSTEM_NOTICE);
  }

  // App-wide keys, from anywhere but a text field (where they act on the text), like the list's:
  // `h` toggles show completed, `3`/`2`/`1`/`0` select (or clear) the high, medium, low or no
  // priority filter like a click on the counter, ←/→ (without Shift, which selects days in a
  // grid) step to the previous or next day, week or month, `t` back to today, `L`/`w`/`m` show
  // the list, week or month, `?` shows or hides the shortcuts, Esc closes them, Cmd+Z undoes
  // and Cmd+Shift+Z redoes.
  function keydown(e: KeyboardEvent) {
    if (e.defaultPrevented || e.isComposing || isTextField(e.target)) return;
    // Esc closes the shortcuts and does nothing else. This relies on App's window listener being
    // added before the views' (they mount after store.ready) and on the views skipping a
    // defaultPrevented key. A row popover's Esc never gets here: it stops it itself.
    if (e.key === "Escape" && help) {
      e.preventDefault();
      help = false;
      return;
    }
    if (e.metaKey && !e.ctrlKey && !e.altKey && e.key.toLowerCase() === "z") {
      e.preventDefault();
      if (e.shiftKey) store.redo();
      else store.undo();
      return;
    }
    if (e.metaKey || e.ctrlKey || e.altKey) return;
    if (e.key === "h") store.showCompleted = !store.showCompleted;
    else if (Object.hasOwn(PRIORITY_KEYS, e.key)) filters.togglePriority(PRIORITY_KEYS[e.key]);
    else if (e.key === "ArrowLeft" && !e.shiftKey) pager.go(-1);
    else if (e.key === "ArrowRight" && !e.shiftKey) pager.go(1);
    else if (e.key === "t") view.home();
    else if (e.key === "L") view.switchTo("list");
    else if (e.key === "w") view.switchTo("week");
    else if (e.key === "m") view.switchTo("month");
    else if (e.key === "?") {
      help = !help;
      appearance = false;
    } else return;
    e.preventDefault();
  }

  onMount(() => {
    today.start();
    minute.start();
    sync.start();
    // A click on a notification shows its task (the list honours view.pendingReveal once the
    // task is loaded). Listening first, then ready: the shell keeps a click that launched the
    // app until then.
    const stopReveal = shell.onReveal((r) => view.reveal(r.id, r.day));
    shell.ready();
    store
      .start()
      .then(() => errors.ready(`${store.tasks.size} tasks loaded`))
      .catch((err) => errors.report(err, "Couldn't load your tasks"))
      // The window starts hidden; show it once the first view is in the DOM, at the view's size.
      // Not after requestAnimationFrame: WebKit runs no frames in a hidden window, so it would
      // never fire. Outside the desktop app (e2e) there is no window to show; the core's
      // fallback in main.go shows it anyway if this fails.
      .finally(
        () =>
          void Promise.all([fitted, tick()]).then(() =>
            Window.Show().catch((err) => errors.warn(err, "Couldn't show the window")),
          ),
      );
    return () => {
      stopReveal();
      today.stop();
      minute.stop();
      sync.stop();
      store.stop();
      grace.dispose();
      filters.grace.dispose();
      theme.destroy();
    };
  });
</script>

<svelte:window onkeydown={keydown} />

<main class:wide={grid} {@attach swipeable({ pager })}>
  <div class="drag" aria-hidden="true"></div>
  <Notice notice={store.notice} ondismiss={() => (store.notice = null)} />
  <ErrorPanel />
  {#if store.ready}
    {#if grid}
      <CalendarGrid
        {store}
        {view}
        {pager}
        {grace}
        {filter}
        {filters}
        {shell}
        today={today.date}
        now={minute.date}
      >
        {#snippet header(counts: StatusCounts, options: FilterCounts)}
          {@render head(counts, options)}
        {/snippet}
      </CalendarGrid>
    {:else}
      <TaskList
        {store}
        {view}
        {pager}
        today={today.date}
        now={minute.date}
        dayName={dayName(day, offset)}
        {grace}
        {filter}
        {filters}
        {shell}
      >
        {#snippet header(counts: StatusCounts, options: FilterCounts)}
          {@render head(counts, options)}
        {/snippet}
      </TaskList>
    {/if}
  {/if}
  <SyncMenu
    {sync}
    now={minute.date}
    open={syncing}
    ontoggle={() => {
      syncing = !syncing;
      appearance = false;
      help = false;
    }}
    onclose={() => (syncing = false)}
  />
  <ThemeMenu
    choice={theme.choice}
    system={theme.system}
    open={appearance}
    ontoggle={() => {
      appearance = !appearance;
      help = false;
      syncing = false;
    }}
    onclose={() => (appearance = false)}
    onchoose={chooseTheme}
  />
  <ShortcutHelp
    mode={view.mode}
    open={help}
    ontoggle={() => {
      help = !help;
      appearance = false;
      syncing = false;
    }}
    onclose={() => (help = false)}
  />
</main>

<!-- The header: ‹ the day or period ›, Today when away from it, the counts by status (whose
     "N done" toggles show completed) and the view selector; under it, the filter strip (each
     priority and status with its count). -->
{#snippet head(counts: StatusCounts, options: FilterCounts)}
  <header class="head">
    <nav class="days" aria-label="Days">
      <button
        type="button"
        class="step"
        aria-label={`Previous ${unit}`}
        title={`Previous ${unit} (←)`}
        onclick={() => pager.go(-1)}
      >
        <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M10 3.8 5.8 8l4.2 4.2" /></svg>
      </button>
      {#if view.mode === "month"}
        <!-- The month's title: "December" large, its year muted. -->
        <span class="period month" aria-live="polite">
          {#each monthParts(view.focused) as part, i (i)}
            {#if part.type === "year"}<span class="year">{part.value}</span>{:else}{part.value}{/if}
          {/each}
        </span>
      {:else if grid}
        <span class="period" aria-live="polite">{view.period.label}</span>
      {:else}
        <h1 aria-live="polite">{heading}</h1>
      {/if}
      <button
        type="button"
        class="step"
        aria-label={`Next ${unit}`}
        title={`Next ${unit} (→)`}
        onclick={() => pager.go(1)}
      >
        <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M6 3.8 10.2 8 6 12.2" /></svg>
      </button>
      {#if offset !== 0}
        <button type="button" class="back" title="Back to today (t)" onclick={() => view.home()}>
          Today
        </button>
      {/if}
    </nav>
    <span class="count">
      {counts.open} open&nbsp;·
      <span class:doing={counts.doing > 0}>
        {counts.doing} in progress
      </span>&nbsp;·
      <!-- The done count is the show completed toggle; its name keeps the words. -->
      <button
        type="button"
        class="done"
        aria-label={`Show completed (${counts.done} done)`}
        title={`${store.showCompleted ? "Hide" : "Show"} completed (h)`}
        aria-pressed={store.showCompleted}
        onclick={() => (store.showCompleted = !store.showCompleted)}
      >
        {counts.done} done
      </button>
    </span>
    <!-- Shows or hides the filter strip; accented, with how many values, while a filter is on. -->
    <button
      type="button"
      class="filters"
      class:on={filters.active}
      aria-pressed={stripOpen}
      aria-label={filters.active ? `Filters: ${filterCount} on` : "Filters"}
      title={`${stripOpen ? "Hide" : "Show"} filters`}
      onclick={() => (stripOpen = !stripOpen)}
    >
      <svg viewBox="0 0 14 14" aria-hidden="true">
        <path d="M2.3 3h9.4L8.2 7.1v3.4L5.8 11.8V7.1z" />
      </svg>
      {#if filters.active}<span class="n">{filterCount}</span>{/if}
    </button>
    <div class="views"><ViewTabs {view} /></div>
  </header>
  <!-- The priority and status filters, one click per value (unified-filters), hidden until the
       filter icon shows them. -->
  {#if stripOpen}
    <FilterStrip counts={options} {filters} onclear={() => filters.clear()} />
  {/if}
{/snippet}

<style>
  /*
    A window-high column that never scrolls itself (AC-29): the bar and the header stay put, and
    only the view's content region below them scrolls (ScrollRegion). Its bottom padding is the
    strip the shortcuts ? sits in (ShortcutHelp).
  */
  main {
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    height: 100vh;
    max-width: 720px;
    margin: 0 auto;
    padding: 0 var(--space-4) var(--corner-strip);
  }
  main > :global(*) {
    flex: none;
  }
  /* The grids use the whole window: seven columns need the width. */
  main.wide {
    max-width: none;
  }
  /*
    A grid's space below the header is the header's, not the grid's, so the month's weekday row
    sits at the top of its scroll region and never moves (AC-29).
  */
  main.wide .head {
    margin-bottom: calc(var(--space-1) + var(--space-2));
  }
  /* The hidden title bar: a strip to drag the window by. */
  .drag {
    --wails-draggable: drag;
    height: 38px;
  }
  .head {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 4px 10px;
    padding: 0 var(--space-3) var(--space-2);
    border-bottom: 1px solid var(--separator);
  }
  .days {
    display: flex;
    align-items: center;
    gap: 2px;
    margin-left: -6px;
  }
  h1,
  .period {
    margin: 0;
    padding: 0 2px;
    font-size: var(--text-sm);
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    white-space: nowrap;
  }
  /* The month view's title: large, the year set apart in a quieter tone. */
  .period.month {
    padding: 0 4px;
    font-size: var(--text-xl);
    text-transform: none;
    letter-spacing: -0.01em;
  }
  .year {
    font-weight: 400;
    color: var(--text-muted);
  }
  button {
    all: unset;
    border-radius: var(--radius);
    transition:
      background var(--motion-fast) var(--ease),
      color var(--motion-fast) var(--ease);
  }
  button:hover {
    background: var(--surface-hover);
    color: var(--text);
  }
  button:focus-visible {
    box-shadow: inset 0 0 0 1px var(--focus);
  }
  .step {
    display: grid;
    place-items: center;
    width: 22px;
    height: 22px;
    color: var(--text-muted);
  }
  .step svg {
    width: 14px;
    height: 14px;
    fill: none;
    stroke: currentColor;
    stroke-width: 1.8px;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  /* Shown only away from today. */
  .back {
    margin-left: 4px;
    padding: 2px 7px;
    font-size: 11px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--accent);
    background: var(--surface-selected);
  }
  .count {
    font-size: var(--text-sm);
    color: var(--text-muted);
    font-variant-numeric: tabular-nums;
  }
  .doing {
    color: var(--accent);
  }
  /* The view selector sits at the right. */
  .views {
    margin-left: auto;
    display: flex;
  }
  /* "N done", the show completed toggle: a dotted underline at rest, the accent when on. */
  .done {
    padding: 1px 3px;
    margin: 0 -3px;
    border-radius: 4px;
    text-decoration: underline dotted var(--text-faint);
    text-underline-offset: 3px;
  }
  .done[aria-pressed="true"] {
    color: var(--accent);
    text-decoration: underline solid currentColor;
  }
  /* The filter strip's toggle: a funnel after "N done", the accent and a count while filtering. */
  .filters {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    height: 22px;
    padding: 0 5px;
    margin-left: -4px;
    color: var(--text-muted);
    font-size: var(--text-xs);
    font-weight: 600;
    font-variant-numeric: tabular-nums;
  }
  .filters svg {
    width: 13px;
    height: 13px;
    fill: none;
    stroke: currentColor;
    stroke-width: 1.5px;
    stroke-linejoin: round;
  }
  .filters[aria-pressed="true"] {
    background: var(--surface-selected);
    color: var(--text);
  }
  .filters.on {
    color: var(--accent);
  }
</style>
