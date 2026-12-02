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
  import { onMount, tick } from "svelte";
  import { Window } from "@wailsio/runtime";
  import { createPlannerClient } from "./lib/api/client";
  import { addDays } from "./lib/day";
  import { Filter } from "./lib/filter.svelte";
  import { Grace } from "./lib/grace.svelte";
  import { isTextField } from "./lib/keys";
  import { TaskStore } from "./lib/stores/tasks.svelte";
  import { Today } from "./lib/today.svelte";
  import TaskList from "./lib/components/TaskList.svelte";
  import Notice from "./lib/components/Notice.svelte";
  import ErrorPanel from "./lib/components/ErrorPanel.svelte";
  import { errors } from "./lib/errors.svelte";

  const store = new TaskStore(createPlannerClient());
  // The list follows the day: past midnight the heading and the list move to the new today,
  // while selection and editing, kept by task ID, stay as they were.
  const today = new Today();
  // The grace periods and the `/` filter belong to the app, not to a view, so they survive a
  // switch of view.
  const grace = new Grace();
  const filter = new Filter();
  // The day shown, in days from today (← and → move it). Kept as an offset, so the view of
  // today follows a rollover at midnight.
  let offset = $state(0);
  const day = $derived(addDays(today.date, offset));
  const short = (d: Date, o: Intl.DateTimeFormatOptions) => d.toLocaleDateString(undefined, o);
  const monthDay = $derived(short(day, { month: "short", day: "numeric" }));
  /** The header: "Tue, Dec 1", with "Yesterday" or "Tomorrow" in place of the weekday. */
  const heading = $derived(
    `${offset === -1 ? "Yesterday" : offset === 1 ? "Tomorrow" : short(day, { weekday: "short" })}, ${monthDay}`,
  );
  /** How the day reads in a sentence ("Add … to tomorrow"). */
  const dayName = $derived(
    offset === 0
      ? "today"
      : offset === -1
        ? "yesterday"
        : offset === 1
          ? "tomorrow"
          : `${short(day, { weekday: "short" })}, ${monthDay}`,
  );
  $effect(() => store.cover(day));

  // App-wide keys, from anywhere but a text field (where they act on the text), like the list's:
  // `h` toggles show completed, ←/→ go to the previous or next day, `t` back to today, Cmd+Z
  // undoes and Cmd+Shift+Z redoes.
  function keydown(e: KeyboardEvent) {
    if (e.defaultPrevented || e.isComposing || isTextField(e.target)) return;
    if (e.metaKey && !e.ctrlKey && !e.altKey && e.key.toLowerCase() === "z") {
      e.preventDefault();
      if (e.shiftKey) store.redo();
      else store.undo();
      return;
    }
    if (e.metaKey || e.ctrlKey || e.altKey) return;
    if (e.key === "h") store.showCompleted = !store.showCompleted;
    else if (e.key === "ArrowLeft") offset -= 1;
    else if (e.key === "ArrowRight") offset += 1;
    else if (e.key === "t") offset = 0;
    else return;
    e.preventDefault();
  }

  onMount(() => {
    today.start();
    store
      .start()
      .then(() => errors.ready(`${store.tasks.size} tasks loaded`))
      .catch((err) => errors.report(err, "Couldn't load your tasks"))
      // The window starts hidden; show it once the first view is in the DOM. Not after
      // requestAnimationFrame: WebKit runs no frames in a hidden window, so it would never fire.
      // Outside the desktop app (e2e) there is no window to show; the core's fallback in
      // main.go shows it anyway if this fails.
      .finally(
        () =>
          void tick().then(() =>
            Window.Show().catch((err) => errors.warn(err, "Couldn't show the window")),
          ),
      );
    return () => {
      today.stop();
      store.stop();
      grace.dispose();
    };
  });
</script>

<svelte:window onkeydown={keydown} />

<main>
  <div class="drag" aria-hidden="true"></div>
  <Notice notice={store.notice} ondismiss={() => (store.notice = null)} />
  <ErrorPanel />
  {#if store.ready}
    <TaskList {store} {day} today={today.date} {offset} {dayName} {grace} {filter}>
      {#snippet header({ open, doing }: { open: number; doing: number })}
        <header class="head">
          <nav class="days" aria-label="Days">
            <button
              type="button"
              class="step"
              aria-label="Previous day"
              title="Previous day (←)"
              onclick={() => (offset -= 1)}
            >
              <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M10 3.8 5.8 8l4.2 4.2" /></svg>
            </button>
            <h1 aria-live="polite">{heading}</h1>
            <button
              type="button"
              class="step"
              aria-label="Next day"
              title="Next day (→)"
              onclick={() => (offset += 1)}
            >
              <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M6 3.8 10.2 8 6 12.2" /></svg>
            </button>
            {#if offset !== 0}
              <button
                type="button"
                class="back"
                title="Back to today (t)"
                onclick={() => (offset = 0)}
              >
                Today
              </button>
            {/if}
          </nav>
          <span class="count">
            {open} open{#if doing > 0}&nbsp;· <span class="doing">{doing} in progress</span>{/if}
          </span>
          <button
            type="button"
            class="toggle"
            aria-pressed={store.showCompleted}
            onclick={() => (store.showCompleted = !store.showCompleted)}
          >
            <span class="switch" aria-hidden="true"><i></i></span>
            Show completed
          </button>
        </header>
      {/snippet}
    </TaskList>
  {/if}
</main>

<style>
  main {
    max-width: 720px;
    margin: 0 auto;
    padding: 0 var(--space-4) var(--space-6);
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
    margin-bottom: var(--space-1);
    border-bottom: 1px solid var(--separator);
  }
  .days {
    display: flex;
    align-items: center;
    gap: 2px;
    margin-left: -6px;
  }
  h1 {
    margin: 0;
    padding: 0 2px;
    font-size: var(--text-sm);
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    white-space: nowrap;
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
  /* A small switch, quiet until it is on. */
  .toggle {
    margin-left: auto;
    display: inline-flex;
    align-items: center;
    gap: 7px;
    padding: var(--space-1) 6px;
    font-size: var(--text-sm);
    color: var(--text-muted);
  }
  .switch {
    position: relative;
    flex: none;
    width: 22px;
    height: 13px;
    border-radius: 99px;
    background: var(--text-faint);
    transition: background var(--motion) var(--ease);
  }
  .switch i {
    position: absolute;
    top: 2px;
    left: 2px;
    width: 9px;
    height: 9px;
    border-radius: 50%;
    background: var(--surface);
    transition: transform var(--motion) var(--ease);
  }
  .toggle[aria-pressed="true"] {
    color: var(--text);
  }
  .toggle[aria-pressed="true"] .switch {
    background: var(--accent);
  }
  .toggle[aria-pressed="true"] .switch i {
    transform: translateX(9px);
  }
</style>
