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
  One task in a list: the check (a waiting status draws its own glyph in a dashed check, Blocked
  the circle-slash in a dashed rose one; a right-click or Ctrl+click asks for the status picker),
  its priority dot right after it (a click cycles it; with no priority, a faint empty ring; an
  inert slot of the same size while the title is edited, so the title never moves), the title
  (edited in place, matches of a filter marked), a carried-over glyph when it is from an earlier
  day, a link glyph (a button: a rose no-entry sign when blocked, an accent hop between two tasks
  when linked, and a faint chain on the row the user is on when it has no links, that opens or
  closes the link popover on the row), a quiet tag
  naming the status when in progress, waiting or Blocked (a waiting or Blocked tag is a button
  that asks for the status picker), the status's note after it (alone for To do and Done; muted,
  truncated, dimmed on a completed task, its full text on hover and in the tag's description; a
  button that asks for the picker with its note line), a notes glyph when it has notes (a button, named
  "Show notes", that expands or collapses the row like the disclosure and reports whether it is
  expanded), its reminder as a chip with the time at the right edge (in the accent within the next
  hour; with no reminder, a quiet bell in the same spot on the row the user is on or hovers), and,
  on the row the user is on, a disclosure that expands the notes (and the task's status line, links
  and reminder) below the title and a delete button. A task of a repeating series shows its cadence after the
  title and status tag (`↻ daily`), a button that opens the repeat popover; a top-level task that
  doesn't repeat has a quiet repeat glyph button for it instead, before the reminder, with the
  controls of the row the user is on (none on subtasks, nor on completed tasks). An unselected
  compact row shows only the ↻ glyph (an image named by the cadence). A parent shows how many of its
  subtasks are done (`1/2`) with a chevron, one control that shows or hides them; a subtask is
  indented one check width, on a hairline under its parent's check
  (ADR 0019); a parent the filter shows only for its matching subtasks has a dimmed title, as
  their context. A key that can't act on the row (Tab with nowhere to nest) nudges it: a short
  shake. Tab and Shift+Tab in the title editor nest and un-nest the row without ending the edit.
  It is an option of the parent listbox and takes focus while selected (roving focus), so keys
  reach the list and screen readers follow the selection. The parent owns selection, edit and
  expanded state, by task ID. Expanded notes show rendered (NotesView) until a click or Enter
  edits them as raw text in place; Esc or leaving the field renders them again, and blank notes
  are always the field. Notes save as the user types; each focus of the notes field is one
  editing session. The expanded row's status line, above the notes, edits the status's note in
  place like the title: Enter or leaving the field saves it, Esc puts it back; it never takes the
  focus by itself. The row can be dragged to another place in the list (dnd.ts), except while it
  is edited, a text field has the focus or the pointer is down in the notes, so text selection
  keeps working; the parent shows where it would land. A parent is dragged with its shown
  subtasks (the preview is the whole block), and a task dropped on the right part of a top-level
  row becomes its last subtask.
-->
<script lang="ts">
  import { tick, untrack } from "svelte";
  import type { Attachment } from "svelte/attachments";
  import { LinkRole, Priority, type Task, type TaskLink } from "../../gen/dayplan/v1/planner_pb";
  import { dayKey, toPbDate } from "../day";
  import { draggableTask, taskDropTarget } from "../dnd";
  import { isTextField } from "../keys";
  import { LINK_TOGGLE } from "../linking.svelte";
  import { hasNotes, toggleTask } from "../markdown";
  import { shake } from "../motion";
  import { openExternal } from "../openurl";
  import { priorityLabel } from "../priority";
  import { cadenceText, type Rule } from "../recurrence";
  import { isWaiting, statusInfo } from "../status";
  import {
    isBlockedStatus,
    isDoing,
    isDone,
    MAX_NOTES_LEN,
    MAX_STATUS_NOTE_LEN,
    MAX_TITLE_LEN,
  } from "../stores/tasks.svelte";
  import { isSoon, reminderLabel, reminderWhen } from "../time";
  import NotesView from "./NotesView.svelte";
  import StatusGlyph from "./StatusGlyph.svelte";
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
    reminder,
    now,
    query = "",
    carried = false,
    drop = null,
    accepts = () => false,
    following = false,
    depth = 0,
    context = false,
    progress = null,
    collapsed = false,
    nudging = 0,
    compact = false,
    slot,
    echo = false,
    repeat,
    onselect,
    onedit,
    oncommit,
    oncancel,
    ontoggle,
    onnotes,
    onexpand,
    ondelete,
    onunlink,
    onlink,
    onpriority,
    onreminder,
    onclearreminder,
    oncollapse,
    onindent,
    onoutdent,
    onstatus,
    onnote,
    onrepeat,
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
    /** The task's active reminder (TaskStore.reminderOf), if any: shows the chip. */
    reminder?: Date;
    /** The current minute (Minute): the chip's label and accent read it. */
    now: Date;
    /** The list filter, lower-cased; its first match in the title is marked. */
    query?: string;
    /** The task is from an earlier day than the one shown (carried over). */
    carried?: boolean;
    /**
     * A dragged task would land on this side of the row (the drop indicator), under it as its
     * last subtask ("child"), or below it at the top level ("after", the end of a parent's
     * block), if any.
     */
    drop?: "top" | "bottom" | "child" | "after" | null;
    /**
     * Whether the dragged task `source` may become a subtask here: of this row (its make-child
     * zone) or, for a subtask, of its parent (the gaps around it). None by default (calendar
     * cells show top-level tasks only).
     */
    accepts?: (source: string) => boolean;
    /** The row's parent is being dragged: the subtask goes with it, faded like it. */
    following?: boolean;
    /** 0 for a top-level task, 1 for a subtask (indented under its parent). */
    depth?: 0 | 1;
    /** The filter shows the row only for its matching subtasks: it is dimmed, as their context. */
    context?: boolean;
    /** How many of the task's subtasks are done, of how many; null when it has none. */
    progress?: { done: number; total: number } | null;
    /** The task's subtasks are hidden. */
    collapsed?: boolean;
    /**
     * How many times a key that can't act on the row was pressed on it: each new value nudges
     * the row once (a shake; a still focus ring at reduced motion). 0 when never.
     */
    nudging?: number;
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
    /** The cadence of the repeating series the task is in; undefined when it doesn't repeat. */
    repeat?: Rule;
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
    /** The link glyph was clicked: open or close the link popover on this row, anchored to `anchor`. */
    onlink: (anchor: HTMLElement) => void;
    /** The priority dot was clicked: none → low → medium → high → none. */
    onpriority: () => void;
    /** The reminder chip or bell, or the expanded row's Change or Add reminder, was clicked. */
    onreminder: () => void;
    /** The expanded row's Remove was clicked: clear the reminder. */
    onclearreminder: () => void;
    /** The subtask count was clicked: show or hide the subtasks. */
    oncollapse?: () => void;
    /**
     * Tab in the title editor: nest the task (the edit goes on). Unset (a calendar cell), Tab
     * keeps its browser meaning.
     */
    onindent?: () => void;
    /** Shift+Tab in the title editor: move the subtask out (the edit goes on). */
    onoutdent?: () => void;
    /**
     * The check was right-clicked (or Ctrl+clicked), or the waiting or Blocked tag was clicked:
     * open the status picker at `anchor` (the check). The status note was clicked: open it with
     * its note line focused (`note`).
     */
    onstatus?: (anchor: HTMLElement, note?: boolean) => void;
    /** The expanded row's status line was saved with `note` (untrimmed): set the status's note. */
    onnote?: (note: string) => void;
    /**
     * The cadence label or the repeat glyph button was clicked: open the repeat popover. Set only
     * when the task may repeat (TaskStore.mayRepeat); unset, the row offers no repeat control.
     */
    onrepeat?: () => void;
  } = $props();

  /** The task's ID: the drag attachments are set up again only when it changes. */
  const id = $derived(task.id);
  const done = $derived(isDone(task));
  /** The day of the cell (or list) the row shows in, as a dayKey. */
  const cell = $derived(slot ?? dayKey(toPbDate(day)));
  /** The DOM ID suffix: an echo's IDs carry its cell's day, so they stay unique. */
  const suffix = $derived(echo ? `-${cell}` : "");
  const doing = $derived(isDoing(task));
  /** The task's status: its names, and the key that picks its look. */
  const status = $derived(statusInfo(task.phase));
  /** Waiting for feedback, for review or needing follow-up: open, with its own glyph and tag. */
  const waiting = $derived(isWaiting(task.phase));
  /** Blocked by something outside the app: open, with its own glyph and rose tag. */
  const blockedStatus = $derived(isBlockedStatus(task.phase));
  /**
   * The row shows its affordances: always in a list, only while selected in a calendar cell. A
   * compact row doesn't render the ones it hides, so a month of cells stays light (AC-6).
   */
  const full = $derived(!compact || selected);
  const priority = $derived(priorityLabel(task.priority));
  /** The reminder's full date and time, for its name and the expanded row. */
  const when = $derived(reminder && reminderWhen(reminder));
  /**
   * The pointer is over the row: an unselected compact row renders its bell only then, so a
   * month of cells stays light.
   */
  let hovered = $state(false);
  /**
   * The quiet repeat glyph button: on a full row that doesn't repeat, when the task may start a
   * series (onrepeat is set: a top-level task, not completed).
   */
  const repeatable = $derived(!!onrepeat && full && !repeat && !editing);
  const checkTip = $derived(
    done
      ? "Done · click to reopen"
      : doing
        ? "In progress · click to complete"
        : `${status.name} · click to start · right-click for status`,
  );
  /** The row shows a status tag (in progress, waiting or Blocked), which the note follows. */
  const tagged = $derived(doing || waiting || blockedStatus);
  /** The status tag's and the note's tooltip: the status, its full note, and the click. */
  const noteTip = $derived(`${status.name}: ${task.statusNote} · click to change`);
  /** The blocked glyph's tooltip: how many unfinished tasks block this one. */
  const blockedTip = $derived.by(() => {
    const n = links.filter((l) => {
      const other = l.role === LinkRole.BLOCKED_BY ? resolve(l.taskId) : undefined;
      return !!other && !isDone(other);
    }).length;
    return n === 1 ? "Blocked by 1 task" : `Blocked by ${n} tasks`;
  });
  /** The link glyph's name, by its state: blocked, linked (how many live links) or none. */
  const linkName = $derived.by(() => {
    if (blocked) return blockedTip;
    if (!linked) return "Link task";
    return links.length === 1 ? "Linked to 1 task" : `Linked to ${links.length} tasks`;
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
  let checkEl: HTMLButtonElement;
  let titleEl: HTMLSpanElement | undefined = $state();
  let input: HTMLInputElement | undefined = $state();
  let notesEl: HTMLTextAreaElement | undefined = $state();
  /** The expanded notes: the rendered notes or the field. */
  let notesBox: HTMLDivElement | undefined = $state();
  let draft = $state("");
  /** Set once the current edit has been committed or cancelled, so a later blur is ignored. */
  let ended = false;
  /** The status line's text while it is edited; outside an edit the line shows the task's note. */
  let noteDraft = $state("");
  /** The status line is being edited: from its focus until Enter, Esc or leaving it. */
  let noteEditing = $state(false);
  /**
   * Set while Tab or Shift+Tab nests or un-nests the row being edited: a row moved in the list
   * can lose the focus, which is not the end of the edit.
   */
  let renesting = false;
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
  // notes. A row moved to another place in the list loses the focus, so a new day, rank or parent
  // takes it back.
  $effect(() => {
    void task.day;
    void task.rank;
    void task.parentId;
    if (!selected || editing) return;
    const active = document.activeElement;
    if (active instanceof HTMLInputElement || active instanceof HTMLTextAreaElement) return;
    if (active && notesBox?.contains(active)) return;
    row.focus();
  });

  // A new nudge shakes the row; the value the row mounts with was already shown (or never was).
  let nudged = untrack(() => nudging);
  let shaking: Animation | undefined;
  $effect(() => {
    const n = nudging;
    if (n === nudged) return;
    nudged = n;
    if (!n) return;
    untrack(() => {
      shaking?.cancel();
      shaking = shake(row);
    });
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

  /** The subtask rows shown right below this one (a new-task line among them is left out). */
  function subtaskRows(): HTMLElement[] {
    const out: HTMLElement[] = [];
    for (
      let el = row.nextElementSibling;
      el?.classList.contains("d1");
      el = el.nextElementSibling
    ) {
      if (el instanceof HTMLElement && el.dataset.id) out.push(el);
    }
    return out;
  }

  function click(e: MouseEvent) {
    if (editing || dragged) return;
    if (titleEl?.contains(e.target as Node)) onedit();
    else onselect();
  }

  /** A click on a control in the expanded row: it acts alone, without selecting the row again. */
  function alone(act: () => void) {
    return (e: MouseEvent) => {
      e.stopPropagation();
      act();
    };
  }

  function end(then: "none" | "next" | "notes") {
    if (ended) return;
    ended = true;
    oncommit(draft, then);
  }

  /** Each edit of the status line starts from the task's note at that moment. */
  function startNote() {
    noteDraft = task.statusNote;
    noteEditing = true;
  }

  /** Enter or leaving the status line: saves the note if it changed (the store trims it). */
  function endNote() {
    if (!noteEditing) return;
    noteEditing = false;
    if (noteDraft.trim() !== task.statusNote) onnote?.(noteDraft);
  }

  /** Enter saves the status line, Esc puts the task's note back; either gives the row the focus. */
  function noteKeydown(e: KeyboardEvent) {
    if (e.isComposing || (e.key !== "Enter" && e.key !== "Escape")) return;
    e.preventDefault();
    if (e.key === "Enter") endNote();
    else noteEditing = false;
    row.focus();
  }

  /**
   * Tab and Shift+Tab while editing nest or un-nest the row and keep the edit going: the caret
   * stays where it was, even if the row moved in the list.
   */
  async function renest(outdent: boolean) {
    const el = input;
    if (!el) return;
    const [from, to] = [el.selectionStart, el.selectionEnd];
    renesting = true;
    if (outdent) onoutdent?.();
    else onindent?.();
    await tick();
    renesting = false;
    if (!editing || ended || document.activeElement === el) return;
    el.focus();
    el.setSelectionRange(from, to);
  }

  function keydown(e: KeyboardEvent) {
    if (e.key === "Enter" && !e.isComposing) {
      e.preventDefault();
      end(e.shiftKey ? "notes" : "next");
    } else if (e.key === "Tab" && !e.isComposing && onindent) {
      e.preventDefault();
      void renest(e.shiftKey);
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

<!-- The repeat glyph: a circling arrow. -->
{#snippet repeatGlyph()}
  <svg viewBox="0 0 14 14" aria-hidden="true">
    <path d="M11.25 7.5A4.25 4.25 0 1 1 9.9 3.6" /><path d="M10.25 1.4v2.85H7.4" />
  </svg>
{/snippet}

<!-- The keyboard equivalents of a click (select, Enter to edit, x, Space) are TaskList's keys. -->
<!-- svelte-ignore a11y_click_events_have_key_events -->
<li
  bind:this={row}
  id="task-{task.id}{suffix}"
  data-id={echo ? undefined : task.id}
  data-echo={echo ? task.id : undefined}
  class="row"
  class:compact
  class:incell={slot !== undefined}
  class:selected
  class:editing
  class:done
  class:doing
  class:leaving
  class:d1={depth === 1}
  class:context
  role="option"
  aria-selected={selected}
  aria-labelledby="title-{task.id}{suffix}"
  class:dragging={dragging || following}
  class:drop-top={drop === "top"}
  class:drop-bottom={drop === "bottom"}
  class:drop-child={drop === "child"}
  class:drop-after={drop === "after"}
  tabindex={selected ? 0 : -1}
  onclick={click}
  onpointerdown={() => (dragged = false)}
  onpointerenter={() => (hovered = true)}
  onpointerleave={() => (hovered = false)}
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
    carries: () => (depth === 0 ? subtaskRows() : []),
  })}
  {@attach taskDropTarget({ id, day: () => cell, depth, accepts: (source) => accepts(source) })}
>
  {#if depth === 1}
    <span class="guide" aria-hidden="true"></span>
  {/if}
  <div class="line">
    <!-- aria-description is global in ARIA 1.3; Svelte's role table predates it. -->
    <!-- svelte-ignore a11y_role_supports_aria_props -->
    <button
      bind:this={checkEl}
      type="button"
      class="check"
      role="checkbox"
      aria-checked={done ? "true" : doing || waiting || blockedStatus ? "mixed" : "false"}
      aria-label="Done"
      aria-description={status.name}
      title={checkTip}
      data-status={status.key}
      tabindex="-1"
      onclick={(e) => {
        e.stopPropagation();
        // Ctrl+click is the Mac's right-click: it opens the picker (contextmenu), not a cycle.
        if (e.ctrlKey) return;
        ontoggle();
      }}
      oncontextmenu={(e) => {
        e.preventDefault();
        onstatus?.(checkEl);
      }}
    >
      <StatusGlyph status={status.key} />
    </button>
    <!-- The dot is a fixed column on every row, compact too, so dots and titles line up. -->
    {#if editing}
      <span class="glyph slot" aria-hidden="true"></span>
    {:else}
      <button
        type="button"
        class="glyph priority"
        class:empty={task.priority === Priority.UNSPECIFIED}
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
    {#if editing}
      <input
        bind:this={input}
        bind:value={draft}
        id="title-{task.id}{suffix}"
        class="title"
        maxlength={MAX_TITLE_LEN}
        aria-label="Title"
        onkeydown={keydown}
        onblur={() => {
          if (!renesting) end("none");
        }}
      />
    {:else}
      <span bind:this={titleEl} id="title-{task.id}{suffix}" class="title">
        {#if marked}{marked[0]}<mark>{marked[1]}</mark>{marked[2]}{:else}{task.title}{/if}
      </span>
    {/if}
    {#if progress && !editing}
      <button
        type="button"
        class="count"
        class:complete={progress.done === progress.total}
        aria-label="{progress.done} of {progress.total} subtasks done"
        aria-expanded={!collapsed}
        title="{collapsed ? 'Show' : 'Hide'} subtasks (c)"
        tabindex="-1"
        onclick={(e) => {
          e.stopPropagation();
          oncollapse?.();
        }}
      >
        {progress.done}/{progress.total}<span class="chevron" aria-hidden="true">
          <svg viewBox="0 0 14 14"><path d="M5 3.5 8.5 7 5 10.5" /></svg>
        </span>
      </button>
    {/if}
    <!-- aria-description is global in ARIA 1.3; Svelte's role table predates it. -->
    {#if doing && !editing && full}
      <!-- svelte-ignore a11y_role_supports_aria_props -->
      <span
        class="tag"
        title={task.statusNote ? `${status.name}: ${task.statusNote}` : undefined}
        aria-description={task.statusNote || undefined}
      >
        In progress
      </span>
    {:else if (waiting || blockedStatus) && !editing && full}
      <!-- svelte-ignore a11y_role_supports_aria_props_implicit -->
      <button
        type="button"
        class="tag"
        class:waiting
        class:blocked={blockedStatus}
        title={task.statusNote ? noteTip : `${status.name} · click to change`}
        aria-description={task.statusNote || undefined}
        tabindex="-1"
        onclick={(e) => {
          e.stopPropagation();
          onstatus?.(checkEl);
        }}
      >
        {status.tag}
      </button>
    {/if}
    {#if task.statusNote && !editing && full}
      <button
        type="button"
        class="note"
        class:tagged
        aria-label="Note: {task.statusNote}"
        title={noteTip}
        tabindex="-1"
        onclick={(e) => {
          e.stopPropagation();
          onstatus?.(checkEl, true);
        }}
      >
        {task.statusNote}
      </button>
    {/if}
    {#if repeat && !editing && full}
      {@const cadence = cadenceText(repeat)}
      <button
        type="button"
        class="cadence"
        aria-label="Repeat: {cadence}"
        title="Repeat (Shift+R)"
        tabindex="-1"
        onclick={(e) => {
          e.stopPropagation();
          onrepeat?.();
        }}
      >
        {@render repeatGlyph()}{cadence}
      </button>
    {/if}
    <!--
      The row's icons: the always-visible ones first (carried over, the cadence, notes, a live
      link, the reminder chip), then the ones shown only on hover or on the row the user is on,
      so showing those never moves the others. They never overflow the row: in a narrow calendar
      cell the title gives way first, then whole icons drop from the end, the quiet ones first.
    -->
    <span class="icons">
      {#if carried && full}
        <span class="glyph" role="img" aria-label="Carried over">
          <svg viewBox="0 0 14 14" aria-hidden="true">
            <path d="M3 3.5v3.5h7.5M8 4.5 10.5 7 8 9.5" />
          </svg>
        </span>
      {/if}
      <!-- The cadence is the ↻ glyph alone; the label, the other glyphs and the quiet controls
           show once a compact row is selected. -->
      {#if !full && repeat}
        {@const cadence = cadenceText(repeat)}
        <span
          class="glyph cycle"
          role="img"
          aria-label="Repeat: {cadence}"
          title="Repeat: {cadence}"
        >
          {@render repeatGlyph()}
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
            // While the title is edited, keep its focus: a blur would commit it and shrink the
            // title back to its text, moving the glyph out from under the pointer before the click.
            if (editing) e.preventDefault();
          }}
          onclick={(e) => {
            e.stopPropagation();
            // During a title edit the click commits it and toggles the row like the disclosure:
            // an expanded row collapses, a collapsed one opens the notes, like Shift+Enter.
            if (!editing) onexpand();
            else if (expanded) {
              // A blank title deletes the task; the view ignores the toggle of a task that's gone.
              end("none");
              onexpand();
            } else end("notes");
          }}
        >
          <svg viewBox="0 0 14 14" aria-hidden="true"><path d="M3 4.5h8M3 7h8M3 9.5h5" /></svg>
        </button>
      {/if}
      {#if full}
        <!-- The link glyph is one button in all its states, so its hover and the popover's anchor
             check survive a change of state. -->
        <button
          type="button"
          class="glyph link"
          class:blocked
          class:linked={!blocked && linked}
          class:quiet={!blocked && !linked}
          {...{ [LINK_TOGGLE]: "" }}
          aria-label={linkName}
          title="{linkName} · link (l)"
          tabindex="-1"
          onmousedown={(e) => {
            // While the title is edited, keep its focus: a blur would commit it and bring the
            // priority dot back, moving the glyph out from under the pointer before the click.
            if (editing) e.preventDefault();
          }}
          onclick={(e) => {
            e.stopPropagation();
            // During a title edit the click commits it first; a blank title deletes the task, and
            // the view ignores a task that's gone.
            if (editing) end("none");
            onlink(row);
          }}
        >
          {#if blocked}
            <svg viewBox="0 0 14 14" aria-hidden="true">
              <circle cx="7" cy="7" r="4.75" /><path d="M3.65 10.35l6.7-6.7" />
            </svg>
          {:else if linked}
            <!-- A hop: an arc from this task to the one it is linked with. -->
            <svg viewBox="0 0 14 14" aria-hidden="true">
              <circle cx="3" cy="10.5" r="1.5" /><circle cx="11" cy="10.5" r="1.5" /><path
                d="M3 9a4 4 0 0 1 8 0"
              />
            </svg>
          {:else}
            <svg viewBox="0 0 14 14" aria-hidden="true">
              <path
                d="M6 8a2.4 2.4 0 0 0 3.4 0l2-2a2.4 2.4 0 0 0-3.4-3.4l-.6.6M8 6a2.4 2.4 0 0 0-3.4 0l-2 2a2.4 2.4 0 0 0 3.4 3.4l.6-.6"
              />
            </svg>
          {/if}
        </button>
      {/if}
      {#if reminder}
        <button
          type="button"
          class="glyph reminder chip"
          class:soon={isSoon(reminder, now)}
          aria-label="Reminder {when}"
          title="Reminder: {when} (r)"
          tabindex="-1"
          onmousedown={(e) => {
            // While the title is edited, keep its focus (see the notes glyph).
            if (editing) e.preventDefault();
          }}
          onclick={(e) => {
            e.stopPropagation();
            onreminder();
          }}
        >
          {@render bell()}
          <span>{reminderLabel(reminder, now)}</span>
        </button>
      {:else if !done && !editing && (full || hovered)}
        <!-- With no reminder, a quiet bell where the chip would be: one click spot for both. -->
        <button
          type="button"
          class="glyph quiet reminder bell"
          aria-label="Set reminder"
          title="Set reminder (r)"
          tabindex="-1"
          onclick={(e) => {
            e.stopPropagation();
            onreminder();
          }}
        >
          {@render bell()}
        </button>
      {/if}
      {#if repeatable}
        <button
          type="button"
          class="glyph quiet repeat"
          aria-label="Repeat"
          title="Repeat (Shift+R)"
          tabindex="-1"
          onclick={(e) => {
            e.stopPropagation();
            onrepeat?.();
          }}
        >
          {@render repeatGlyph()}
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
    </span>
  </div>
  {#if expanded}
    <div class="stline" class:blocked={blockedStatus} data-status={status.key}>
      <span class="stglyph" aria-hidden="true">
        {#if status.key === "todo"}
          <svg viewBox="0 0 14 14"><rect x="2.5" y="2.5" width="9" height="9" rx="2.5" /></svg>
        {:else if status.key === "doing"}
          <svg viewBox="0 0 14 14"><rect x="4" y="4" width="6" height="6" rx="1.5" /></svg>
        {:else}
          <StatusGlyph status={status.key} />
        {/if}
      </span>
      <span class="name">{status.name}</span>
      <!-- maxlength counts UTF-16 units: stricter than the core's code points (MAX_STATUS_NOTE_LEN). -->
      <input
        value={noteEditing ? noteDraft : task.statusNote}
        aria-label="Status note"
        maxlength={MAX_STATUS_NOTE_LEN}
        placeholder={blockedStatus ? "What is it blocked on?" : "Add a note"}
        spellcheck="false"
        autocomplete="off"
        onclick={(e) => e.stopPropagation()}
        onfocus={startNote}
        oninput={(e) => (noteDraft = e.currentTarget.value)}
        onkeydown={noteKeydown}
        onblur={endNote}
      />
    </div>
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
    {#if reminder}
      <div class="remline">
        {@render bell()}
        <span>Reminder</span>
        <span class="when">{when}</span>
        <button type="button" class="link" tabindex="-1" onclick={alone(onreminder)}>Change</button>
        <button type="button" class="link" tabindex="-1" onclick={alone(onclearreminder)}>
          Remove
        </button>
      </div>
    {:else if !done}
      <div class="remline">
        {@render bell()}
        <button type="button" class="link" tabindex="-1" onclick={alone(onreminder)}>
          Add reminder
        </button>
      </div>
    {/if}
  {/if}
</li>

{#snippet bell()}
  <svg viewBox="0 0 14 14" aria-hidden="true">
    <path d="M3.6 9.6V6.6a3.4 3.4 0 0 1 6.8 0v3l1 1.1H2.6z" /><path
      d="M5.9 12a1.2 1.2 0 0 0 2.2 0"
    />
  </svg>
{/snippet}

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
  /*
    Nothing runs past a narrow cell: the line clips what still can't fit once the icons have gone
    (a status tag in a sliver of a weekend), with room for the controls' hover and focus rings.
  */
  .compact .line {
    --gap: 6px;
    padding-inline: 3px;
    margin-inline: -3px;
    overflow-x: clip;
  }
  /* The title takes what the icons leave, and gives way to them down to a few letters. */
  .compact .title {
    flex: 1 1000 auto;
    min-width: 3em;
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
  /* A subtask: one check width in; the selected row's accent bar moves in with it. */
  .row.d1 {
    padding-left: calc(var(--space-3) + var(--indent));
  }
  .row.d1.selected::before {
    left: var(--indent);
  }
  /* The hairline that joins a subtask to its parent, centred under the parent's check. */
  .guide {
    position: absolute;
    left: calc(var(--space-3) + 8px);
    top: 0;
    bottom: 0;
    width: 1px;
    background: var(--separator);
  }
  /* The row being dragged stays in place, faded, while its preview follows the pointer. */
  .row.dragging {
    opacity: 0.4;
  }
  /*
   * Where a dragged task would land: an accent line on that edge of the row, one level in for a
   * gap between subtasks and under a row that takes it as its last subtask ("child").
   */
  .row.drop-top::after,
  .row.drop-bottom::after,
  .row.drop-child::after,
  .row.drop-after::after {
    content: "";
    position: absolute;
    left: var(--space-3);
    right: var(--space-3);
    height: 2px;
    border-radius: 2px;
    background: var(--accent);
    pointer-events: none;
  }
  .row.d1.drop-top::after,
  .row.d1.drop-bottom::after,
  .row.drop-child::after {
    left: calc(var(--space-3) + var(--indent));
  }
  .row.drop-top::after {
    top: -1px;
  }
  .row.drop-bottom::after,
  .row.drop-child::after,
  .row.drop-after::after {
    bottom: -1px;
  }
  /* Completed tasks: a quieter check and a grey title that stays readable. */
  .row.done .title {
    color: var(--text-muted);
  }
  /* A parent shown by the filter only as its matching subtasks' context. */
  .row.context .title {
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
    --gap: var(--space-3);
    display: flex;
    align-items: center;
    gap: var(--gap);
  }
  /*
    The icons after the title and status text: one line that never overflows. It shrinks only
    once the title and the note have given way (their shrink factor is far larger: a factor
    under 1 here would leave the overflow undistributed), and icons that no longer fit wrap
    onto a second line the box clips, so they drop whole from the end. It grows on a full row so
    the reminder and the controls reach the right edge; the padding keeps hover and focus rings
    inside the clip.
  */
  .icons {
    flex: 1 1 auto;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    align-content: flex-start;
    column-gap: var(--gap);
    row-gap: var(--space-3);
    min-width: 0;
    max-width: calc(100% - 31px - 3 * var(--gap) - 3em);
    height: 20px;
    padding: 3px;
    margin: -3px;
    overflow: clip;
    /*
      Its empty part is the row's, as before the box: a drag sweeping over the rows would
      otherwise enter and leave it on every row, and WebKit's drag falls behind.
    */
    pointer-events: none;
  }
  .icons > * {
    pointer-events: auto;
  }
  /* A strut as tall as the box, so the first line stays centred when icons wrap away. */
  .icons::before {
    content: "";
    order: -1;
    height: 100%;
    margin-right: calc(-1 * var(--gap));
  }
  .icons:empty {
    display: none;
  }
  .compact .icons {
    flex-grow: 0;
    height: 16px;
  }
  /* In a calendar cell the quiet controls go last, so they are the first to drop. */
  .incell .icons > .quiet {
    order: 1;
  }
  button {
    all: unset;
    flex: none;
    cursor: default;
  }
  /* StatusCheck.svelte (the picker's and the status filter's checks) copies these looks (keyed on
     data-status): change both together. */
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
  .check[aria-checked="mixed"] :global(svg) {
    display: none;
  }
  /* Waiting: a dashed, muted outline around the status's own glyph (no new color). */
  .check:is([data-status="feedback"], [data-status="review"], [data-status="followup"]) {
    border: var(--glyph-stroke) dashed var(--text-muted);
    color: var(--text-muted);
  }
  .check:is([data-status="feedback"], [data-status="review"], [data-status="followup"]):hover {
    border-color: var(--accent);
  }
  .check:is([data-status="feedback"], [data-status="review"], [data-status="followup"])::after {
    content: none;
  }
  .check:is([data-status="feedback"], [data-status="review"], [data-status="followup"])
    :global(svg) {
    display: block;
  }
  /* Blocked: the waiting statuses' dashed outline in the rose of the link blocker, its glyph. */
  .check[data-status="blocked"] {
    border: var(--glyph-stroke) dashed var(--link-blocked);
    color: var(--link-blocked);
  }
  .check[data-status="blocked"]:hover {
    border-color: var(--accent);
  }
  .check[data-status="blocked"]::after {
    content: none;
  }
  .check[data-status="blocked"] :global(svg) {
    display: block;
  }
  /* A parent's done/total, which also shows or hides its subtasks. */
  .count {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    padding: 1px 4px 1px 6px;
    margin: -1px 0;
    border-radius: 5px;
    font-size: 11.5px;
    font-weight: 550;
    font-variant-numeric: tabular-nums;
    color: var(--text-muted);
  }
  .count:hover {
    background: var(--surface-hover);
    color: var(--text);
  }
  .count.complete {
    color: var(--done-check);
  }
  .chevron {
    display: flex;
    width: var(--glyph);
    height: var(--glyph);
  }
  .chevron svg {
    width: 100%;
    height: 100%;
    fill: none;
    stroke: currentColor;
    stroke-width: var(--glyph-stroke);
    stroke-linecap: round;
    stroke-linejoin: round;
    transition: transform var(--motion-fast) var(--ease);
  }
  .count[aria-expanded="true"] .chevron svg {
    transform: rotate(90deg);
  }
  .tag {
    flex: none;
    font-size: 11.5px;
    font-weight: 550;
    color: var(--accent);
    white-space: nowrap;
  }
  /* A waiting status's tag: muted, where "In progress" shows; a click asks for the picker. */
  .tag.waiting {
    color: var(--text-muted);
  }
  /* Blocked's tag: the rose of the link blocker; a click asks for the picker too. */
  .tag.blocked {
    color: var(--link-blocked);
  }
  .tag:is(.waiting, .blocked):hover,
  .note:hover {
    text-decoration: underline;
    text-underline-offset: 2px;
  }
  /*
    The status's note: quiet text after the tag (after a middle dot) or alone, cut with an
    ellipsis; its tooltip has the whole note.
  */
  .note {
    flex: 0 1000 auto;
    min-width: 2em;
    max-width: 34ch;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: var(--text-xs);
    color: var(--text-muted);
  }
  .note.tagged::before {
    content: "· ";
    color: var(--text-faint);
  }
  /* A completed task's note is dimmed like its dot and link glyph. */
  .row.done .note {
    opacity: 0.6;
  }
  /* The cadence of a repeating task: reads like the tag, quieter, and opens the repeat popover. */
  .cadence {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    padding: 1px var(--space-1);
    margin: -1px calc(-1 * var(--space-1));
    border-radius: 5px;
    font-size: var(--text-xs);
    font-weight: 550;
    color: var(--text-muted);
    white-space: nowrap;
  }
  .cadence:hover {
    background: var(--surface-hover);
    color: var(--text);
  }
  .cadence svg {
    width: 12px;
    height: 12px;
    fill: none;
    stroke: currentColor;
    stroke-width: var(--glyph-stroke);
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  /*
    The title takes its own width, so the tag and notes glyph sit right after it. In a narrow
    week column it wraps between words and never gets narrower than its longest one (the note
    and the icons give way instead), up to the line's width, past which a word breaks.
  */
  .title {
    flex: 0 1000 auto;
    min-width: auto;
    max-width: calc(100% - 31px - 2 * var(--gap));
    overflow-wrap: break-word;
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
  /* A compact row's cadence: the title ellipsizes before it. */
  .glyph.cycle {
    flex: none;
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
    The disclosure, delete and the link glyph of a task with no links are quiet: shown on the
    row the user is on, or while open. The priority dot, the notes glyph and the link glyph
    share their hit area. The slot that holds the dot's place while the title is edited has
    the same outer box.
  */
  .quiet,
  .priority,
  .notes-glyph,
  .slot,
  .link {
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
  .notes-glyph:hover,
  .link:hover {
    background: var(--surface-hover);
  }
  .quiet:hover,
  .notes-glyph:hover {
    color: var(--text);
  }
  /* The first of the reminder, the repeat glyph and the disclosure starts the trailing group. */
  .disclosure,
  .repeat {
    margin-left: auto;
  }
  /*
    The reminder leads the trailing group at the right edge, before the repeat glyph and the
    disclosure: a chip with the bell and the time, or with none a quiet bell in the same spot.
  */
  .reminder {
    margin-left: auto;
    border-radius: 999px;
  }
  .reminder ~ :is(.repeat, .disclosure),
  .repeat ~ .disclosure {
    margin-left: -3px;
  }
  .reminder svg {
    flex: none;
    width: var(--glyph);
    height: var(--glyph);
  }
  .chip {
    align-items: center;
    gap: 4px;
    width: auto;
    height: auto;
    padding: 2px 8px 2px 6px;
    background: var(--chip);
    color: var(--text-muted);
    font-size: 11.5px;
    font-variant-numeric: tabular-nums;
    line-height: 16px;
    white-space: nowrap;
  }
  .chip:hover {
    color: var(--text);
  }
  /* Due within the hour. */
  .chip.soon {
    background: var(--surface-selected);
    color: var(--accent);
  }
  .compact .chip {
    padding: 0 6px;
    font-size: 10.5px;
  }
  .bell {
    width: auto;
    height: auto;
    padding: 2px 6px;
    margin: 0 0 0 auto;
  }
  .compact .bell {
    padding: 0 6px;
  }
  .bell:hover {
    background: var(--chip);
  }
  /* Not squeezed by the title field's flex: 1. */
  .slot {
    flex: none;
  }
  /* The priority dot: the same size at every level, so the title never shifts. */
  .priority circle {
    stroke: none;
  }
  /*
    The dot sits where a drag usually starts (right after the check). A drag that starts on its
    SVG stops getting drag moves in WebKit, so a press there lands on the button instead.
  */
  .priority svg {
    pointer-events: none;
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
  /* No priority: a faint empty ring, always shown. */
  .priority.empty circle {
    stroke: var(--text-faint);
  }
  /* A completed task's dot is dimmed like the rest of the row. */
  .row.done .priority:not(.empty) circle {
    opacity: 0.5;
  }
  /* Link glyphs: rose when an unfinished task blocks it, the accent for any other live link. */
  .link.blocked {
    color: var(--link-blocked);
  }
  .link.linked {
    color: var(--link-linked);
  }
  /* A completed task's link glyph is dimmed like its priority dot. */
  .row.done .link:not(.quiet) svg {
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
    /* The check, the gap, the dot and the gap: in line with the title. */
    padding-left: calc(17px + var(--glyph) + 2 * var(--space-3));
    min-width: 0;
    font-size: var(--text-sm);
    line-height: var(--line);
    color: var(--text);
  }
  .compact .notes {
    padding-left: calc(17px + var(--glyph) + 2 * 6px);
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
  /* The expanded row's status line, above the notes: the status and its note, edited in place. */
  .stline {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin-top: var(--space-1);
    padding-left: calc(17px + var(--space-3));
    min-width: 0;
    font-size: var(--text-sm);
    color: var(--text-muted);
  }
  .stglyph {
    display: grid;
    flex: none;
    place-items: center;
    width: var(--glyph);
    height: var(--glyph);
  }
  .stglyph > svg {
    width: 100%;
    height: 100%;
    fill: none;
    stroke: currentColor;
    stroke-width: var(--glyph-stroke);
    stroke-linejoin: round;
  }
  .stline[data-status="doing"] .stglyph {
    color: var(--accent);
  }
  .stline .name {
    flex: none;
    color: var(--text);
  }
  .stline.blocked :is(.stglyph, .name) {
    color: var(--link-blocked);
  }
  /* No focus ring: a tint while hovered or edited, like the picker's note line. */
  .stline input {
    all: unset;
    flex: 1;
    min-width: 0;
    padding: 2px 6px;
    margin: -2px 0;
    border-radius: 4px;
    color: var(--text);
  }
  .stline input::placeholder {
    color: var(--text-faint);
  }
  .stline input:is(:hover, :focus) {
    background: var(--surface-hover);
  }
  /* The expanded row's reminder line, under the notes and links. */
  .remline {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin-top: var(--space-1);
    padding-left: calc(17px + var(--space-3));
    font-size: var(--text-sm);
    color: var(--text-muted);
  }
  .remline svg {
    flex: none;
    width: var(--glyph);
    height: var(--glyph);
    fill: none;
    stroke: currentColor;
    stroke-width: var(--glyph-stroke);
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  .remline .when {
    color: var(--text);
  }
  .link {
    color: var(--accent);
  }
  .link:hover {
    text-decoration: underline;
  }
</style>
