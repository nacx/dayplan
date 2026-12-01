<script lang="ts">
  import { onMount } from "svelte";
  import { Window } from "@wailsio/runtime";
  import { createPlannerClient } from "./lib/api/client";
  import { TaskStore } from "./lib/stores/tasks.svelte";
  import TaskList from "./lib/components/TaskList.svelte";

  const store = new TaskStore(createPlannerClient());
  const today = new Date();
  const heading = today.toLocaleDateString(undefined, {
    weekday: "long",
    month: "long",
    day: "numeric",
  });

  onMount(() => {
    store
      .start()
      .catch((err) => console.error("dayplan: failed to load", err))
      // The window starts hidden; show it once the first real paint is ready.
      .finally(() => requestAnimationFrame(() => void Window.Show().catch(() => {})));
    return () => store.stop();
  });
</script>

<main>
  <header class="drag">
    <h1>{heading}</h1>
  </header>
  {#if store.ready}
    <TaskList {store} day={today} />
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
  h1 {
    margin: 0;
    font-size: var(--text-xl);
    font-weight: 600;
    letter-spacing: -0.01em;
  }
  .drag {
    --wails-draggable: drag;
  }
</style>
