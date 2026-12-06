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
  The repeat popover (`r`, or the row's repeat glyph or `↻ label`): the task's cadence as a radio
  group of six kinds, each with its key. Daily (`1`) and Weekdays (`2`) apply at once and close
  it; the others (`3`–`6`) open a one-line editor under the kind (weekday toggles, a number with
  −/+, a day of the month) whose Set (or Enter) applies and closes. A repeating task opens with
  its cadence checked and its values filled in, and offers Stop repeating (`s`). ↑/↓ move through
  the kinds, Tab cycles inside the popover and Esc closes it with no change (Popover gives the
  focus back to the row). Keys typed in the number fields are text. No key reaches the list
  while it is open.
-->
<script lang="ts">
  import { tick, untrack } from "svelte";
  import type { Attachment } from "svelte/attachments";
  import type { Task } from "../../gen/dayplan/v1/planner_pb";
  import { DayOfWeek } from "../../gen/google/type/dayofweek_pb";
  import { isTextField } from "../keys";
  import { cadenceText, type CadenceKind, type Rule } from "../recurrence";
  import type { TaskStore } from "../stores/tasks.svelte";
  import Popover from "./Popover.svelte";

  /** The kinds, in order: their keys are 1–6. */
  const KINDS: { kind: CadenceKind; label: string }[] = [
    { kind: "daily", label: "Daily" },
    { kind: "weekdays", label: "Weekdays" },
    { kind: "weekly", label: "Weekly on…" },
    { kind: "everyNDays", label: "Every N days" },
    { kind: "everyNWeeks", label: "Every N weeks" },
    { kind: "monthly", label: "Monthly on day…" },
  ];

  /** The weekday toggles, Monday first. */
  const DAYS: { day: DayOfWeek; short: string; name: string }[] = [
    { day: DayOfWeek.MONDAY, short: "M", name: "Monday" },
    { day: DayOfWeek.TUESDAY, short: "T", name: "Tuesday" },
    { day: DayOfWeek.WEDNESDAY, short: "W", name: "Wednesday" },
    { day: DayOfWeek.THURSDAY, short: "T", name: "Thursday" },
    { day: DayOfWeek.FRIDAY, short: "F", name: "Friday" },
    { day: DayOfWeek.SATURDAY, short: "S", name: "Saturday" },
    { day: DayOfWeek.SUNDAY, short: "S", name: "Sunday" },
  ];
  const SHORT_DAYS = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];

  /** The number fields' bounds, as the API's. */
  const BOUNDS = {
    everyNDays: { min: 1, max: 365 },
    everyNWeeks: { min: 1, max: 52 },
    monthly: { min: 1, max: 31 },
  } as const;
  type NumberKind = keyof typeof BOUNDS;

  let {
    store,
    task,
    anchor,
    onclose,
  }: {
    store: TaskStore;
    /** The top-level task whose cadence is set here. */
    task: Task;
    /** The task's row. */
    anchor: HTMLElement;
    onclose: () => void;
  } = $props();

  /** The task's current cadence; undefined when it doesn't repeat. */
  const current = $derived(store.ruleOf(task));
  /** The task's day, as a JS date. */
  const date = $derived(new Date(task.day?.year ?? 0, (task.day?.month ?? 1) - 1, task.day?.day));
  const labelId = $derived(`repeat-label-${task.id}`);

  // The draft starts from the cadence the popover opens with (or the task's day); later changes
  // to the task (another client) don't touch what the user is editing.
  const init = untrack(() => {
    const r = current;
    const js = date.getDay();
    return {
      kind: r?.kind ?? null,
      days:
        r?.kind === "weekly"
          ? r.days
          : r?.kind === "weekdays"
            ? DAYS.slice(0, 5).map((d) => d.day)
            : [js === 0 ? DayOfWeek.SUNDAY : (js as DayOfWeek)],
      everyNDays: String(r?.kind === "everyNDays" ? r.n : 2),
      everyNWeeks: String(r?.kind === "everyNWeeks" ? r.n : 2),
      monthly: String(r?.kind === "monthly" ? r.day : date.getDate()),
    };
  });

  /** The checked kind: the current one until the user picks another; none for a plain task. */
  let kind = $state<CadenceKind | null>(init.kind);
  /** The kind with the radio group's focus stop (roving tabindex). */
  const stop = $derived(kind ?? "daily");
  let days = $state<DayOfWeek[]>(init.days);
  let numbers = $state<Record<NumberKind, string>>({
    everyNDays: init.everyNDays,
    everyNWeeks: init.everyNWeeks,
    monthly: init.monthly,
  });

  /** The edited cadence, or null while the editor's values aren't a valid one. */
  const draft = $derived.by((): Rule | null => {
    switch (kind) {
      case "daily":
      case "weekdays":
        return { kind };
      case "weekly":
        return days.length > 0 ? { kind, days } : null;
      case "everyNDays":
      case "everyNWeeks":
      case "monthly": {
        const n = Number(numbers[kind]);
        const { min, max } = BOUNDS[kind];
        if (!Number.isInteger(n) || n < min || n > max || numbers[kind] === "") return null;
        return kind === "monthly" ? { kind, day: n } : { kind, n };
      }
      default:
        return null;
    }
  });

  let el: HTMLDivElement;

  // The ID is read before closing: once closed, the owner no longer passes a task.
  function apply(rule: Rule) {
    const id = task.id;
    onclose();
    store.setRecurrence(id, rule);
  }

  function stopRepeating() {
    const id = task.id;
    onclose();
    store.stopRecurrence(id);
  }

  /** Picks a kind: Daily and Weekdays apply; the others open their editor, focused. */
  async function choose(k: CadenceKind) {
    if (k === "daily" || k === "weekdays") {
      apply({ kind: k });
      return;
    }
    kind = k;
    await tick();
    // The editor's first control: the number field, or Monday's toggle.
    el.querySelector<HTMLElement>(".editor input, .editor .days button")?.focus();
  }

  /** ↑/↓ on the radios: checks the next or previous kind (wrapping) and moves the focus to it. */
  async function move(by: number) {
    const i = KINDS.findIndex((k) => k.kind === stop);
    const next = KINDS[(i + by + KINDS.length) % KINDS.length].kind;
    kind = next;
    await tick();
    el.querySelector<HTMLElement>(`[role="radio"][data-kind="${next}"]`)?.focus();
  }

  function set() {
    if (draft) apply(draft);
  }

  function toggleDay(d: DayOfWeek) {
    days = days.includes(d) ? days.filter((x) => x !== d) : [...days, d];
  }

  function step(k: NumberKind, by: number) {
    const { min, max } = BOUNDS[k];
    const n = Number(numbers[k]) || min;
    numbers[k] = String(Math.min(max, Math.max(min, n + by)));
  }

  /** Tab and Shift+Tab go round the popover's controls. */
  function cycle(back: boolean) {
    const all = [...el.querySelectorAll<HTMLElement>("button:not([disabled]), input")].filter(
      (c) => c.tabIndex >= 0,
    );
    if (all.length === 0) return;
    const i = all.indexOf(document.activeElement as HTMLElement);
    const j = i < 0 ? 0 : (i + (back ? -1 : 1) + all.length) % all.length;
    all[j].focus();
  }

  // Every key but Esc (Popover's) stays in the popover: the list's and the app's keys don't see
  // them. Keys in a number field are text, except Enter.
  function keydown(e: KeyboardEvent) {
    if (e.key === "Escape") return;
    e.stopPropagation();
    if (e.isComposing) return;
    const target = e.target as HTMLElement;
    if (e.key === "Tab") {
      e.preventDefault();
      cycle(e.shiftKey);
      return;
    }
    const inEditor = !!target.closest(".editor");
    if (e.key === "Enter" && inEditor && !target.closest(".set, .step button")) {
      e.preventDefault();
      set();
      return;
    }
    if (isTextField(target) || e.metaKey || e.ctrlKey || e.altKey) return;
    if (/^[1-6]$/.test(e.key)) {
      e.preventDefault();
      void choose(KINDS[Number(e.key) - 1].kind);
    } else if (e.key === "s" && current) {
      e.preventDefault();
      stopRepeating();
    } else if (
      (e.key === "ArrowDown" || e.key === "ArrowUp") &&
      target.getAttribute("role") === "radio"
    ) {
      e.preventDefault();
      void move(e.key === "ArrowDown" ? 1 : -1);
    }
  }

  /** The checked kind's radio (or Daily's) takes the focus when the popover opens. */
  const focusOnMount: Attachment<HTMLButtonElement> = (b) => {
    if (b.dataset.kind === untrack(() => stop)) b.focus();
  };
  /** A number field selects its value on focus, so typing replaces it. */
  const selectAll = (e: FocusEvent) => (e.currentTarget as HTMLInputElement).select();

  /**
   * The digits typed in number field `el`, written back when anything else was typed, so the
   * field always shows exactly the number the draft uses.
   */
  function digits(el: HTMLInputElement): string {
    const d = el.value.replace(/\D/g, "");
    if (el.value !== d) el.value = d;
    return d;
  }
  /** The steppers keep the focus in their field. */
  const keepFocus = (e: MouseEvent) => e.preventDefault();
</script>

<Popover {anchor} {onclose} label="Repeat {task.title}">
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="repeat" bind:this={el} onkeydown={keydown}>
    <div class="head">
      <span id={labelId}>Repeat</span>
      <span class="now">
        {#if current}
          <svg viewBox="0 0 14 14" aria-hidden="true">
            <path d="M11.25 7.5A4.25 4.25 0 1 1 9.9 3.6" /><path d="M10.25 1.4v2.85H7.4" />
          </svg>{cadenceText(current)}
        {:else}
          Not repeating
        {/if}
      </span>
    </div>
    <div role="radiogroup" aria-labelledby={labelId}>
      {#each KINDS as k, i (k.kind)}
        <button
          type="button"
          class="opt"
          role="radio"
          aria-checked={kind === k.kind}
          data-kind={k.kind}
          tabindex={stop === k.kind ? 0 : -1}
          onclick={() => void choose(k.kind)}
          {@attach focusOnMount}
        >
          <span class="dot" aria-hidden="true"></span>
          <span>{k.label}</span>
          <kbd aria-hidden="true">{i + 1}</kbd>
        </button>
        {#if kind === k.kind && i > 1}
          <div class="editor">
            {#if k.kind === "weekly"}
              <span class="days" role="group" aria-label="Days of the week">
                {#each DAYS as d (d.day)}
                  <button
                    type="button"
                    aria-pressed={days.includes(d.day)}
                    aria-label={d.name}
                    onclick={() => toggleDay(d.day)}
                  >
                    {d.short}
                  </button>
                {/each}
              </span>
            {:else if k.kind === "monthly"}
              On day
              <input
                class="num"
                inputmode="numeric"
                maxlength="2"
                autocomplete="off"
                aria-label="Day of the month"
                value={numbers.monthly}
                oninput={(e) => (numbers.monthly = digits(e.currentTarget))}
                onfocus={selectAll}
              />
            {:else if k.kind === "everyNDays" || k.kind === "everyNWeeks"}
              {@const nk = k.kind}
              Every
              <span class="step">
                <button
                  type="button"
                  aria-label="One less"
                  tabindex="-1"
                  onmousedown={keepFocus}
                  onclick={() => step(nk, -1)}
                >
                  −
                </button>
                <input
                  class="num"
                  inputmode="numeric"
                  maxlength="3"
                  autocomplete="off"
                  aria-label="Every how many"
                  value={numbers[nk]}
                  oninput={(e) => (numbers[nk] = digits(e.currentTarget))}
                  onfocus={selectAll}
                />
                <button
                  type="button"
                  aria-label="One more"
                  tabindex="-1"
                  onmousedown={keepFocus}
                  onclick={() => step(nk, 1)}
                >
                  +
                </button>
              </span>
              {nk === "everyNDays" ? "days" : `weeks, ${SHORT_DAYS[date.getDay()]}`}
            {/if}
            <button type="button" class="set" disabled={!draft} onclick={set}>
              Set<kbd aria-hidden="true">↵</kbd>
            </button>
          </div>
        {/if}
      {/each}
    </div>
    {#if current}
      <div class="sep"></div>
      <button type="button" class="opt" onclick={stopRepeating}>
        <span>Stop repeating</span>
        <kbd aria-hidden="true">s</kbd>
      </button>
    {/if}
  </div>
</Popover>

<style>
  .repeat {
    display: flex;
    flex-direction: column;
    width: 240px;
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
    padding: var(--space-1) var(--space-2) 2px;
    font-size: var(--text-2xs);
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    color: var(--text-muted);
  }
  .now {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    margin-left: auto;
    font-size: var(--text-xs);
    font-weight: 500;
    letter-spacing: 0;
    text-transform: none;
  }
  svg {
    width: 12px;
    height: 12px;
    fill: none;
    stroke: currentColor;
    stroke-width: var(--glyph-stroke);
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  button {
    all: unset;
    cursor: default;
  }
  .opt {
    box-sizing: border-box;
    display: flex;
    align-items: center;
    gap: var(--space-2);
    width: 100%;
    padding: var(--space-1) var(--space-2);
    border-radius: var(--radius);
    color: var(--text);
  }
  .opt:hover {
    background: var(--surface-hover);
  }
  .opt:focus {
    background: var(--surface-selected);
  }
  /* The key cap (global style), pushed right and fainter. */
  kbd {
    margin: 0 0 0 auto;
    padding: 1px 5px;
    color: var(--text-faint);
  }
  .dot {
    flex: none;
    width: 10px;
    height: 10px;
    border-radius: 50%;
    box-shadow: inset 0 0 0 1.5px var(--text-faint);
  }
  [aria-checked="true"] > .dot {
    box-shadow: inset 0 0 0 3px var(--accent);
  }
  .editor {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    padding: 3px var(--space-2) var(--space-2) 22px;
    color: var(--text-muted);
  }
  .days {
    display: inline-flex;
    gap: 2px;
  }
  .days button,
  .step button {
    display: grid;
    place-items: center;
    width: 22px;
    height: 22px;
    border-radius: 5px;
    font-size: var(--text-2xs);
    font-weight: 600;
    color: var(--text-muted);
  }
  .days button {
    box-shadow: inset 0 0 0 1px var(--separator);
  }
  .days button[aria-pressed="true"] {
    background: var(--accent);
    color: var(--surface);
    box-shadow: none;
  }
  .days button:focus-visible,
  .set:focus-visible {
    outline: 2px solid var(--focus);
    outline-offset: 1px;
  }
  .step {
    display: inline-flex;
    align-items: center;
    border-radius: var(--radius);
    box-shadow: inset 0 0 0 1px var(--separator);
  }
  .step button {
    width: 20px;
    font-size: var(--text-sm);
  }
  .step button:hover {
    color: var(--text);
  }
  .num {
    all: unset;
    box-sizing: border-box;
    width: 34px;
    padding: 1px 0;
    text-align: center;
    font-variant-numeric: tabular-nums;
    color: var(--text);
    border-radius: 4px;
    box-shadow: inset 0 0 0 1px var(--separator);
  }
  .step .num {
    width: 32px;
    box-shadow: none;
  }
  .num:focus {
    box-shadow: inset 0 0 0 1.5px var(--focus);
  }
  .set {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    margin-left: auto;
    padding: 1px 3px 1px 8px;
    border-radius: var(--radius);
    background: var(--surface-hover);
    color: var(--text);
  }
  .set kbd {
    margin: 0;
  }
  .set:disabled {
    color: var(--text-faint);
  }
  .sep {
    height: 1px;
    margin: 5px 2px;
    background: var(--separator);
  }
</style>
