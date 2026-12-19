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

<!-- The hub's settings, edited in place: its port, the manual addresses pairing links carry,
     stopping and starting it, and resetting sync (ADR 0036). Errors show under their field. -->
<script lang="ts">
  import { Code, ConnectError } from "@connectrpc/connect";
  import type { SyncState } from "../sync.svelte";
  import { errors } from "../errors.svelte";
  import InlineConfirm from "./InlineConfirm.svelte";

  let { sync }: { sync: SyncState } = $props();

  /** The most manual addresses (core.MaxHubAddresses). */
  const MAX_ADDRESSES = 10;

  const hub = $derived(sync.status?.hub);
  const savedPort = $derived(hub?.port);
  let port = $state("");
  // The field shows the saved port, and follows it when it changes (an edit not applied yet is
  // kept until then).
  $effect(() => {
    port = savedPort === undefined ? "" : String(savedPort);
  });
  let portError = $state("");
  let address = $state("");
  let addressError = $state("");

  /** A command's refusal as its message; anything else is reported. */
  function refused(err: unknown, invalid: string): string {
    if (err instanceof ConnectError && err.code === Code.InvalidArgument) return invalid;
    errors.report(err, "change the hub settings");
    return "";
  }

  async function applyPort() {
    const n = Number(port.trim());
    portError = "";
    if (!/^\d+$/.test(port.trim()) || n < 1024 || n > 65535) {
      portError = "Use a port from 1024 to 65535.";
      return;
    }
    try {
      await sync.setPort(n);
    } catch (err) {
      portError = refused(err, "Use a port from 1024 to 65535.");
    }
  }

  async function setAddresses(list: string[]) {
    addressError = "";
    try {
      await sync.setAddresses(list);
      return true;
    } catch (err) {
      addressError = refused(err, "Use a host name, host:port or an https URL, each once.");
      return false;
    }
  }

  async function add() {
    const a = address.trim();
    if (!a) return;
    const list = hub?.manualAddresses ?? [];
    if (list.length >= MAX_ADDRESSES) {
      addressError = `Up to ${MAX_ADDRESSES} addresses.`;
      return;
    }
    if (await setAddresses([...list, a])) address = "";
  }

  function enter(e: KeyboardEvent, run: () => void) {
    if (e.key === "Enter" && !e.isComposing) {
      e.preventDefault();
      run();
    }
  }

  async function run(command: () => Promise<void>, what: string) {
    try {
      await command();
    } catch (err) {
      errors.report(err, what);
    }
  }
</script>

{#if hub}
  <div class="settings">
    <div class="field">
      <label for="sync-hub-port">Port</label>
      <div class="row">
        <input
          id="sync-hub-port"
          class="port"
          type="text"
          inputmode="numeric"
          bind:value={port}
          aria-invalid={portError !== ""}
          onkeydown={(e) => enter(e, () => void applyPort())}
        />
        <span class="hint">Devices on this network find the new port by themselves.</span>
      </div>
      {#if portError}<p class="err" role="alert">{portError}</p>{/if}
    </div>

    <div class="field">
      <label for="sync-hub-address">Extra addresses for links</label>
      {#if hub.manualAddresses.length > 0}
        <ul class="chips" aria-label="Extra addresses">
          {#each hub.manualAddresses as a, i (a)}
            <li class="chip">
              {a}<button
                type="button"
                aria-label={`Remove ${a}`}
                onclick={() => void setAddresses(hub.manualAddresses.filter((_, j) => j !== i))}
              >
                <svg viewBox="0 0 16 16" aria-hidden="true">
                  <path d="M4.5 4.5l7 7M11.5 4.5l-7 7" />
                </svg>
              </button>
            </li>
          {/each}
        </ul>
      {/if}
      <div class="row">
        <input
          id="sync-hub-address"
          class="mono"
          type="text"
          placeholder="host, host:port or https URL"
          spellcheck="false"
          autocomplete="off"
          bind:value={address}
          aria-invalid={addressError !== ""}
          onkeydown={(e) => enter(e, () => void add())}
        />
        <button type="button" class="btn" onclick={() => void add()}>Add</button>
      </div>
      {#if addressError}
        <p class="err" role="alert">{addressError}</p>
      {:else}
        <p class="hint">This Mac's network addresses are included by themselves.</p>
      {/if}
    </div>

    <div class="row">
      {#if hub.stopped}
        <button
          type="button"
          class="btn"
          onclick={() => void run(() => sync.startHub(), "start the hub")}
        >
          Start hub
        </button>
        <span class="hint">Other devices can't reach it.</span>
      {:else}
        <button
          type="button"
          class="btn"
          onclick={() => void run(() => sync.stopHub(), "stop the hub")}
        >
          Stop hub
        </button>
        <span class="hint">
          {hub.serving ? `Listening on port ${hub.port}.` : "Not listening."}
        </span>
      {/if}
    </div>
    {#if hub.discoveryError}
      <p class="hint">
        Not visible on this network ({hub.discoveryError}). Allow Local Network access for Dayplan
        in System Settings › Privacy & Security.
      </p>
    {/if}
    <div class="sep"></div>
    <InlineConfirm
      label="Reset sync…"
      question="Reset sync?"
      detail="This Mac stops being the hub and forgets its devices; they stop syncing until they pair with a new hub. Your tasks stay on this Mac."
      action="Reset sync"
      onconfirm={() => void run(() => sync.reset(), "reset sync")}
    />
  </div>
{/if}

<style>
  .settings {
    display: grid;
    gap: var(--space-3);
  }
  .field {
    display: grid;
    gap: var(--space-1);
  }
  label {
    font-size: var(--text-xs);
    color: var(--text-muted);
  }
  .row {
    display: flex;
    gap: var(--space-2);
    align-items: center;
  }
  .row input {
    flex: 1;
  }
  input {
    min-width: 0;
    padding: 5px 8px;
    border: 0;
    border-radius: var(--radius);
    background: var(--bg);
    box-shadow: inset 0 0 0 1px var(--separator);
    color: var(--text);
    font: var(--text-popover) var(--font);
  }
  input:focus {
    outline: none;
    box-shadow: inset 0 0 0 1px var(--focus);
  }
  input.port {
    flex: none;
    width: 64px;
    font-variant-numeric: tabular-nums;
  }
  input.mono {
    font: 11.5px var(--font-mono);
  }
  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .chip {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    padding: 1px 4px 1px 8px;
    border-radius: 10px;
    background: var(--chip);
    font: 11px var(--font-mono);
  }
  .chip button {
    all: unset;
    display: grid;
    place-items: center;
    width: 14px;
    height: 14px;
    border-radius: 50%;
    color: var(--text-muted);
  }
  .chip button:hover {
    background: var(--surface-hover);
    color: var(--text);
  }
  .chip button:focus-visible {
    box-shadow: inset 0 0 0 1px var(--focus);
  }
  .chip svg {
    width: 10px;
    height: 10px;
    fill: none;
    stroke: currentColor;
    stroke-width: var(--glyph-stroke);
    stroke-linecap: round;
  }
  .hint,
  .err {
    margin: 0;
    font-size: var(--text-xs);
    color: var(--text-muted);
  }
  .err {
    color: var(--error);
  }
  .sep {
    height: 1px;
    margin: 0 calc(-1 * var(--space-panel));
    background: var(--separator);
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
</style>
