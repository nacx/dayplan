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

<!-- Join an existing hub: paste the pairing (or setup) link another device shows. Errors show in
     place and the text stays; hubs found on this network are named as a hint while the form is
     open (the only time this Mac browses, ADR 0036). -->
<script lang="ts">
  import { onDestroy, onMount } from "svelte";
  import { joinError } from "../sync";
  import type { Discovery, SyncState } from "../sync.svelte";

  let { sync, oncancel }: { sync: SyncState; oncancel: () => void } = $props();

  let text = $state("");
  let failure = $state("");
  let joining = $state(false);
  let found = $state<Discovery>({ workers: [], error: "" });
  let field = $state<HTMLTextAreaElement>();
  const abort = new AbortController();

  async function join() {
    if (joining) return;
    joining = true;
    failure = "";
    try {
      await sync.join(text);
    } catch (err) {
      failure = joinError(err);
    } finally {
      joining = false;
    }
  }

  function keydown(e: KeyboardEvent) {
    if (e.key === "Enter" && !e.shiftKey && !e.isComposing) {
      e.preventDefault();
      void join();
    }
  }

  onMount(() => {
    field?.focus();
    void sync.discover(abort.signal, (d) => (found = d));
  });
  onDestroy(() => abort.abort());
</script>

<div class="join">
  <label for="sync-join-link">Pairing link</label>
  <!-- svelte-ignore a11y_autofocus -->
  <textarea
    id="sync-join-link"
    bind:this={field}
    bind:value={text}
    rows="3"
    placeholder="dayplan://pair?…"
    spellcheck="false"
    autocomplete="off"
    aria-invalid={failure !== ""}
    aria-describedby="sync-join-help"
    onkeydown={keydown}></textarea>
  {#if failure}
    <p id="sync-join-help" class="err" role="alert">{failure}</p>
  {:else}
    <p id="sync-join-help" class="hint">On the other Mac: Sync › Pair a device › Copy.</p>
  {/if}
  {#if found.workers.length > 0}
    <p class="found">
      <span class="pulse" aria-hidden="true"></span>Found on this network:
      <b>{found.workers.map((w) => w.name).join(", ")}</b>. Ask it for a link.
    </p>
  {:else if found.error}
    <p class="hint">Can't look for hubs on this network ({found.error}).</p>
  {/if}
  <div class="acts">
    <button type="button" class="btn" onclick={oncancel}>Cancel</button>
    <button
      type="button"
      class="btn primary"
      disabled={joining || text.trim() === ""}
      onclick={join}
    >
      {joining ? "Joining…" : "Join"}
    </button>
  </div>
</div>

<style>
  .join {
    display: grid;
    gap: var(--space-1);
  }
  label {
    font-size: var(--text-xs);
    color: var(--text-muted);
  }
  textarea {
    resize: none;
    padding: 6px 8px;
    border: 0;
    border-radius: var(--radius);
    background: var(--bg);
    box-shadow: inset 0 0 0 1px var(--separator);
    color: var(--text);
    font: 11.5px/1.4 var(--font-mono);
  }
  textarea:focus {
    outline: none;
    box-shadow: inset 0 0 0 1px var(--focus);
  }
  .hint,
  .err,
  .found {
    margin: 0;
    font-size: var(--text-xs);
    color: var(--text-muted);
  }
  .err {
    color: var(--error);
  }
  .found b {
    font-weight: 500;
    color: var(--text);
  }
  .pulse {
    display: inline-block;
    width: 6px;
    height: 6px;
    margin-right: var(--space-2);
    border-radius: 50%;
    background: var(--sync-ok);
    vertical-align: 1px;
  }
  .acts {
    display: flex;
    gap: var(--space-2);
    justify-content: flex-end;
    margin-top: var(--space-1);
  }
  .btn {
    all: unset;
    padding: 4px 12px;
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
  .btn.primary {
    background: var(--accent);
    color: #fff;
    font-weight: 600;
  }
  .btn:disabled {
    opacity: 0.5;
  }
</style>
