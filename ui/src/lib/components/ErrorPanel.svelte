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
  Shows what went wrong, in place, when something fails (a load, an uncaught error), with the
  log's path and a button that copies the details for a bug report. Never a dialog.
-->
<script lang="ts">
  import { errors } from "../errors.svelte";

  let copied = $state(false);

  function details(): string {
    const lines = errors.list.map(
      (e) => `[${e.at.toISOString()}] ${e.message}${e.stack ? `\n${e.stack}` : ""}`,
    );
    if (errors.logPath) lines.push(`Log: ${errors.logPath}`);
    lines.push(`User agent: ${navigator.userAgent}`);
    return lines.join("\n\n");
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(details());
      copied = true;
      setTimeout(() => (copied = false), 2000);
    } catch {
      copied = false;
    }
  }
</script>

{#if errors.list.length > 0}
  <section class="panel" role="alert" aria-label="Something went wrong">
    <div class="head">
      <strong>Something went wrong</strong>
      <div class="actions">
        <button type="button" onclick={copy}>{copied ? "Copied" : "Copy details"}</button>
        <button type="button" onclick={() => errors.clear()}>Dismiss</button>
      </div>
    </div>
    <ul>
      {#each errors.list as e, i (i)}
        <li>{e.message}</li>
      {/each}
    </ul>
    {#if errors.logPath}
      <p class="log">Details are in <code>{errors.logPath}</code></p>
    {/if}
  </section>
{/if}

<style>
  .panel {
    margin: 0 0 var(--space-4);
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius);
    background: var(--error-bg);
    color: var(--text);
    font-size: var(--text-sm);
    line-height: var(--line);
  }
  .head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
  }
  strong {
    color: var(--error);
    font-weight: 600;
  }
  .actions {
    display: flex;
    gap: var(--space-2);
  }
  button {
    all: unset;
    padding: var(--space-1) var(--space-2);
    border-radius: var(--radius);
    color: var(--text-muted);
  }
  button:hover {
    background: var(--surface-hover);
    color: var(--text);
  }
  button:focus-visible {
    box-shadow: inset 0 0 0 1px var(--focus);
  }
  ul {
    margin: var(--space-2) 0 0;
    padding-left: var(--space-4);
    overflow-wrap: anywhere;
  }
  .log {
    margin: var(--space-2) 0 0;
    color: var(--text-muted);
    overflow-wrap: anywhere;
  }
  code {
    font-size: var(--text-sm);
    user-select: all;
  }
</style>
