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
  One task in a list: the check, the title (edited in place, matches of a filter marked), its
  priority dot (a click cycles it; with no priority, a faint ring on the row the user is on), a
  carried-over glyph when it is from an earlier day, a blocked or link glyph when it is linked, a
  notes glyph when it has notes (a button, named "Show notes", that expands or collapses the row
  like the disclosure and reports whether it is expanded), and, on the row the user is on, a
  disclosure that expands the notes (and the task's links) below the title and a delete button.
  It is an option of the parent listbox and takes focus while selected (roving focus), so keys
  reach the list and screen readers follow the selection. The parent owns selection, edit and
  expanded state, by task ID. Expanded notes show rendered (NotesView) until a click or Enter
  edits them as raw text in place; Esc or leaving the field renders them again, and blank notes
  are always the field. Notes save as the user types; each focus of the notes field is one
  editing session. The row can be dragged to another place in the list (dnd.ts), except while it
  is edited, a text field has the focus or the pointer is down in the notes, so text selection
  keeps working; the parent shows where it would land.
-->
<script lang="ts">
  import { untrack } from "svelte";
  import type { Attachment } from "svelte/attachments";
  import { LinkRole, Priority, type Task, type TaskLink } from "../../gen/dayplan/v1/planner_pb";
  import { dayKey, toPbDate } from "../day";
  import { draggableTask, taskDropTarget } from "../dnd";
  import { isTextField } from "../keys";
  import { hasNotes, toggleTask } from "../markdown";
  import { openExternal } from "../openurl";
  import { priorityLabel } from "../priority";
  import { isDoing, isDone, MAX_NOTES_LEN, MAX_TITLE_LEN } from "../stores/tasks.svelte";
  import NotesView from "./NotesView.svelte";
  import TaskLinks from "./TaskLinks.svelte";

  /** How long typing in the notes pauses before they are saved, in milliseconds. */
  const NOTES_SAVE_MS = 300;

  let {
    task,
    selected,
    editing,
    expanded,
    leaving,
    blocked,
    linked,
    links,
    resolve,
    day,
    query = "",
    carried = false,
    drop = null,
    compact = false,
    slot,
    echo = false,
    onselect,
    onedit,
    oncommit,
    oncancel,
    ontoggle,
    onnotes,
    onexpand,
    ondelete,
    onunlink,
    onpriority,
  }: {
    task: Task;
    selected: boolean;
    editing: boolean;
    /** The notes field is shown. */
    expanded: boolean;
    /** Completed in its grace period: about to hide. */
    leaving: boolean;
    /** An unfinished task blocks it: shows the blocked glyph. */
    blocked: boolean;
    /** Not blocked but has a live link: shows the link glyph. */
    linked: boolean;
    /** The task's live links, listed below the notes when expanded. */
    links: TaskLink[];
    /** The task at the other end of a link. */
    resolve: (id: string) => Task | undefined;
    /** The day shown. */
    day: Date;
    /** The list filter, lower-cased; its first match in the title is marked. */
    query?: string;
    /** The task is from an earlier day than the one shown (carried over). */
    carried?: boolean;
    /** A dragged task would land on this side of the row (the drop indicator), if any. */
    drop?: "top" | "bottom" | null;
    /**
     * The calendar cell layout: a single-line title with an ellipsis, affordances hidden while
     * not selected.
     */
    compact?: boolean;
    /** The day of the cell (or list) the row shows in, as a dayKey; defaults to `day`'s. */
    slot?: string;
    /**
     * A second rendering of a task shown in two cells (carried over, or completed on a later
     * day): its DOM IDs are suffixed with `slot` and it carries `data-echo` instead of `data-id`.
     */
    echo?: boolean;
    /** The row was clicked outside its title and controls. */
    onselect: () => void;
    /** The title was clicked. */
    onedit: () => void;
    /**
     * The edit ended with `title`: with Enter (`next`, add the next task), Shift+Enter (`notes`,
     * write a longer description) or by leaving the field (`none`).
     */
    oncommit: (title: string, then: "none" | "next" | "notes") => void;
    /** The edit was cancelled with Esc. */
    oncancel: () => void;
    /** The check was clicked: open → in progress → done → open. */
    ontoggle: () => void;
    /** The notes changed to `text` in the editing session `session`; none = its own undo step. */
    onnotes: (text: string, session?: string) => void;
    /** The disclosure or the notes glyph was clicked, or Esc left the notes field: expand or collapse. */
    onexpand: () => void;
    /** The delete button was clicked. */
    ondelete: () => void;
    /** The unlink glyph of the link to task `otherId` was clicked. */
    onunlink: (otherId: string) => void;
    /** The priority dot was clicked: none → low → medium → high → none. */
    onpriority: () => void;
  } = $props();

  /** The task's ID: the drag attachments are set up again only when it changes. */
  const id = $derived(task.id);
  const done = $derived(isDone(task));
  /** The day of the cell (or list) the row shows in, as a dayKey. */
  const cell = $derived(slot ?? dayKey(toPbDate(day)));
  /** The DOM ID suffix: an echo's IDs carry its cell's day, so they stay unique. */
  const suffix = $derived(echo ? `-${cell}` : "");
  const doing = $derived(isDoing(task));
  /**
   * The row shows its affordances: always in a list, only while selected in a calendar cell. A
   * compact row doesn't render the ones it hides, so a month of cells stays light (AC-6).
   */
  const full = $derived(!compact || selected);
  const priority = $derived(priorityLabel(task.priority));
  const checkTip = $derived(
    done
      ? "Done · click to reopen"
      : doing
        ? "In progress · click to complete"
        : "Click to start · click again to complete",
  );
  /** The blocked glyph's tooltip: how many unfinished tasks block this one. */
  const blockedTip = $derived.by(() => {
    const n = links.filter((l) => {
      const other = l.role === LinkRole.BLOCKED_BY ? resolve(l.taskId) : undefined;
      return !!other && !isDone(other);
    }).length;
    return n === 1 ? "Blocked by 1 task" : `Blocked by ${n} tasks`;
  });
  /** The title split around the filter's first match, or null when there is none. */
  const marked = $derived.by(() => {
    if (!query) return null;
    const i = task.title.toLowerCase().indexOf(query);
    if (i < 0) return null;
    const j = i + query.length;
    return [task.title.slice(0, i), task.title.slice(i, j), task.title.slice(j)] as const;
  });

  let row: HTMLLIElement;
  let titleEl: HTMLSpanElement | undefined = $state();
  let input: HTMLInputElement | undefined = $state();
  let notesEl: HTMLTextAreaElement | undefined = $state();
  /** The expanded notes: the rendered notes or the field. */
  let notesBox: HTMLDivElement | undefined = $state();
  let draft = $state("");
  /** Set once the current edit has been committed or cancelled, so a later blur is ignored. */
  let ended = false;
  let notes = $state("");
  /** The notes editing session, from focusing the field to leaving it; null when not editing. */
  let session: string | null = null;
  let saveTimer: ReturnType<typeof setTimeout> | undefined;
  /**
   * The notes are being edited as raw text: set when the field takes the focus (or a click or
   * Enter on the rendered notes asks for it), cleared when it is left. Latched, not derived from
   * the notes, so a save while typing never swaps the field out.
   */
  let notesEditing = $state(false);
  /** Blank notes have nothing to render: the field shows (AC-7). */
  const showField = $derived(notesEditing || !hasNotes(task.notes));
  /**
   * The notes control about to show (the field or the rendered notes) takes the focus; the one
   * that takes it clears this.
   */
  let notesFocus = $state(false);
  /** The pointer is down inside the rendered notes: a drag there selects text. */
  let notesPointer = false;
  let wasExpanded = false;
  /** The row is being dragged. */
  let dragging = $state(false);
  /**
   * The row was dragged since the last press, so a click that ends the drag is not an edit or a
   * selection.
   */
  let dragged = false;

  // Expanding moves the focus into the notes: the rendered notes, or the field of blank ones so
  // the user can type at once. Collapsing leaves the editing mode. Runs before the markup, so the
  // control mounting in the same update sees the flag.
  $effect.pre(() => {
    const now = expanded;
    untrack(() => {
      if (now && !wasExpanded) notesFocus = true;
      if (!now) notesEditing = false;
    });
    wasExpanded = now;
  });

  // Roving focus: the selected row holds the focus while it is not being edited, unless the
  // user has just moved into a text field elsewhere (e.g. clicked the new-task line) or into its
  // notes. A row moved to another place in the list loses the focus, so a new day or rank takes
  // it back.
  $effect(() => {
    void task.day;
    void task.rank;
    if (!selected || editing) return;
    const active = document.activeElement;
    if (active instanceof HTMLInputElement || active instanceof HTMLTextAreaElement) return;
    if (active && notesBox?.contains(active)) return;
    row.focus();
  });

  // The field takes the focus when asked to (expanding blank notes, or editing the rendered
  // ones). Declared after the roving focus, so it wins when both run.
  $effect(() => {
    const el = notesEl;
    if (el && notesFocus) {
      untrack(() => el.focus());
      notesFocus = false;
    }
  });

  // Each edit starts from the title at that moment, with the caret at the end. Later changes
  // to the task (e.g. from another client) don't touch the draft.
  $effect(() => {
    if (!editing || !input) return;
    const el = input;
    untrack(() => {
      ended = false;
      draft = task.title;
      el.value = draft;
      el.focus();
      el.setSelectionRange(draft.length, draft.length);
    });
  });

  // Outside an editing session the field shows the task's notes, including other clients'
  // changes; during one it keeps what the user types.
  $effect(() => {
    const current = task.notes;
    if (session === null) notes = current;
  });

  // The field grows with its text.
  $effect(() => {
    if (!notesEl) return;
    void notes;
    notesEl.style.height = "auto";
    notesEl.style.height = `${notesEl.scrollHeight}px`;
  });

  /** Saves the notes now if they changed in this session. */
  function saveNotes() {
    clearTimeout(saveTimer);
    saveTimer = undefined;
    if (session !== null && notes !== task.notes) onnotes(notes, session);
  }

  // A field removed while being edited (e.g. the row collapsed or hid) still saves what was typed.
  const notesField: Attachment<HTMLTextAreaElement> = () => () => {
    saveNotes();
    session = null;
  };

  function click(e: MouseEvent) {
    if (editing || dragged) return;
    if (titleEl?.contains(e.target as Node)) onedit();
    else onselect();
  }

  function end(then: "none" | "next" | "notes") {
    if (ended) return;
    ended = true;
    oncommit(draft, then);
  }

  function keydown(e: KeyboardEvent) {
    if (e.key === "Enter" && !e.isComposing) {
      e.preventDefault();
      end(e.shiftKey ? "notes" : "next");
    } else if (e.key === "Escape") {
      e.preventDefault();
      ended = true;
      oncancel();
    }
  }

  /**
   * Esc in the field: notes with text save and render, focused, with the row still expanded
   * (AC-6); blank notes have nothing to render, so the row collapses.
   */
  function notesKeydown(e: KeyboardEvent) {
    if (e.key !== "Escape" || e.isComposing) return;
    e.preventDefault();
    if (hasNotes(notes)) {
      saveNotes();
      notesEditing = false;
      notesFocus = true;
      return;
    }
    row.focus(); // leaves the field, which saves the notes
    onexpand();
  }

  /** Esc or Shift+Enter on the rendered notes: the row keeps the focus and collapses. */
  function closeNotes() {
    row.focus();
    onexpand();
  }

  /** A click or Enter on the rendered notes: edit them as raw text, focused. */
  function editNotes() {
    notesEditing = true;
    notesFocus = true;
  }

  /**
   * A task-list checkbox of the rendered notes: flip its line and save at once, with no session,
   * so the toggle is an undo step of its own. A line that is no longer a task changes nothing.
   */
  function tickNotes(line: number) {
    const next = toggleTask(task.notes, line);
    if (next !== task.notes) onnotes(next);
  }
</script>

<!-- The keyboard equivalents of a click (select, Enter to edit, x, Space) are TaskList's keys. -->
<!-- svelte-ignore a11y_click_events_have_key_events -->
<li
  bind:this={row}
  id="task-{task.id}{suffix}"
  data-id={echo ? undefined : task.id}
  data-echo={echo ? task.id : undefined}
  class="row"
  class:compact
  class:selected
  class:editing
  class:done
  class:doing
  class:leaving
  role="option"
  aria-selected={selected}
  aria-labelledby="title-{task.id}{suffix}"
  class:dragging
  class:drop-top={drop === "top"}
  class:drop-bottom={drop === "bottom"}
  tabindex={selected ? 0 : -1}
  onclick={click}
  onpointerdown={() => (dragged = false)}
  {@attach draggableTask({
    id,
    day: () => dayKey(task.day),
    from: () => cell,
    done: () => done,
    canDrag: () => !editing && !isTextField(document.activeElement) && !notesPointer,
    ondrag: (on) => {
      dragging = on;
      dragged = true;
    },
  })}
  {@attach taskDropTarget({ id, day: () => cell })}
>
  <div class="line">
    <button
      type="button"
      class="check"
      role="checkbox"
      aria-checked={done ? "true" : doing ? "mixed" : "false"}
      aria-label="Done"
      title={checkTip}
      tabindex="-1"
      onclick={(e) => {
        e.stopPropagation();
        ontoggle();
      }}
    >
      <svg viewBox="0 0 14 14" aria-hidden="true"><path d="M3.5 7.2 6 9.5l4.5-5" /></svg>
    </button>
    {#if editing}
      <input
        bind:this={input}
        bind:value={draft}
        id="title-{task.id}{suffix}"
        class="title"
        maxlength={MAX_TITLE_LEN}
        aria-label="Title"
        onkeydown={keydown}
        onblur={() => end("none")}
      />
    {:else}
      <span bind:this={titleEl} id="title-{task.id}{suffix}" class="title">
        {#if marked}{marked[0]}<mark>{marked[1]}</mark>{marked[2]}{:else}{task.title}{/if}
      </span>
    {/if}
    {#if !editing && (full || task.priority !== Priority.UNSPECIFIED)}
      <button
        type="button"
        class="glyph priority"
        class:quiet={task.priority === Priority.UNSPECIFIED}
        aria-label="Priority: {priority}"
        title="Priority: {priority}"
        data-priority={priority}
        tabindex="-1"
        onclick={(e) => {
          e.stopPropagation();
          onpriority();
        }}
      >
        <svg viewBox="0 0 14 14" aria-hidden="true"><circle cx="7" cy="7" r="4" /></svg>
      </button>
    {/if}
    {#if doing && !editing && full}
      <span class="tag">In progress</span>
    {/if}
    {#if carried && full}
      <span class="glyph" role="img" aria-label="Carried over">
        <svg viewBox="0 0 14 14" aria-hidden="true">
          <path d="M3 3.5v3.5h7.5M8 4.5 10.5 7 8 9.5" />
        </svg>
      </span>
    {/if}
    {#if !full}
      <!-- The other glyphs and the quiet controls show once a compact row is selected. -->
    {:else if blocked}
      <span class="glyph blocked" role="img" aria-label="Blocked" title={blockedTip}>
        <svg viewBox="0 0 14 14" aria-hidden="true">
          <circle cx="7" cy="7" r="4.75" /><path d="M3.65 10.35l6.7-6.7" />
        </svg>
      </span>
    {:else if linked}
      <span class="glyph" role="img" aria-label="Linked" title="Linked">
        <svg viewBox="0 0 14 14" aria-hidden="true">
          <path
            d="M6 8a2.4 2.4 0 0 0 3.4 0l2-2a2.4 2.4 0 0 0-3.4-3.4l-.6.6M8 6a2.4 2.4 0 0 0-3.4 0l-2 2a2.4 2.4 0 0 0 3.4 3.4l.6-.6"
          />
        </svg>
      </span>
    {/if}
    {#if task.notes && full}
      <button
        type="button"
        class="glyph notes-glyph"
        aria-label="Show notes"
        aria-expanded={expanded}
        title="Notes (⇧↩)"
        tabindex="-1"
        onmousedown={(e) => {
          // While the title is edited, keep its focus: a blur would commit it and bring the
          // priority dot back, moving the glyph out from under the pointer before the click.
          if (editing) e.preventDefault();
        }}
        onclick={(e) => {
          e.stopPropagation();
          // During a title edit the click commits it and toggles the row like the disclosure:
          // an expanded row collapses, a collapsed one opens the notes, like Shift+Enter.
          if (!editing) onexpand();
          else if (expanded) {
            // A blank title deletes the task: the parent has moved the selection off it, and a
            // toggle would select it again.
            const blank = !draft.trim();
            end("none");
            if (!blank) onexpand();
          } else end("notes");
        }}
      >
        <svg viewBox="0 0 14 14" aria-hidden="true"><path d="M3 4.5h8M3 7h8M3 9.5h5" /></svg>
      </button>
    {/if}
    <!-- The disclosure and delete aren't rendered on an unselected compact row either, so a month
         cell's one aria-expanded control is its "+N more". -->
    {#if full}
      <button
        type="button"
        class="glyph quiet disclosure"
        aria-label="Notes"
        aria-expanded={expanded}
        tabindex="-1"
        onclick={(e) => {
          e.stopPropagation();
          onexpand();
        }}
      >
        <svg viewBox="0 0 14 14" aria-hidden="true"><path d="M5 3.5 8.5 7 5 10.5" /></svg>
      </button>
      <button
        type="button"
        class="glyph quiet delete"
        aria-label="Delete"
        title="Delete (⌘⌫)"
        tabindex="-1"
        onclick={(e) => {
          e.stopPropagation();
          ondelete();
        }}
      >
        <svg viewBox="0 0 14 14" aria-hidden="true">
          <path d="M2.5 4h9M5.5 4V2.5h3V4M3.75 4l.6 7.5h5.3l.6-7.5" />
        </svg>
      </button>
    {/if}
  </div>
  {#if expanded}
    <div bind:this={notesBox} class="notes" class:editing={showField}>
      {#if showField}
        <textarea
          bind:this={notesEl}
          bind:value={notes}
          class="field"
          rows="1"
          maxlength={MAX_NOTES_LEN}
          placeholder="Notes"
          aria-label="Notes"
          onfocus={() => {
            session = crypto.randomUUID();
            notesEditing = true;
          }}
          oninput={() => {
            clearTimeout(saveTimer);
            saveTimer = setTimeout(saveNotes, NOTES_SAVE_MS);
          }}
          onblur={() => {
            saveNotes();
            session = null;
            // Switching to another app keeps the field: the user comes back to it.
            if (document.hasFocus()) notesEditing = false;
          }}
          onkeydown={notesKeydown}
          {@attach notesField}></textarea>
      {:else}
        <NotesView
          notes={task.notes}
          focus={notesFocus}
          onfocused={() => (notesFocus = false)}
          onstartedit={editNotes}
          onclose={closeNotes}
          ontick={tickNotes}
          onopen={(url) => void openExternal(url)}
          onpointer={(down) => (notesPointer = down)}
        />
      {/if}
    </div>
    <TaskLinks {links} {resolve} {day} {onunlink} />
  {/if}
</li>

<style>
  .row {
    position: relative;
    padding: 8px var(--space-3);
    border-radius: var(--radius-row);
    line-height: var(--line);
    outline: none;
  }
  .row:hover {
    background: var(--surface-hover);
  }
  /* A calendar cell's row: one smaller line. */
  .row.compact {
    padding: 4px 6px;
    font-size: var(--text-sm);
  }
  .row.compact.selected::before {
    top: 6px;
    bottom: 6px;
  }
  .compact .line {
    gap: 6px;
  }
  .compact .title {
    flex: 1 1 auto;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  /* The row the user is on: a tint and a short accent bar, never an outline. */
  .row.selected {
    background: var(--surface-selected);
  }
  .row.selected::before {
    content: "";
    position: absolute;
    left: 0;
    top: 9px;
    bottom: 9px;
    width: 2px;
    border-radius: 2px;
    background: var(--accent);
  }
  /* The row being dragged stays in place, faded, while its preview follows the pointer. */
  .row.dragging {
    opacity: 0.4;
  }
  /* Where a dragged task would land: an accent line on that edge of the row. */
  .row.drop-top::after,
  .row.drop-bottom::after {
    content: "";
    position: absolute;
    left: var(--space-3);
    right: var(--space-3);
    height: 2px;
    border-radius: 2px;
    background: var(--accent);
    pointer-events: none;
  }
  .row.drop-top::after {
    top: -1px;
  }
  .row.drop-bottom::after {
    bottom: -1px;
  }
  /* Completed tasks: a quieter check and a grey title that stays readable. */
  .row.done .title {
    color: var(--text-muted);
  }
  /* A completed task fades out at the end of its grace period, then hides. */
  .row.leaving {
    animation: leave var(--motion) var(--ease) calc(var(--grace) - var(--motion)) forwards;
  }
  @keyframes leave {
    to {
      opacity: 0;
    }
  }
  .line {
    display: flex;
    align-items: center;
    gap: var(--space-3);
  }
  button {
    all: unset;
    flex: none;
    cursor: default;
  }
  .check {
    display: grid;
    place-items: center;
    width: 17px;
    height: 17px;
    box-sizing: border-box;
    border: var(--glyph-stroke) solid var(--text-faint);
    border-radius: 5px;
    color: transparent;
    transition:
      background var(--motion-fast) var(--ease),
      border-color var(--motion-fast) var(--ease);
  }
  .check:hover {
    border-color: var(--accent);
  }
  .check[aria-checked="true"] {
    background: var(--done-check);
    border-color: var(--done-check);
    color: var(--surface);
  }
  /* In progress: an accent outline with a small accent square inside. */
  .check[aria-checked="mixed"] {
    border-color: var(--accent);
    border-width: 1.75px;
  }
  .check[aria-checked="mixed"]::after {
    content: "";
    width: 7px;
    height: 7px;
    border-radius: 2px;
    background: var(--accent);
  }
  .check[aria-checked="mixed"] svg {
    display: none;
  }
  .tag {
    flex: none;
    font-size: 11.5px;
    font-weight: 550;
    color: var(--accent);
    white-space: nowrap;
  }
  .check svg {
    width: 11px;
    height: 11px;
    fill: none;
    stroke: currentColor;
    stroke-width: 2px;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  /* The title takes its own width, so the tag and notes glyph sit right after it. */
  .title {
    flex: 0 1 auto;
    min-width: 0;
    overflow-wrap: anywhere;
    cursor: text;
  }
  mark {
    background: var(--mark);
    color: inherit;
    border-radius: 2px;
  }
  input.title {
    all: unset;
    flex: 1;
    color: var(--text);
  }
  .glyph {
    display: flex;
    width: var(--glyph);
    height: var(--glyph);
    color: var(--text-faint);
  }
  .glyph.blocked {
    color: var(--text-muted);
  }
  .glyph svg {
    width: 100%;
    height: 100%;
    fill: none;
    stroke: currentColor;
    stroke-width: var(--glyph-stroke);
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  /*
    The disclosure, delete and the empty priority ring are quiet: shown on the row the user is
    on, or while open.
  */
  .quiet,
  .priority,
  .notes-glyph {
    padding: 3px;
    margin: -3px;
    border-radius: var(--radius);
  }
  .quiet {
    color: var(--text-muted);
    opacity: 0;
    transition:
      opacity var(--motion-fast) var(--ease),
      transform var(--motion-fast) var(--ease);
  }
  .quiet:hover,
  .priority:hover,
  .notes-glyph:hover {
    background: var(--surface-hover);
  }
  .quiet:hover,
  .notes-glyph:hover {
    color: var(--text);
  }
  .disclosure {
    margin-left: auto;
  }
  /* The priority dot: the same size at every level, so the title never shifts. */
  .priority circle {
    stroke: none;
  }
  .priority[data-priority="low"] circle {
    fill: var(--priority-low);
  }
  .priority[data-priority="medium"] circle {
    fill: var(--priority-med);
  }
  .priority[data-priority="high"] circle {
    fill: var(--priority-high);
  }
  /* No priority: a faint empty ring, shown like the other quiet controls. */
  .priority.quiet circle {
    stroke: var(--text-faint);
  }
  /* A completed task's dot is dimmed like the rest of the row. */
  .row.done .priority:not(.quiet) circle {
    opacity: 0.5;
  }
  .delete:hover {
    color: var(--error);
  }
  .row:hover .quiet,
  .row.selected .quiet,
  .disclosure[aria-expanded="true"] {
    opacity: 1;
  }
  .disclosure[aria-expanded="true"] svg {
    transform: rotate(90deg);
  }
  .disclosure svg {
    transition: transform var(--motion-fast) var(--ease);
  }
  /* The notes sit under the title, with a hairline rule under the check (option C). */
  .notes {
    position: relative;
    margin-top: var(--space-1);
    padding-left: calc(17px + var(--space-3));
    min-width: 0;
    font-size: var(--text-sm);
    line-height: var(--line);
    color: var(--text);
  }
  .compact .notes {
    padding-left: calc(17px + 6px);
  }
  /*
    The margin rule, on the check's centre line: stronger while the raw text is edited, in a
    neutral, since the selected row's accent bar sits just to its left.
  */
  .notes::before {
    content: "";
    position: absolute;
    left: calc((17px - var(--glyph-stroke)) / 2);
    top: 2px;
    bottom: 2px;
    width: var(--glyph-stroke);
    border-radius: 2px;
    background: var(--separator);
    transition: background var(--motion-fast) var(--ease);
  }
  .notes.editing::before {
    background: var(--text-muted);
  }
  .field {
    all: unset;
    display: block;
    box-sizing: border-box;
    width: 100%;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    font-family: var(--font-mono);
    font-size: 12px;
    animation: field-in var(--motion-fast) var(--ease);
  }
  @keyframes field-in {
    from {
      opacity: 0.4;
    }
  }
  .field::placeholder {
    color: var(--text-faint);
  }
</style>
