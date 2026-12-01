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
  import { TaskStore } from "./lib/stores/tasks.svelte";
  import TaskList from "./lib/components/TaskList.svelte";
  import Notice from "./lib/components/Notice.svelte";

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
    <Notice message={store.notice} ondismiss={() => (store.notice = null)} />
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
