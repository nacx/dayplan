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

<!-- The hub's devices: this Mac first (never removable), then each device with when it was last
     seen and paired; removing one is confirmed in place (ADR 0036). -->
<script lang="ts">
  import { onMount } from "svelte";
  import { timestampDate } from "@bufbuild/protobuf/wkt";
  import type { SyncDevice } from "../../gen/dayplan/v1/sync_control_pb";
  import type { SyncState } from "../sync.svelte";
  import { relativeTime } from "../time";
  import { errors } from "../errors.svelte";
  import InlineConfirm from "./InlineConfirm.svelte";

  let { sync, now, onpair }: { sync: SyncState; now: Date; onpair: () => void } = $props();

  let devices = $state<SyncDevice[] | undefined>(undefined);
  let failure = $state("");

  async function load() {
    try {
      devices = await sync.devices();
      failure = "";
    } catch (err) {
      failure = "Couldn't list the devices.";
      errors.warn(err, "list the sync devices");
    }
  }

  async function remove(d: SyncDevice) {
    try {
      await sync.revoke(d.deviceId);
    } catch (err) {
      errors.report(err, "remove a sync device");
    }
    await load();
  }

  const day = (d: Date) => d.toLocaleDateString(undefined, { month: "short", day: "numeric" });

  function detail(d: SyncDevice): string {
    const paired = d.pairedAt ? `paired ${day(timestampDate(d.pairedAt))}` : "";
    if (d.thisDevice) return ["Hub", paired].filter(Boolean).join(" · ");
    const seen = d.lastSeenAt
      ? `Last seen ${relativeTime(timestampDate(d.lastSeenAt), now)}`
      : "Not seen yet";
    return [seen, paired].filter(Boolean).join(" · ");
  }

  onMount(() => void load());
</script>

{#if failure}
  <p class="err" role="alert">{failure}</p>
{:else if devices}
  <ul class="devices" aria-label="Devices">
    {#each devices as d (d.deviceId)}
      <li class="dev">
        <div class="n">
          <b>
            {d.name}{#if d.thisDevice}<span class="me">this Mac</span>{/if}
          </b>
          <span>{detail(d)}</span>
        </div>
        {#if !d.thisDevice}
          <InlineConfirm
            label="Remove"
            question={`Remove ${d.name}?`}
            detail="It stops syncing and has to pair again."
            onconfirm={() => void remove(d)}
          />
        {/if}
      </li>
    {/each}
  </ul>
  {#if devices.filter((d) => !d.thisDevice).length === 0}
    <p class="hint">
      No other devices yet. <button type="button" class="link" onclick={onpair}>
        Pair a device
      </button>
    </p>
  {/if}
{/if}

<style>
  .devices {
    display: grid;
    gap: 2px;
    margin: 0 -6px;
    padding: 0;
    list-style: none;
  }
  .dev {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-3);
    padding: 6px;
    border-radius: var(--radius);
  }
  .dev:hover {
    background: var(--surface-hover);
  }
  .n {
    flex: 1;
    min-width: 0;
    display: grid;
  }
  b {
    font-weight: 500;
  }
  .n span {
    font-size: var(--text-xs);
    color: var(--text-muted);
    font-variant-numeric: tabular-nums;
  }
  .me {
    margin-left: var(--space-2);
    font-size: var(--text-2xs);
    font-variant: all-small-caps;
    letter-spacing: 0.04em;
    color: var(--text-faint);
  }
  /* Asked to remove, the confirmation takes its own line under the name, not beside it. */
  .dev :global(.confirm) {
    flex-basis: 100%;
  }
  /* Remove shows on hover or focus only (quiet controls). */
  .dev :global(.trigger) {
    opacity: 0;
  }
  .dev:hover :global(.trigger),
  .dev :global(.trigger:focus-visible) {
    opacity: 1;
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
  .link {
    all: unset;
    color: var(--accent);
    cursor: default;
  }
  .link:focus-visible {
    box-shadow: 0 0 0 1px var(--focus);
  }
</style>
