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
  The appearance menu (ADR 0027): a round button fixed in the window's bottom-right corner, beside
  the shortcuts ?, showing the current theme's glyph; while open, the shared popover above it with
  the three choices.
-->
<script lang="ts">
  import { THEME_NAMES, type Effective, type Theme } from "../theme";

  let {
    choice,
    open,
  }: {
    /** The current choice. */
    choice: Theme;
    /** The macOS appearance, for System's hint. */
    system: Effective;
    /** Whether the menu is open (App owns it). */
    open: boolean;
    /** A click on the button. */
    ontoggle: () => void;
    /** Esc inside the menu, or a press outside it and the button. */
    onclose: () => void;
    /** A choice picked in the menu. */
    onchoose: (t: Theme) => void;
  } = $props();
</script>

<button
  type="button"
  class="appearance"
  aria-label={`Appearance: ${THEME_NAMES[choice]}`}
  aria-haspopup="menu"
  aria-expanded={open}
  title={`Appearance: ${THEME_NAMES[choice]}`}
></button>
