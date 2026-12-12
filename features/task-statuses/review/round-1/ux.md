## Reviewer: UX
## Scope checked
I read the diff (ca09ddf..HEAD) for `StatusMenu`, `StatusGlyph`, `Popover`, `TaskRow`, `TaskList`, `CalendarGrid`, `DayCell`, `actions.ts` and `status.ts`. I compared them with `spec.md`, `settled.md` and the existing LinkPopover pattern. I did not run the app or the tests. This is a code-reading review of the Web UI only.
## Findings
### UX-1 [minor] Done and In progress check tooltips don't mention the right-click picker
- Where: /Users/nacx/src/git-worktrees/dayplan-task-statuses/ui/src/lib/components/TaskRow.svelte:219-224
- Rule: AC-17 (the tooltip names the full status). The To do tooltip was extended with "right-click for status" in the build step.
- Evidence: The To do and waiting tooltips read `${status.name} · click to start · right-click for status`. The Done tooltip is still "Done · click to reopen" and the In progress tooltip is still "In progress · click to complete". The picker is a primary new interaction, but a user hovering a Done or In progress check doesn't learn about it. The `⇧S` key hint covers keyboard discovery only.
- Fix: Either append "· right-click for status" to all the tooltips, or leave them as they are and record that as a decision. Check the existing e2e locators and tests that match the "In progress" tooltip text before changing it.
### UX-2 [minor] The waiting tag is not reachable by tab
- Where: /Users/nacx/src/git-worktrees/dayplan-task-statuses/ui/src/lib/components/TaskRow.svelte (the `button.tag.waiting` element, `tabindex="-1"`)
- Rule: Web UI accessibility checklist. Keyboard users get the same action from Shift+S, and the check also has `tabindex="-1"`, so this matches the existing row pattern.
- Evidence: The tag is a real `<button>` with an accessible name and a title, but it is not tabbable. That is consistent with the rest of the row. I could not confirm whether screen-reader users learn about Shift+S, because the check's `aria-description` names only the status.
- Fix: No change is needed unless a screen-reader pass shows a gap. To confirm, run VoiceOver on a waiting row and check that the Shift+S hint is announced somewhere, such as the key hints bar.
## Learnings candidates
- none
