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
  The links of an expanded row, grouped as Blocked by, Blocks, Depends on and Needed by (empty
  groups omitted, nothing at all without links). Each link shows the other task's title, its day
  when it isn't the viewed day, and its state: an unfinished blocker is emphasised, as what keeps
  the task blocked, and completed tasks are dimmed. A quiet glyph unlinks it.
-->
<script lang="ts" module>
  import { LinkRole } from "../../gen/dayplan/v1/planner_pb";

  /** How each link role reads from the task, in the order the groups are shown. */
  export const LINK_GROUPS = [
    { role: LinkRole.BLOCKED_BY, label: "Blocked by" },
    { role: LinkRole.BLOCKS, label: "Blocks" },
    { role: LinkRole.DEPENDS_ON, label: "Depends on" },
    { role: LinkRole.NEEDED_BY, label: "Needed by" },
  ] as const;
</script>

<script lang="ts">
  import type { Task, TaskLink } from "../../gen/dayplan/v1/planner_pb";
  import { dayKey, shortDay, toPbDate } from "../day";
  import { isDone } from "../stores/tasks.svelte";

  let {
    links,
    resolve,
    day,
    onunlink,
  }: {
    /** The task's live links. */
    links: TaskLink[];
    /** The task at the other end of a link; links to a task it doesn't know are not shown. */
    resolve: (id: string) => Task | undefined;
    /** The day shown: other tasks on it show no day. */
    day: Date;
    /** The unlink glyph of the link to task `otherId` was clicked. */
    onunlink: (otherId: string) => void;
  } = $props();

  const viewed = $derived(dayKey(toPbDate(day)));
  const groups = $derived(
    LINK_GROUPS.map((g) => ({
      ...g,
      tasks: links
        .filter((l) => l.role === g.role)
        .map((l) => resolve(l.taskId))
        .filter((t): t is Task => !!t),
    })).filter((g) => g.tasks.length > 0),
  );

  /** The task's day as "Thu, Dec 3", or "" when it is the viewed day. */
  function dayOf(t: Task): string {
    if (!t.day || dayKey(t.day) === viewed) return "";
    return shortDay(t.day);
  }
</script>

{#if groups.length > 0}
  <div class="links">
    {#each groups as g (g.role)}
      <div class="group" role="group" aria-label={g.label}>
        <span class="label" aria-hidden="true">{g.label}</span>
        <ul>
          {#each g.tasks as t (t.id)}
            {@const done = isDone(t)}
            <li class:done class:blocker={g.role === LinkRole.BLOCKED_BY && !done}>
              <span class="title">{t.title}</span>
              {#if dayOf(t)}
                <span class="day">{dayOf(t)}</span>
              {/if}
              <button
                type="button"
                class="unlink"
                aria-label="Unlink {t.title}"
                title="Unlink"
                tabindex="-1"
                onclick={(e) => {
                  e.stopPropagation();
                  onunlink(t.id);
                }}
              >
                <svg viewBox="0 0 14 14" aria-hidden="true">
                  <path d="M4.5 4.5l5 5M9.5 4.5l-5 5" />
                </svg>
              </button>
            </li>
          {/each}
        </ul>
      </div>
    {/each}
  </div>
{/if}

<style>
  /* Lined up with the title and the notes, below them. */
  .links {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    margin-top: var(--space-2);
    padding-left: calc(17px + var(--space-3));
    font-size: var(--text-sm);
    line-height: var(--line);
  }
  .label {
    color: var(--text-faint);
    font-size: 11.5px;
    font-weight: 550;
  }
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  li {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    color: var(--text-muted);
  }
  /* What keeps the task blocked. */
  li.blocker {
    color: var(--text);
  }
  li.done .title {
    color: var(--text-faint);
  }
  .title {
    flex: 0 1 auto;
    min-width: 0;
    overflow-wrap: anywhere;
  }
  .day {
    flex: none;
    color: var(--text-faint);
    white-space: nowrap;
  }
  /* Quiet: faint until pointed at (the expanded row is the selected one, where actions show). */
  .unlink {
    all: unset;
    display: flex;
    flex: none;
    width: var(--glyph);
    height: var(--glyph);
    padding: 3px;
    margin: -3px;
    border-radius: var(--radius);
    color: var(--text-faint);
    cursor: default;
  }
  .unlink:hover {
    background: var(--surface-hover);
    color: var(--text);
  }
  .unlink svg {
    width: 100%;
    height: 100%;
    fill: none;
    stroke: currentColor;
    stroke-width: var(--glyph-stroke);
    stroke-linecap: round;
    stroke-linejoin: round;
  }
</style>
