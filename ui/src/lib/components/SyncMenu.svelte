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

<!-- Sync (ADR 0036, option A): a third button in the corner strip, beside Appearance and the
     shortcuts ?, with an attention mark when sync needs the user, opening the shared popover. The
     popover shows the status line and drills into Pair a device, Devices and Hub settings; with
     sync off it offers making this Mac the hub or joining one. -->
<script lang="ts">
  import { SyncRole } from "../../gen/dayplan/v1/sync_control_pb";
  import { statusLine } from "../sync";
  import type { SyncState } from "../sync.svelte";
  import { errors } from "../errors.svelte";
  import Popover from "./Popover.svelte";
  import PairView from "./PairView.svelte";
  import JoinForm from "./JoinForm.svelte";
  import DevicesList from "./DevicesList.svelte";
  import HubSettings from "./HubSettings.svelte";
  import InlineConfirm from "./InlineConfirm.svelte";

  type View = "main" | "pair" | "devices" | "hub" | "join";

  let {
    sync,
    now,
    open,
    ontoggle,
    onclose,
  }: {
    /** The sync status and commands. */
    sync: SyncState;
    /** The current minute (relative times). */
    now: Date;
    /** Whether the popover is open (App owns it). */
    open: boolean;
    /** A click on the button. */
    ontoggle: () => void;
    /** Esc in the popover, or a press outside it and the button. */
    onclose: () => void;
  } = $props();

  let button = $state<HTMLButtonElement>();
  let view = $state<View>("main");
  let busy = $state(false);

  const status = $derived(sync.status);
  const role = $derived(status?.role ?? SyncRole.OFF);
  const off = $derived(role === SyncRole.OFF || role === SyncRole.UNSPECIFIED);
  const line = $derived(statusLine(status, now));
  const name = $derived(`Sync: ${line.line}`);
  const titles: Record<View, string> = {
    main: "Sync",
    pair: "Pair a device",
    devices: "Devices",
    hub: "Hub settings",
    join: "Join a hub",
  };

  // Every opening starts on the main view; a role change (hub made, joined, reset) returns to it.
  $effect(() => {
    if (open) view = "main";
  });
  $effect(() => {
    void role;
    view = "main";
  });

  async function becomeHub() {
    busy = true;
    try {
      await sync.becomeHub();
    } catch (err) {
      errors.report(err, "make this Mac the hub");
    } finally {
      busy = false;
    }
  }

  async function reset() {
    try {
      await sync.reset();
    } catch (err) {
      errors.report(err, "reset sync");
    }
  }

  /** Focuses the first control of a view as it appears. */
  function first(node: HTMLElement) {
    queueMicrotask(() => node.querySelector<HTMLElement>("button, textarea, input")?.focus());
  }
</script>

{#snippet glyph()}
  <svg viewBox="0 0 16 16" aria-hidden="true">
    <path d="M2.8 6.2A5.4 5.4 0 0 1 12.6 4.6" />
    <path d="M12.9 2.2v2.6h-2.6" />
    <path d="M13.2 9.8A5.4 5.4 0 0 1 3.4 11.4" />
    <path d="M3.1 13.8v-2.6h2.6" />
  </svg>
{/snippet}

{#snippet chevron()}
  <svg class="chev" viewBox="0 0 16 16" aria-hidden="true"><path d="M6 3.5 10.5 8 6 12.5" /></svg>
{/snippet}

<button
  bind:this={button}
  type="button"
  class="sync"
  aria-label={name}
  aria-haspopup="dialog"
  aria-expanded={open}
  title={name}
  onclick={ontoggle}
>
  {@render glyph()}
  {#if status?.attention}<span class="mark" aria-hidden="true"></span>{/if}
</button>

{#if open && button}
  <Popover anchor={button} {onclose} label="Sync" align="end" inside={(t) => !!button?.contains(t)}>
    <div class="panel">
      <div class="title">
        {#if view !== "main"}
          <button type="button" class="back" aria-label="Back" onclick={() => (view = "main")}>
            <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M10 3.5 5.5 8l4.5 4.5" /></svg>
          </button>
        {/if}
        <span>{titles[view]}</span>
      </div>
      {#key view}
        <div class="body" {@attach first}>
          {#if view === "join"}
            <JoinForm {sync} oncancel={() => (view = "main")} />
          {:else if off}
            <p class="intro">
              Keep your tasks on your phone and other Macs. Nothing leaves your devices.
            </p>
            <button type="button" class="choice" disabled={busy} onclick={becomeHub}>
              <svg viewBox="0 0 16 16" aria-hidden="true">
                <rect x="2.5" y="3" width="11" height="7.5" rx="1.2" /><path
                  d="M6 13h4M8 10.5V13"
                />
              </svg>
              <b>Make this Mac the hub</b>
              <span>Other devices sync through this Mac while Dayplan runs.</span>
            </button>
            <button type="button" class="choice" onclick={() => (view = "join")}>
              <svg viewBox="0 0 16 16" aria-hidden="true">
                <path d="M6.6 9.4 9.4 6.6" /><path
                  d="M7.3 4.3 8.6 3a2.6 2.6 0 0 1 3.7 3.7l-1.3 1.3"
                /><path d="M8.7 11.7 7.4 13a2.6 2.6 0 0 1-3.7-3.7L5 8" />
              </svg>
              <b>Join an existing hub</b>
              <span>Paste a pairing link from another Mac or a sync server.</span>
            </button>
          {:else if view === "pair"}
            <PairView {sync} />
          {:else if view === "devices"}
            <DevicesList {sync} {now} onpair={() => (view = "pair")} />
          {:else if view === "hub"}
            <HubSettings {sync} />
          {:else}
            <div class="status" role="status">
              <span class="dot {line.tone}" aria-hidden="true"></span>
              <div>
                <div class="line" class:error={line.tone === "error"}>{line.line}</div>
                {#if line.meta}<div class="meta">{line.meta}</div>{/if}
              </div>
            </div>
            <div class="sep"></div>
            <div class="items">
              <button type="button" class="item" onclick={() => (view = "pair")}>
                <span class="n">Pair a device</span>{@render chevron()}
              </button>
              {#if role === SyncRole.HUB}
                <button type="button" class="item" onclick={() => (view = "devices")}>
                  <span class="n">Devices</span>{@render chevron()}
                </button>
                <button type="button" class="item" onclick={() => (view = "hub")}>
                  <span class="n">Hub settings</span>
                  <span class="v">
                    {status?.hub?.stopped ? "Stopped" : `Port ${status?.hub?.port ?? ""}`}
                  </span>
                  {@render chevron()}
                </button>
              {/if}
            </div>
            {#if role === SyncRole.JOINED}
              <div class="sep"></div>
              <InlineConfirm
                label="Reset sync…"
                question="Reset sync?"
                detail="This Mac leaves the hub and forgets the sync key. Your tasks stay on this Mac."
                action="Reset sync"
                onconfirm={() => void reset()}
              />
            {/if}
          {/if}
        </div>
      {/key}
    </div>
  </Popover>
{/if}

<style>
  /*
    The third button of the corner strip: ThemeMenu's twin, one button and a gap further left.
    Below every popover.
  */
  .sync {
    all: unset;
    position: fixed;
    right: calc(var(--space-corner) + 2 * (24px + var(--space-2)));
    bottom: var(--space-corner);
    z-index: calc(var(--z-popover) - 1);
    display: grid;
    place-items: center;
    width: 24px;
    height: 24px;
    border-radius: 50%;
    background: var(--surface);
    box-shadow: var(--bar-shadow);
    color: var(--text-muted);
    cursor: default;
    transition: color var(--motion-fast) var(--ease);
  }
  .sync:hover {
    color: var(--text);
  }
  .sync:focus-visible {
    box-shadow:
      var(--bar-shadow),
      inset 0 0 0 1px var(--focus);
  }
  .sync[aria-expanded="true"] {
    color: var(--accent);
  }
  /* The attention mark: a small error dot on the glyph's corner, ringed with the surface. */
  .mark {
    position: absolute;
    top: 1px;
    right: 1px;
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: var(--error);
    box-shadow: 0 0 0 1.5px var(--surface);
  }
  svg {
    width: var(--glyph);
    height: var(--glyph);
    fill: none;
    stroke: currentColor;
    stroke-width: var(--glyph-stroke);
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  .panel {
    width: 300px;
    font-size: var(--text-popover);
  }
  .title {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-3) var(--space-panel) 0;
    font-size: var(--text-2xs);
    font-weight: 600;
    font-variant: all-small-caps;
    letter-spacing: 0.04em;
    color: var(--text-muted);
  }
  .back {
    all: unset;
    display: grid;
    place-items: center;
    width: 18px;
    height: 18px;
    border-radius: 4px;
  }
  .back:hover {
    background: var(--surface-hover);
    color: var(--text);
  }
  .back:focus-visible {
    box-shadow: inset 0 0 0 1px var(--focus);
  }
  .body {
    display: grid;
    gap: var(--space-3);
    padding: var(--space-2) var(--space-panel) var(--space-panel);
  }
  .intro {
    margin: 0;
    font-size: var(--text-sm);
  }
  .choice {
    all: unset;
    display: grid;
    grid-template-columns: auto 1fr;
    gap: 2px var(--space-3);
    padding: var(--space-3);
    border-radius: var(--radius-row);
    box-shadow: inset 0 0 0 1px var(--separator);
    cursor: default;
  }
  .choice:hover,
  .choice:focus-visible {
    background: var(--surface-hover);
    box-shadow: inset 0 0 0 1px var(--focus);
  }
  .choice:disabled {
    opacity: 0.5;
  }
  .choice svg {
    grid-row: span 2;
    margin-top: 2px;
    color: var(--accent);
  }
  .choice b {
    font-weight: 600;
    font-size: var(--text-sm);
  }
  .choice span {
    font-size: var(--text-xs);
    color: var(--text-muted);
  }
  .status {
    display: flex;
    align-items: flex-start;
    gap: var(--space-2);
  }
  .dot {
    flex: none;
    width: 7px;
    height: 7px;
    margin-top: 6px;
    border-radius: 50%;
    background: var(--sync-ok);
  }
  .dot.warn {
    background: var(--priority-med);
  }
  .dot.error {
    background: var(--error);
  }
  .dot.off {
    background: var(--text-faint);
  }
  .line {
    font-size: var(--text-sm);
  }
  .line.error {
    color: var(--error);
  }
  .meta {
    font-size: var(--text-xs);
    color: var(--text-muted);
  }
  .sep {
    height: 1px;
    margin: 0 calc(-1 * var(--space-panel));
    background: var(--separator);
  }
  .items {
    display: grid;
    gap: 1px;
    margin: 0 -6px;
  }
  .item {
    all: unset;
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: 6px;
    border-radius: var(--radius);
    cursor: default;
  }
  .item:hover,
  .item:focus-visible {
    background: var(--surface-hover);
  }
  .item .n {
    flex: 1;
  }
  .item .v {
    font-size: var(--text-xs);
    color: var(--text-muted);
  }
  .chev {
    color: var(--text-faint);
  }
</style>
