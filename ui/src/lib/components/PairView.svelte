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

<!-- Pair a device: a fresh one-time code as a QR code and as the same link to copy, with its
     expiry; an expired code is replaced on demand (ADR 0036). The link holds the sync key, so it
     lives only while this view is open. -->
<script lang="ts">
  import { onDestroy, onMount } from "svelte";
  import { timestampDate } from "@bufbuild/protobuf/wkt";
  import { Code, ConnectError } from "@connectrpc/connect";
  import { qrCode, type QrCode } from "../qr";
  import type { SyncState } from "../sync.svelte";
  import { errors } from "../errors.svelte";

  let { sync }: { sync: SyncState } = $props();

  /** The QR code's side, in CSS pixels. */
  const SIDE = 168;

  let link = $state("");
  let qr = $state<QrCode>();
  let expires = $state<Date>();
  let lanFound = $state(true);
  let now = $state(new Date());
  let failure = $state("");
  let copied = $state(false);
  let tick: ReturnType<typeof setInterval> | undefined;
  let copiedTimer: ReturnType<typeof setTimeout> | undefined;

  const expired = $derived(!!expires && now >= expires);
  const left = $derived.by(() => {
    if (!expires) return "";
    const s = Math.max(0, Math.ceil((expires.getTime() - now.getTime()) / 1000));
    return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
  });

  async function create() {
    failure = "";
    link = "";
    qr = undefined;
    try {
      const res = await sync.createPairingLink();
      link = res.link;
      qr = qrCode(res.link);
      expires = res.expiresAt ? timestampDate(res.expiresAt) : undefined;
      lanFound = res.lanAddressFound || sync.status?.hub === undefined;
      now = new Date();
    } catch (err) {
      const code = err instanceof ConnectError ? err.code : Code.Unknown;
      failure =
        code === Code.FailedPrecondition
          ? "Pairing isn't available now: start the hub, check this Mac's network (or add an address in Hub settings), or check that this device is still paired."
          : code === Code.Unavailable
            ? "Couldn't reach the hub to make a code. Try again when it's back."
            : "Couldn't make a pairing code. Try again.";
      if (code !== Code.FailedPrecondition && code !== Code.Unavailable)
        errors.warn(err, "create a pairing link");
    }
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(link);
      copied = true;
      clearTimeout(copiedTimer);
      copiedTimer = setTimeout(() => (copied = false), 1500);
    } catch (err) {
      errors.warn(err, "copy the pairing link");
    }
  }

  onMount(() => {
    void create();
    tick = setInterval(() => (now = new Date()), 1000);
  });
  onDestroy(() => {
    clearInterval(tick);
    clearTimeout(copiedTimer);
    link = "";
  });
</script>

<div class="pair">
  {#if failure}
    <p class="err" role="alert">{failure}</p>
    <button type="button" class="btn" onclick={create}>Try again</button>
  {:else if qr}
    <div class="qrwrap">
      <svg
        class="qr"
        class:expired
        width={SIDE}
        height={SIDE}
        viewBox="0 0 {qr.size} {qr.size}"
        shape-rendering="crispEdges"
        role="img"
        aria-label="Pairing QR code"
      >
        <path d={qr.path} />
      </svg>
      {#if expired}
        <div class="over">
          <span>Code expired</span>
          <button type="button" class="btn" onclick={create}>New code</button>
        </div>
      {/if}
    </div>
    {#if !expired}
      <p class="expires">Scan with dayplan on your phone<br />Expires in <span>{left}</span></p>
    {/if}
    <div class="linkbox">
      <code title={expired ? "" : link} aria-label="Pairing link">{expired ? "" : link}</code>
      <button type="button" class="btn" disabled={expired} onclick={copy}>
        {copied ? "Copied" : "Copy"}
      </button>
    </div>
    {#if !lanFound}
      <p class="hint">No local network address found: the link holds this Mac's other addresses.</p>
    {/if}
    <p class="hint">
      Works once, for 10 minutes. The link holds your sync key: share it only with your own devices.
    </p>
  {:else}
    <p class="hint">Making a pairing code…</p>
  {/if}
</div>

<style>
  .pair {
    display: grid;
    /* One column as wide as the panel: the link's one-line min-content width must not size it,
       or the long link widens the popover and pushes the QR code out of view. */
    grid-template-columns: minmax(0, 1fr);
    justify-items: center;
    gap: var(--space-2);
  }
  .qrwrap {
    position: relative;
    padding: 8px;
    border-radius: var(--radius-row);
    /* The QR code is dark on white in both themes, as cameras expect. */
    background: #fff;
    box-shadow: inset 0 0 0 1px var(--separator);
    line-height: 0;
  }
  .qr path {
    fill: #18181b;
  }
  .qr.expired {
    opacity: 0.12;
  }
  .over {
    position: absolute;
    inset: 0;
    display: grid;
    place-content: center;
    gap: var(--space-2);
    justify-items: center;
    line-height: var(--line);
    font-size: var(--text-sm);
    color: #18181b;
  }
  .expires {
    margin: 0;
    text-align: center;
    font-size: var(--text-xs);
    color: var(--text-muted);
    font-variant-numeric: tabular-nums;
  }
  .linkbox {
    display: flex;
    gap: var(--space-2);
    width: 100%;
  }
  code {
    flex: 1;
    min-width: 0;
    padding: 5px 7px;
    border-radius: var(--radius);
    background: var(--bg);
    box-shadow: inset 0 0 0 1px var(--separator);
    font: 11px/1.4 var(--font-mono);
    color: var(--text-muted);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .hint,
  .err {
    margin: 0;
    justify-self: stretch;
    font-size: var(--text-xs);
    color: var(--text-muted);
  }
  .err {
    color: var(--error);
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
  .btn:disabled {
    opacity: 0.5;
  }
</style>
