## Reviewer: spec compliance (SPEC)
## Scope checked
I read spec.md, settled.md, implementation-notes.md and checks.md. I traced the code in the diff range d0e8f45..HEAD: `markdown.ts`, `openurl.ts`, `NotesView.svelte`, the `TaskRow.svelte` diff, and the `App.svelte` and `actions.ts` diffs. I did not re-run any commands. I relied on checks.md (lint, unit, build and the affected e2e specs all green, AC-20 perf spec passing) and did not read the e2e specs line by line. The ~10 ACs marked met below with no code citation, and AC-16/17/19, are met on the strength of that green run.

| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `TaskRow.svelte` `$effect.pre` sets `notesFocus` on expand. `showField` is false for non-blank notes, so `NotesView` mounts and `root.focus()` runs (`NotesView.svelte` focus effect). `markdown.ts` `renderNotes` builds the heading, strong, em and list. |
| AC-2 | met | `markdown.ts` `PAIRED`, `fence`/`code_block`, `hr`, `taskAt`. GFM tables, `s` and linkify are covered. |
| AC-3 | met | `NotesView` `click()` calls `onstartedit` unless the target is a link, a tick, or a selection. `editNotes` sets `notesEditing` and `notesFocus`, and the field is bound to the stored notes. |
| AC-4 | met | `NotesView` `keydown`: plain Enter with `e.target === root` calls `onstartedit`. |
| AC-5 | met | The textarea `onblur` calls `saveNotes()`, then clears `notesEditing` (when `document.hasFocus()`), so `NotesView` mounts with `task.notes`. |
| AC-6 | met | `notesKeydown`: for non-blank notes it saves, sets `notesEditing=false` and `notesFocus=true`, and `onexpand` is not called. Esc on the rendered notes calls `onclose`, which runs `closeNotes`, then `onexpand`. |
| AC-7 | met | `showField = notesEditing \|\| !hasNotes(task.notes)`, so blank and whitespace-only notes always show the field. `notesFocus` focuses it on expand. |
| AC-8 | met | `click()` calls `preventDefault` and `onopen(link.href)`. `openExternal` calls `opener.OpenURL`. `App.svelte` installs `Browser`. The notes stay rendered. |
| AC-9 | met | `openurl.ts` `linkTarget` returns null for denied or scheme-less targets. `markdown.ts` `link()` then renders `span.dead`, so there is no `a` element. |
| AC-10 | met | `gfmAutolink` plus `secureFuzzy`: http(s) URLs, `www.` hosts (given https) and emails (given `mailto:`). Bare domains stay text (settled). |
| AC-11 | met | `tickNotes` calls `toggleTask(task.notes, line)` and `onnotes(next)` with no session, so it is its own undo step. Only the clicked line flips (line index, `markdown.ts` `TASK_LINE`). |
| AC-12 | met | `markdown.ts` `case "image"` returns an `a` or `span.dead` whose text is the alt (or the src). No `img` element is created. |
| AC-13 | met | markdown-it is built with `html:false`, and the `default:` branch emits any unknown token as a text node. |
| AC-14 | met | `NOTES_TAGS`. The align style is converted to a class and `input.tick` is the only attribute-bearing control. |
| AC-15 | met | `TaskRow` is shared by the list and the cells, and `DayCell` passes `saveNotes` through. |
| AC-16 | met | `NotesView` is given `task.notes`, and its render attachment re-runs on change. |
| AC-17 | met, e2e-backed | Checked via checks.md only (e2e green), not by reading the CSS. |
| AC-18 | met | The `notesPointer` guard in `canDrag`, and `click()` skips editing while `selecting()` is true. |
| AC-19 | met, e2e-backed | Token usage was not audited line by line. Slice 3 notes state tokens only. |
| AC-20 | met | `content-visibility` fix, and the perf spec passes per checks.md. TaskRow has a collapsed-row unit test, and `parser()` is lazy. |

Non-goals: no API, protobuf, DB, toolbar, split preview, syntax highlighting, image loading, or Markdown in titles. The glyph and the filter matching are unchanged.

Deviations in implementation-notes.md:
- Scheme-less autolinks need `www.` (settled).
- Esc on blank notes collapses (settled).
- The task-item tightening (settled).
- `tickNotes` skips no-op toggles. This is not user-visible.

## Findings
### SPEC-1 [minor] Middle-click on a link opens it, which the spec does not mention
- Where: `ui/src/lib/components/NotesView.svelte` `auxclick()`
- Rule: Scope creep. The spec describes clicking a link, not other mouse buttons.
- Evidence: `auxclick` calls `onopen` when `e.button === 1`. This is small and consistent with "the app window never navigates". Modifier-clicks are plain clicks and open the link as well.
- Fix: Optional. Either state it in the spec or ADR, or drop the open and just `preventDefault`. No action is needed to meet an AC.

## Learnings candidates
- none
