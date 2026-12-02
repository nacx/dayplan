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
  The in-place new-task line: below a row in the list, at the end of a day cell in the grid. It
  takes the focus when shown; Enter adds the task and keeps the line open for the next one; a
  blur with nothing typed closes it.
-->
<script lang="ts">
  let props: {
    /** Enter with a non-blank `title`. */
    onsubmit: (title: string) => void;
    /** Keys the line doesn't handle itself (↑, ↓, Esc go back to the rows). */
    onkeydown: (e: KeyboardEvent) => void;
    /** The line was left empty. */
    onclose: () => void;
  } = $props();
</script>
