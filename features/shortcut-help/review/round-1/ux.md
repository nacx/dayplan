## Reviewer: UX
## Scope checked
I read the spec, `ShortcutHelp.svelte`, `shortcuts.ts`, and the App, ScrollRegion, windowfit and tokens diffs. I compared the old footer hint lists (TaskList and CalendarGrid at fc71b51) against `shortcuts.ts`, and checked the Popover's role, Esc and outside-click handling. I did not launch the app or run the e2e specs.
## Findings
### UX-1 [minor] Some panel labels differ from the former footer
- Where: `ui/src/lib/shortcuts.ts:41-45` (list), `:92-97` (grid)
- Rule: spec Behavior, "lists exactly the shortcuts the footer lists today"; AC-2, "same set as the former footer".
- Evidence: The old footer labelled `␣` as "status" and `⇧S` as "status". The panel now says "next status" and "pick status". The set of keys is identical. The renamed labels are clearer, because the two identical "status" entries were ambiguous. Any test or copy that asserts the old label text would differ, but the spec only needs the key set.
- Fix: Keep the new labels, which is my suggestion. Say in the spec or implementation notes that the wording was deliberately changed, so the AC-2 "exactly" claim isn't read as violated.
### UX-2 [minor] Open state is not exposed to assistive tech beyond `aria-expanded`
- Where: `ui/src/lib/components/ShortcutHelp.svelte:50-61`
- Rule: spec Behavior, "the panel's contents are readable by assistive tech while open".
- Evidence: The button has `aria-haspopup="dialog"` and `aria-expanded`. The popover takes no focus, so a screen-reader user who opens it with `?` gets no announcement and nothing leads them to the panel. The Popover has `role="dialog"` and a label, so the content is in the accessibility tree. I could not confirm what VoiceOver actually does, so this is minor.
- Fix: If a VoiceOver check shows a gap, add `aria-controls` pointing at the panel id. Alternatively, make the panel a `role="region"` with `aria-live="polite"` for the open event.
### UX-3 [minor] Esc does not close the panel while a text field has focus
- Where: `ui/src/App.svelte:~137`
- Rule: spec Behavior, "It closes on Esc".
- Evidence: The Esc branch sits after the `isTextField` early return. If the panel is open and the user clicks into the command bar or a title edit, Esc goes to the field first and the panel stays open until another dismissal. This matches the non-modal design and the rule that text fields keep their keys, and it is probably the intended behaviour. It only needs confirming.
- Fix: None needed if intended. Otherwise let the Esc branch run for text fields too, after the field has handled the key.
## Learnings candidates
- none
