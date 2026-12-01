<script lang="ts">
  import type { TaskStore } from "../stores/tasks.svelte";

  let { store, day }: { store: TaskStore; day: Date } = $props();

  let draft = $state("");
  const tasks = $derived(store.forDay(day));

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    const title = draft.trim();
    if (!title) return;
    draft = "";
    await store.add(title, day);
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
