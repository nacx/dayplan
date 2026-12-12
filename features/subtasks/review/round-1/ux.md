## Reviewer: UX
## Scope checked
I read the diff for TaskRow, NewTaskLine, CommandBar, motion.ts and tokens.css. I also read the TaskList key handling (indent, outdent, collapse, indentBar, indentLine, lineKeydown, HINTS) and the key tables in docs/design.md. I did not run the app or the e2e suite, so this is a code read only.

Against the spec, the keyboard and focus flows behave as written:
- Every no-op Tab case nudges: first task, parent, subtask, previous task done, and Shift+Tab on a top-level task.
- The nudge is a shake, or a still focus ring at reduced motion (motion.ts), with no state change and no undo step.
- The caret and focus are kept through Tab and Shift+Tab in the title editor (the `renesting` guard) and in the new-task line.
- Collapse moves a subtask selection to the parent.
- The count and chevron are one button with a clear aria-label and `aria-expanded`.
- Reused patterns: the NewTaskLine nudge and `.guide` hairline, and the same shake used on the bar.

## Findings
### UX-1 [minor] Key reference docs don't mention the new keys
- Where: /Users/nacx/src/git-worktrees/dayplan-subtasks/docs/design.md:104-135 (the "Keys" section)
- Rule: the key tables are the product's key reference. The HINTS bar in TaskList.svelte:64-65 already lists `⇥` and `c`.
- Evidence: `grep 'Tab\|ubtask' docs/design.md README.md` finds nothing. The diff touches docs/ only for the ADRs (0013, 0017, 0019). The grid table also lists keys such as Alt+↑/↓ whose behaviour changed for subtasks.
- Fix: add `Tab` / `Shift+Tab` (nest / un-nest, also while typing) and `c` (collapse subtasks) to the Keys section. Add a short "Subtasks" paragraph on the visual language: indent, hairline, count and chevron, and the nudge.

### UX-2 [minor] The key hint bar only teaches half of the nesting pair
- Where: /Users/nacx/src/git-worktrees/dayplan-subtasks/ui/src/lib/components/TaskList.svelte:63
- Rule: the principle that the UI should make its keys discoverable. The hint bar is the product's discovery surface, and this entry is `{ keys: ["⇥"], label: "nest" }`.
- Evidence: Shift+Tab (un-nest) is not shown anywhere in the UI. Its only visible cue is the nudge on a top-level task. Nesting is not discoverable from the title editor or the new-task line either, because hints may not show there.
- Fix: label the hint `⇥ / ⇧⇥` "nest", or add a separate `⇧⇥` "unnest" hint. Confirm the hint row still fits at the minimum window width, since it is now 14 items. I did not measure this.

### UX-3 [minor] Screen readers get no depth cue for a subtask
- Where: /Users/nacx/src/git-worktrees/dayplan-subtasks/ui/src/lib/components/TaskRow.svelte:~473 (the row's `aria-labelledby` points only at the title)
- Rule: accessibility, in the Web UI checklist item "labels, ARIA only where needed".
- Evidence: a subtask is a flat `role="option"` with the same label as a top-level task, and the indent and hairline are visual only. `aria-level` is not valid on `option`. A screen-reader user walking the rows can't tell a subtask from a top-level task. The parent's count button is `tabindex=-1` and `aria-label`led, so it is reachable only through the virtual cursor.
- Fix: this is not blocking for a keyboard-first, single-user macOS app. If addressed, append a visually hidden "subtask of {parent title}" to the subtask's accessible name. If not, record it as a known limitation.

## Learnings candidates
- The brain has no rule that new keys or gestures must update the docs/design.md Keys section and the HINTS bar together. Subtasks updated the HINTS but not the docs.
