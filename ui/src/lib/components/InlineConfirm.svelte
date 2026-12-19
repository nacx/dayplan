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

<!-- An action that can't be undone, confirmed in place: the trigger turns into a short question
     with Cancel and the action. Esc cancels (and doesn't close the popover around it). -->
<script lang="ts">
  let {
    label,
    question,
    detail,
    action = label,
    onconfirm,
  }: {
    /** The trigger's text and accessible name. */
    label: string;
    /** The question shown once asked, e.g. "Remove Pixel 9?". */
    question: string;
    /** What happens, in one sentence. */
    detail: string;
    /** The confirming button's text (default: label). */
    action?: string;
    /** The user confirmed. */
    onconfirm: () => void;
  } = $props();

  let asking = $state(false);
  let cancel = $state<HTMLButtonElement>();
  let trigger = $state<HTMLButtonElement>();

  function ask() {
    asking = true;
    queueMicrotask(() => cancel?.focus());
  }

  function close() {
    asking = false;
    queueMicrotask(() => trigger?.focus());
  }

  function keydown(e: KeyboardEvent) {
    if (e.key !== "Escape" || e.isComposing) return;
    e.preventDefault();
    e.stopPropagation();
    close();
  }
</script>

{#if asking}
  <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
  <div class="confirm" role="group" aria-label={question} onkeydown={keydown}>
    <p><b>{question}</b> {detail}</p>
    <div class="acts">
      <button bind:this={cancel} type="button" class="btn" onclick={close}>Cancel</button>
      <button
        type="button"
        class="btn danger"
        onclick={() => {
          asking = false;
          onconfirm();
        }}
      >
        {action}
      </button>
    </div>
  </div>
{:else}
  <button bind:this={trigger} type="button" class="trigger" onclick={ask}>{label}</button>
{/if}

<style>
  .trigger {
    all: unset;
    padding: 2px 6px;
    border-radius: 4px;
    font-size: var(--text-xs);
    color: var(--text-muted);
    cursor: default;
  }
  .trigger:hover {
    color: var(--error);
    background: var(--error-bg);
  }
  .trigger:focus-visible {
    box-shadow: inset 0 0 0 1px var(--focus);
  }
  .confirm {
    display: grid;
    gap: var(--space-2);
    padding: 8px;
    border-radius: var(--radius-row);
    background: var(--error-bg);
  }
  p {
    margin: 0;
    font-size: var(--text-xs);
  }
  b {
    font-weight: 600;
  }
  .acts {
    display: flex;
    gap: var(--space-2);
    justify-content: flex-end;
  }
  .btn {
    all: unset;
    padding: 4px 10px;
    border-radius: var(--radius);
    background: var(--chip);
    font-size: var(--text-popover);
    cursor: default;
  }
  .btn:hover {
    background: var(--surface-hover);
  }
  .btn:focus-visible {
    box-shadow: inset 0 0 0 1px var(--focus);
  }
  .btn.danger {
    background: var(--error);
    color: var(--surface);
    font-weight: 600;
  }
</style>
