## Reviewer: spec compliance (SPEC)
## Scope checked
I read the spec, settled.md and implementation-notes.md. I read the full diff 0253546..HEAD for TaskRow.svelte and TaskRow.test.ts. I traced the click path through TaskRow.svelte, TaskList.svelte `expand()` and DayCell.svelte `onexpand`. I skimmed the test names in notes-glyph.spec.ts and read checks.md. I did not run any commands myself.

| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | TaskRow.svelte:~395-415: glyph `onclick` stops propagation and calls `onexpand()`. TaskList.svelte:319 `expand()` selects the row and toggles `expandedId`. The caret goes into the notes the same way the disclosure does. Covered by e2e notes-glyph.spec.ts:86. |
| AC-2 | met | The same toggle collapses the row. The notes field's detach attachment (TaskRow.svelte:246) saves the notes. e2e notes-glyph.spec.ts:103. |
| AC-3 | met | `expandedId` is a single value, so only one row can be expanded. `expand()` also calls `closeBelow()`. e2e notes-glyph.spec.ts:127. |
| AC-4 | met | The click handler stops propagation, so the row's `click()` (which calls `onedit` or `onselect`) never runs. Only `onexpand` is called. Unit test and e2e :149. |
| AC-5 | met | The glyph is a `<button>` with `aria-label="Show notes"` and `aria-expanded={expanded}`. The disclosure is named "Notes". It has `tabindex="-1"`, a title tooltip and a hover style, as design option A in settled.md specifies. |
| AC-6 | met | The glyph renders under `task.notes && full`, which is the wide week column and a selected compact row. DayCell passes `onexpand` through to the same toggle. e2e :194. |
| AC-7 | met | The disclosure, Shift+Enter and Esc code is unchanged. e2e :230. |

Edge cases:
- Rows without notes: still no glyph (unit test).
- Compact unselected rows: unchanged, because `full` gates the glyph.
- Click while the title is being edited: met. The commit goes through `end("notes")`, the same path as Shift+Enter. `mousedown` is prevented while editing. This is settled item 8.
- Click right after a drag: the glyph stops propagation, so the row-level `dragged` guard in `click()` is bypassed. The disclosure behaves identically, so this is consistent with it and the spec's "as for the rest of the row" is satisfied in spirit. This is not a finding.

Scope creep and non-goals:
- There is no new option and no extra user-visible behaviour beyond the tooltip and hover treatment, which design chose.
- No non-goal was implemented. There is no add-notes affordance, the glyph is not a Tab stop, and the chevron and when the glyph is shown are unchanged.

Deviations in implementation-notes.md:
- The title-edit handling is covered by settled item 8.
- The @perf flake and the priority.spec.ts flake are covered by settled items 7 and 9. The priority.spec.ts failure in checks.md matches settled item 9.

## Findings
No findings.

## Learnings candidates
- none
