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
  The shortcuts help: a round ? fixed in the window's bottom-right corner, in the strip main's
  bottom padding keeps free, and, while open, a popover above it listing the view's keyboard
  shortcuts by group. App owns whether it is open.
-->
<script lang="ts">
  import type { ViewMode } from "../view.svelte";

  let props: {
    /** The view whose shortcuts the panel lists. */
    mode: ViewMode;
    /** Whether the panel is shown. */
    open: boolean;
    /** The ? button was pressed. */
    ontoggle: () => void;
    /** Esc inside the panel, or a press outside it and the button. */
    onclose: () => void;
  } = $props();
</script>

<!-- Slice 0: nothing is rendered yet. -->
{#if props.open}{/if}
