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
  import { onMount } from "svelte";
  import { Window } from "@wailsio/runtime";
  import { createPlannerClient } from "./lib/api/client";
  import { isTextField } from "./lib/keys";
  import { TaskStore } from "./lib/stores/tasks.svelte";
  import { Today } from "./lib/today.svelte";
  import TaskList from "./lib/components/TaskList.svelte";
  import Notice from "./lib/components/Notice.svelte";

  const store = new TaskStore(createPlannerClient());
  // The list follows the day: past midnight the heading and the list move to the new today,
  // while selection and editing, kept by task ID, stay as they were.
  const today = new Today();
  const heading = $derived(
    today.date.toLocaleDateString(undefined, { weekday: "long", month: "long", day: "numeric" }),
  );
  $effect(() => store.cover(today.date));

  // App-wide keys, from anywhere but a text field (where they act on the text), like the list's:
  // `h` toggles show completed, Cmd+Z undoes and Cmd+Shift+Z redoes.
  function keydown(e: KeyboardEvent) {
    if (e.defaultPrevented || e.isComposing || isTextField(e.target)) return;
    if (e.metaKey && !e.ctrlKey && !e.altKey && e.key.toLowerCase() === "z") {
      e.preventDefault();
      if (e.shiftKey) store.redo();
      else store.undo();
      return;
    }
    if (e.metaKey || e.ctrlKey || e.altKey || e.key !== "h") return;
    e.preventDefault();
    store.showCompleted = !store.showCompleted;
  }

  onMount(() => {
    today.start();
    store
      .start()
      .catch((err) => console.error("dayplan: failed to load", err))
      // The window starts hidden; show it once the first real paint is ready.
      .finally(() => requestAnimationFrame(() => void Window.Show().catch(() => {})));
    return () => {
      today.stop();
      store.stop();
    };
  });
</script>

<svelte:window onkeydown={keydown} />

<main>
  <header class="drag">
    <div class="title">
      <h1>{heading}</h1>
      <button
        type="button"
        class="toggle"
        aria-pressed={store.showCompleted}
        onclick={() => (store.showCompleted = !store.showCompleted)}
      >
        Show completed
      </button>
    </div>
    <Notice message={store.notice} ondismiss={() => (store.notice = null)} />
  </header>
  {#if store.ready}
    <TaskList {store} day={today.date} />
  {/if}
</main>

<style>
  main {
    max-width: 720px;
    margin: 0 auto;
    padding: var(--space-6) var(--space-4);
  }
  header {
    padding: var(--space-3) var(--space-3) var(--space-4);
  }
  .title {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: var(--space-4);
  }
  h1 {
    margin: 0;
    font-size: var(--text-xl);
    font-weight: 600;
    letter-spacing: -0.01em;
  }
  .drag {
    --wails-draggable: drag;
  }
  /* The one piece of chrome: quiet text that shows its state by colour alone. */
  .toggle {
    all: unset;
    --wails-draggable: no-drag;
    padding: var(--space-1) var(--space-2);
    border-radius: var(--radius);
    font-size: var(--text-sm);
    color: var(--text-faint);
    transition: color var(--motion-fast) var(--ease);
  }
  .toggle:hover {
    background: var(--surface-hover);
  }
  .toggle:focus-visible {
    box-shadow: inset 0 0 0 1px var(--focus);
  }
  .toggle[aria-pressed="true"] {
    color: var(--accent);
  }
</style>
