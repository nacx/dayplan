## Reviewer: UX
## Scope checked
Round-2 diff fc24da0..HEAD: the TaskRow.svelte change, the SetPriority nil-priority guard in server.go, the undo.go comment, and the acceptance-test refactor. I read the markup at TaskRow.svelte:250-270 and the related CSS. I did not run the app or its CLI.
## Findings
No findings.
- The completed-row dot is dimmed (TaskRow.svelte:507-509, `.row.done .priority:not(.quiet) circle { opacity: 0.5 }`). This meets the spec line "dimmed, like the rest of the row".
- The empty ring stays quiet and undimmed. The glyph keeps its accessible name, tooltip and click target, and its size is unchanged at every level.
- Hover and padding styles are now shared between `.quiet` and `.priority` (TaskRow.svelte:467-486). The visible hover affordance is the same as before for the ring, and the dot gains a hover background that matches the other glyphs.
- Omitting the priority now returns InvalidArgument with the message "priority is required". It is actionable and uses the same error path (`toConnectError` with `core.ErrInvalid`) as the other invalid-request errors.
## Learnings candidates
- none
