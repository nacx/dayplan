## Reviewer: UI
## Scope checked
I read the UI diff (`SyncMenu`, `InlineConfirm`, `JoinForm`, `PairView`, `HubSettings`, `DevicesList`, and the `App.svelte` and `tokens.css` changes). I compared them with the existing components (`ThemeMenu`, `Popover`, `RepeatPopover`, `MiniCalendar`) via grep for shared button, colour and popover patterns, and with `abstractions.md`. I ran no tests or builds; this was a read-only review.
## Findings
### UI-1 [major] The popover button, hint and separator styles are copy-pasted across five components
- Where: `ui/src/lib/components/InlineConfirm.svelte:~108`, `JoinForm.svelte:~146`, `PairView.svelte:~189`, `HubSettings.svelte:~270`. The `.hint/.err` pairs are also repeated in those three, plus `DevicesList.svelte`. `.sep` is in `HubSettings.svelte` and `SyncMenu.svelte`.
- Rule: abstractions.md says "check here before writing anything new" and reuse existing primitives. stacks/typescript.md Components says to reuse and avoid duplication.
- Evidence: the same `.btn` block (`all: unset; padding 4px 10px; background var(--chip); hover var(--surface-hover); focus-visible inset focus`) is declared four times. `JoinForm` varies only the padding (12px vs 10px) and adds `.primary`. The `.hint/.err` pair (`margin 0; text-xs; muted` / `error`) is declared in four components. `.sep` is declared twice. No shared popover button exists in `ui/src/lib/components`, so this is not a duplicate of an existing component. It is a new primitive repeated five times, and the paddings have already drifted.
- Fix: extract one small `PopoverButton.svelte` (props `variant: "default" | "primary" | "danger"`, plus children and `onclick`). Alternatively, put `.btn`, `.hint`, `.err` and `.sep` in one shared stylesheet or `:global` block for the sync panel. `InlineConfirm`'s `.btn` and `.btn.danger` can then use it as well.
### UI-2 [minor] A hard-coded colour on the primary button instead of the token the other components use
- Where: `ui/src/lib/components/JoinForm.svelte:169` (`color: #fff` on `.btn.primary`)
- Rule: the design system uses theme tokens, not literals.
- Evidence: `RepeatPopover.svelte:467-468` and `MiniCalendar.svelte:170-171` put text on `--accent` with `color: var(--surface)`. In the dark theme `#fff` on `#ff7a45` also differs from those. The `#fff` and `#18181b` in `PairView.svelte:152-171` are deliberate for the QR code and commented, so they are fine.
- Fix: use `color: var(--surface)`.
### UI-3 [minor] The devices list shows nothing while it loads, and its error has no retry
- Where: `ui/src/lib/components/DevicesList.svelte:~38-72`
- Rule: "Every async UI path handles loading/empty/error" (stacks/typescript.md). The empty state exists.
- Evidence: while `devices` is undefined and there is no failure, the view is blank. A failed list shows "Couldn't list the devices." with no way to retry, while `PairView` offers "Try again". The learnings entry "A UI list that gates other controls needs its own error state" is about gating lists, so I mark this minor.
- Fix: render a quiet "Loading…" line while `devices` is undefined. Add a "Try again" button next to the error that calls `load()`.
## Learnings candidates
- abstractions.md has no entry for a shared popover button or form-control style (small `.btn`, `.hint/.err`, field input). Add one once UI-1 is resolved. The catalogue's UI components section is also thin on the sync panel components (`SyncMenu`, `InlineConfirm`, `SyncState`), which the learn phase should add.
