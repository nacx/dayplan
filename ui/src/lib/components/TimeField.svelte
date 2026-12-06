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
  A time of day field on a 24-hour clock ("HH:MM"), whatever the system's locale: the native time
  control follows the locale and shows AM/PM in WebKit. Digits and ":" type in ("9", "930" and
  "9:30" read as 09:30, and it shows that way on leaving it); ↑/↓ step the part under the caret,
  the hour or the minute, around its range like the native control. The value is the text as
  typed: the owner reads it with parseTime. It shows as invalid once left with text that isn't a
  time. Enter is the owner's.
-->
<script lang="ts">
  import { parseTime, stepTime, type TimePart } from "../time";

  let {
    value = $bindable(),
    label,
  }: {
    /** The text in the field, "HH:MM" once read. */
    value: string;
    /** The field's accessible name. */
    label: string;
  } = $props();

  let focused = $state(false);
  const invalid = $derived(!focused && value !== "" && parseTime(value) === null);

  /** The part of "HH:MM" the caret is in, and its range in the text. */
  function partAt(caret: number): { part: TimePart; from: number; to: number } {
    return caret <= 2 ? { part: "hour", from: 0, to: 2 } : { part: "minute", from: 3, to: 5 };
  }

  function keydown(e: KeyboardEvent) {
    if (e.isComposing || e.metaKey || e.ctrlKey || e.altKey) return;
    if (e.key !== "ArrowUp" && e.key !== "ArrowDown") return;
    e.preventDefault();
    const field = e.currentTarget as HTMLInputElement;
    const time = parseTime(value);
    if (!time) return;
    const { part, from, to } = partAt(field.selectionStart ?? 0);
    const next = stepTime(time, part, e.key === "ArrowUp" ? 1 : -1);
    // Written to the field now, so the stepped part can be selected like the native control's.
    field.value = next;
    value = next;
    field.setSelectionRange(from, to);
  }

  function input(e: Event) {
    const field = e.currentTarget as HTMLInputElement;
    const kept = field.value.replace(/[^\d:]/g, "");
    if (kept !== field.value) field.value = kept;
    value = kept;
  }

  function blur() {
    focused = false;
    const time = parseTime(value);
    if (time && time !== value) value = time;
  }
</script>

<input
  type="text"
  inputmode="numeric"
  autocomplete="off"
  spellcheck="false"
  maxlength="5"
  placeholder="HH:MM"
  aria-label={label}
  aria-invalid={invalid}
  {value}
  oninput={input}
  onkeydown={keydown}
  onfocus={() => (focused = true)}
  onblur={blur}
/>

<style>
  input {
    width: 5ch;
    padding: 2px var(--space-2);
    border: 1px solid var(--separator);
    border-radius: 5px;
    background: var(--bg);
    color: var(--text);
    font: inherit;
    font-size: 12.5px;
    font-variant-numeric: tabular-nums;
    text-align: center;
  }
  input::placeholder {
    color: var(--text-faint);
  }
  input:focus-visible {
    outline: none;
    border-color: var(--focus);
  }
  input[aria-invalid="true"] {
    border-color: var(--error);
  }
</style>
