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
  import type { TaskStore } from "../stores/tasks.svelte";

  let { store, day }: { store: TaskStore; day: Date } = $props();

  let draft = $state("");
  const tasks = $derived(store.forDay(day));

  // Optimistic: the task shows at once and the line stays focused for the next one.
  function submit(e: SubmitEvent) {
    e.preventDefault();
    const title = draft.trim();
    if (!title) return;
    draft = "";
    store.add(title, day);
  }
</script>

<ul class="list">
  {#each tasks as task (task.id)}
    <li class="row">{task.title}</li>
  {/each}
  <li class="row new">
    <form onsubmit={submit}>
      <input bind:value={draft} placeholder="Add a task" aria-label="New task" />
    </form>
  </li>
</ul>

<style>
  .list {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .row {
    padding: var(--space-2) var(--space-3);
    border-radius: var(--radius);
    line-height: var(--line);
  }
  .row:hover {
    background: var(--surface-hover);
  }
  .new input {
    all: unset;
    width: 100%;
    color: var(--text);
  }
  .new input::placeholder {
    color: var(--text-faint);
  }
</style>
