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
  A quiet inline notice (e.g. a rolled-back change). It never blocks or takes focus, and
  dismisses itself after a few seconds. The live region is always present, so screen readers
  announce each message.
-->
<script lang="ts">
  /** How long a message stays, in milliseconds. */
  const VISIBLE_MS = 4000;

  let { message, ondismiss }: { message: string | null; ondismiss: () => void } = $props();

  $effect(() => {
    if (!message) return;
    const timer = setTimeout(ondismiss, VISIBLE_MS);
    return () => clearTimeout(timer);
  });
</script>

<p class="notice" role="status">
  {#if message}<span>{message}</span>{/if}
</p>

<style>
  .notice {
    margin: var(--space-1) 0 0;
    min-height: calc(var(--text-sm) * var(--line));
    font-size: var(--text-sm);
    line-height: var(--line);
    color: var(--notice);
  }
  span {
    animation: appear var(--motion) var(--ease);
  }
  @keyframes appear {
    from {
      opacity: 0;
    }
  }
</style>
