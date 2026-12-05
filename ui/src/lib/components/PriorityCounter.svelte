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
  The header's per-priority counter: the open tasks the view shows, high, medium and low, as dots
  with numbers. Display only: no focus, no handlers. Renders nothing yet (contracts slice).
-->
<script lang="ts">
  import type { PriorityCounts } from "../priority";

  let { counts }: { counts: PriorityCounts } = $props();
</script>
