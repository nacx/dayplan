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

<!--
  The reminder picker (`r`, or a click on the row's reminder): the quick choices as a 2×2 grid of
  chips (In 1 hour, Later today before 17:00, Tomorrow, Next week), each with its time, which own
  the focus: ←/→/↑/↓ move, Enter or a click picks, and 1–4 pick directly. Below, a month calendar
  and a 24-hour time field (TimeField) with −15/+15 steps set a custom date and time; Set (or
  Enter in the field) only works for a time in the future. Remove reminder (or Backspace) clears it. Picking closes
  the picker and the focus goes back to the row; Esc closes it without changes. When the shell
  reports notifications off, a one-line hint links to System Settings; reminders are set anyway.
-->
<script lang="ts">
  import { untrack } from "svelte";
  import type { Attachment } from "svelte/attachments";
  import type { Task } from "../../gen/dayplan/v1/planner_pb";
  import type { ShellBridge } from "../shell";
  import type { TaskStore } from "../stores/tasks.svelte";
  import {
    addMinutes,
    combine,
    hhmm,
    parseTime,
    quickChoices,
    reminderLabel,
    reminderWhen,
    type QuickChoice,
  } from "../time";
  import MiniCalendar from "./MiniCalendar.svelte";
  import Popover from "./Popover.svelte";
  import TimeField from "./TimeField.svelte";

  /** The time a custom reminder starts at when the task has none. */
  const DEFAULT_TIME = "09:00";
  /** What the steppers move the time by, in minutes. */
  const STEP = 15;
  /** The chips' columns: ↑/↓ move by a row. */
  const COLUMNS = 2;

  let {
    store,
    task,
    anchor,
    shell,
    now,
    onclose,
  }: {
    store: TaskStore;
    /** The task the reminder is for. */
    task: Task;
    /** The task's row. */
    anchor: HTMLElement;
    /** The notification status comes from the shell. */
    shell: ShellBridge;
    /** The current minute: the choices' times follow it. */
    now: Date;
    onclose: () => void;
  } = $props();

  /**
   * The time the choices are shown for: read when the picker opens and again on every new
   * minute (the minute ticks after it begins, so `now` alone may be up to a check behind).
   */
  const clock = $derived.by(() => {
    void now;
    return new Date();
  });
  const choices = $derived(quickChoices(clock));
  const reminder = $derived(store.reminderOf(task.id));
  /** The highlighted chip, by key so it stays put when "Later today" drops out at 17:00. */
  let highlighted = $state<QuickChoice["key"]>("hour");
  /** The highlighted chip's index: the first one when its choice is gone. */
  const active = $derived(
    Math.max(
      choices.findIndex((c) => c.key === highlighted),
      0,
    ),
  );
  /** The custom day, if picked (the reminder's day to start with). */
  let day = $state<Date | null>(untrack(() => reminder ?? null));
  /** The custom time as typed, "HH:MM" on a 24-hour clock once read (parseTime). */
  let time = $state(untrack(() => (reminder ? hhmm(reminder) : DEFAULT_TIME)));
  /** The calendar's month. */
  let month = $state(untrack(() => reminder ?? now));
  /** The shell's answer on notifications; unknown (no hint) until it answers. */
  let allowed = $state<boolean | null>(null);

  /** The custom time, read: null while the field doesn't hold a time. */
  const typed = $derived(parseTime(time));
  /** The custom instant, if a day is picked and the time is a time. */
  const custom = $derived(day && typed ? combine(day, typed) : null);
  const future = (at: Date | null, from: Date) => !!at && at.getTime() > from.getTime();
  const listId = $derived(`reminder-choices-${task.id}`);
  const optionId = (c: QuickChoice) => `${listId}-${c.key}`;

  // The status while the picker is open: asked for on open, and pushed again when it changes.
  $effect(() => {
    const off = shell.notificationsAllowed((a) => (allowed = a));
    shell.checkNotifications();
    return off;
  });

  /** Sets the reminder and closes. */
  function set(at: Date) {
    store.setReminder(task.id, at);
    onclose();
  }

  /** Picks the quick choice `key`, timed from the moment of the pick. */
  function pick(key: QuickChoice["key"] | undefined) {
    const c = quickChoices(new Date()).find((c) => c.key === key);
    if (c) set(c.at);
  }

  /** Sets the custom date and time, if it is in the future. */
  function setCustom() {
    if (custom && future(custom, new Date())) set(custom);
  }

  function remove() {
    if (!reminder) return;
    store.clearReminder(task.id);
    onclose();
  }

  function move(by: number) {
    highlighted = choices[Math.min(Math.max(active + by, 0), choices.length - 1)].key;
  }

  // Keys stay in the picker: the view's and the app's keys don't see them (but Esc reaches the
  // Popover, which closes it).
  function keydown(e: KeyboardEvent) {
    if (e.isComposing || e.key === "Escape") return;
    e.stopPropagation();
    if (e.metaKey || e.ctrlKey || e.altKey) return;
    // The time field keeps its keys; Enter in it sets the custom time.
    if (e.target instanceof HTMLInputElement) {
      if (e.key !== "Enter") return;
      e.preventDefault();
      setCustom();
      return;
    }
    if (/^[1-4]$/.test(e.key)) {
      e.preventDefault();
      pick(choices[Number(e.key) - 1]?.key);
      return;
    }
    if (e.key === "Backspace") {
      e.preventDefault();
      remove();
      return;
    }
    // Arrows and Enter belong to the chips; elsewhere (the calendar, the buttons) they're the
    // control's own.
    if (!(e.target instanceof HTMLElement) || e.target.getAttribute("role") !== "listbox") return;
    switch (e.key) {
      case "ArrowLeft":
        move(-1);
        break;
      case "ArrowRight":
        move(1);
        break;
      case "ArrowUp":
        move(-COLUMNS);
        break;
      case "ArrowDown":
        move(COLUMNS);
        break;
      case "Enter":
        pick(choices[active].key);
        break;
      default:
        return;
    }
    e.preventDefault();
  }

  const focusOnMount: Attachment<HTMLElement> = (el) => el.focus();
  /** Pressing a chip keeps the focus on the chips. */
  const keepFocus = (e: MouseEvent) => e.preventDefault();
</script>

<Popover {anchor} {onclose} label="Reminder for {task.title || 'Untitled task'}">
  <!-- Every key is handled here so none reaches the view behind (see keydown). -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="picker" onkeydown={keydown}>
    <div class="head">
      {@render bell()}
      <span>{reminder ? `Remind me · ${reminderWhen(reminder)}` : "Remind me"}</span>
    </div>
    <div
      id={listId}
      class="chips"
      role="listbox"
      aria-label="Quick choices"
      tabindex="0"
      aria-activedescendant={optionId(choices[active])}
      {@attach focusOnMount}
    >
      {#each choices as c, i (c.key)}
        <!-- The keyboard equivalents (arrows, Enter, 1–4) are the listbox's keys. -->
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <div
          id={optionId(c)}
          role="option"
          aria-selected={i === active}
          aria-label="{c.label}, {reminderWhen(c.at)}"
          tabindex="-1"
          class:active={i === active}
          onmousedown={keepFocus}
          onmousemove={() => (highlighted = c.key)}
          onclick={() => pick(c.key)}
        >
          <span class="label">{c.label}<kbd aria-hidden="true">{i + 1}</kbd></span>
          <span class="at">{reminderLabel(c.at, clock)}</span>
        </div>
      {/each}
    </div>
    <MiniCalendar bind:month selected={day} min={clock} onpick={(d) => (day = d)} />
    <div class="time">
      <TimeField label="Time" bind:value={time} />
      <button
        type="button"
        class="step"
        aria-label="{STEP} minutes earlier"
        onclick={() => (time = addMinutes(typed ?? time, -STEP))}
      >
        −{STEP}m
      </button>
      <button
        type="button"
        class="step"
        aria-label="{STEP} minutes later"
        onclick={() => (time = addMinutes(typed ?? time, STEP))}
      >
        +{STEP}m
      </button>
      <button type="button" class="set" disabled={!future(custom, clock)} onclick={setCustom}>
        Set
      </button>
    </div>
    {#if reminder}
      <button type="button" class="remove" onclick={remove}>
        Remove reminder<kbd aria-hidden="true">⌫</kbd>
      </button>
    {/if}
    {#if allowed === false}
      <p class="hint">
        Notifications are off for dayplan, so reminders won't show.
        <button type="button" class="link" onclick={() => shell.openNotificationSettings()}>
          Open Notifications settings
        </button>
      </p>
    {/if}
  </div>
</Popover>

{#snippet bell()}
  <svg viewBox="0 0 14 14" aria-hidden="true">
    <path d="M3.6 9.6V6.6a3.4 3.4 0 0 1 6.8 0v3l1 1.1H2.6z" /><path
      d="M5.9 12a1.2 1.2 0 0 0 2.2 0"
    />
  </svg>
{/snippet}

<style>
  .picker {
    display: flex;
    flex-direction: column;
    width: 250px;
    max-width: 100%;
    padding: var(--space-2);
    box-sizing: border-box;
    font-size: var(--text-sm);
    line-height: var(--line);
  }
  .head {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-1) var(--space-2) var(--space-2);
    font-size: 12px;
    color: var(--text-muted);
  }
  svg {
    flex: none;
    width: var(--glyph);
    height: var(--glyph);
    fill: none;
    stroke: currentColor;
    stroke-width: var(--glyph-stroke);
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  /* No focus ring on the chips: the highlighted chip is the cue, as in the link popover. */
  .chips {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: var(--space-1);
    padding: 2px;
    outline: none;
  }
  [role="option"] {
    display: grid;
    gap: 1px;
    padding: var(--space-2) var(--space-2);
    border: 1px solid var(--separator);
    border-radius: 7px;
    background: var(--bg);
    cursor: default;
    transition:
      background var(--motion-fast) var(--ease),
      border-color var(--motion-fast) var(--ease);
  }
  [role="option"].active {
    border-color: var(--accent);
    background: var(--surface-selected);
  }
  .label {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    color: var(--text);
  }
  /* The key caps (global style), pushed right, slimmer and fainter. */
  kbd {
    margin: 0 0 0 auto;
    padding: 0 4px;
    color: var(--text-faint);
  }
  .at {
    font-size: 11.5px;
    color: var(--text-muted);
    font-variant-numeric: tabular-nums;
  }
  .time {
    display: flex;
    align-items: center;
    gap: 3px;
    padding: var(--space-2) var(--space-1) 2px;
  }
  button {
    all: unset;
    border-radius: 5px;
    transition:
      background var(--motion-fast) var(--ease),
      opacity var(--motion-fast) var(--ease);
  }
  button:focus-visible {
    box-shadow: 0 0 0 1px var(--focus);
  }
  /* The steppers and Set sit right, after the time field. */
  .step:first-of-type {
    margin-left: auto;
  }
  .step {
    padding: 2px 7px;
    border: 1px solid var(--separator);
    background: var(--bg);
    font-size: 11.5px;
    color: var(--text-muted);
    font-variant-numeric: tabular-nums;
  }
  .step:hover {
    color: var(--text);
  }
  .set {
    margin-left: var(--space-1);
    padding: 3px var(--space-3);
    background: var(--accent);
    color: var(--surface);
    font-size: 12px;
  }
  .set:disabled {
    opacity: 0.4;
  }
  .remove {
    display: flex;
    align-items: center;
    margin-top: var(--space-2);
    padding: 5px var(--space-2);
    border-top: 1px solid var(--separator);
    border-radius: 0 0 var(--radius) var(--radius);
    color: var(--text-muted);
  }
  .remove:hover {
    background: var(--surface-hover);
    color: var(--text);
  }
  .hint {
    margin: var(--space-2) 0 0;
    padding: var(--space-2) var(--space-2) 0;
    border-top: 1px solid var(--separator);
    font-size: 11.5px;
    color: var(--text-muted);
  }
  .link {
    color: var(--accent);
    cursor: pointer;
  }
  .link:hover {
    text-decoration: underline;
  }
</style>
