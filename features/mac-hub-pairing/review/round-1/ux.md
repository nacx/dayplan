## Reviewer: UX
## Scope checked
I read the spec and settled.md, the `dayplan-sync` CLI diff, and the sync panel components (SyncMenu, JoinForm, PairView, DevicesList, HubSettings, InlineConfirm) with `sync.ts` and `sync.svelte.ts`. I did not run the CLI or the UI. This is a static read; I did not trace every error path.

The CLI looks consistent with the existing `dayplan-sync` commands. `--help` synopses are updated, `--address` repeats and is validated at flag parse time, and a failed link is reported on stderr without a stack trace. The `devices` output stays tab-separated with a "never" fallback. I found no CLI findings.

## Findings
### UX-1 [major] The hub port has no visible Apply; only Enter applies it
- Where: /Users/nacx/src/git-worktrees/dayplan-mac-hub-pairing/ui/src/lib/components/HubSettings.svelte (the port field, `onkeydown={(e) => enter(e, () => void applyPort())}`)
- Rule: spec "Hub settings: Port editable in place. Applying restarts the listener". AC-18 (recover from "Can't listen on port" by changing the port). Web UI baseline: every flow has a visible way to commit and shows its states.
- Evidence: the port input has no Apply or Save button, and nothing commits on blur. The only trigger is the Enter key, and the adjacent hint ("Devices on this network find the new port by themselves.") does not say so. The extra-address field next to it has an explicit Add button, so the two fields in the same panel behave differently. The recovery path from a busy port goes through this field, so a user who types a new port and clicks away sees the old value come back from the `$effect`, with no message. The status line sends them here ("Choose another port in Hub settings.").
- Fix: add an "Apply" button beside the port input, enabled when the value differs from the saved port. Optionally also apply on blur. Show a brief in-flight or applied state.

### UX-2 [minor] The devices list has no loading state and its error state has no retry
- Where: /Users/nacx/src/git-worktrees/dayplan-mac-hub-pairing/ui/src/lib/components/DevicesList.svelte (the `{#if failure}` / `{:else if devices}` block)
- Rule: learning "A UI list that gates other controls needs its own error state"; Web UI checklist (loading, empty, error and success states).
- Evidence: while `devices` is undefined, the view renders nothing. On failure it shows "Couldn't list the devices." with no retry control, and the user must leave and reopen the view. After a failed revoke, `load()` is called but the failure is only reported to the error log and not shown next to the device.
- Fix: show "Loading devices…" while loading. Add a "Try again" button to the error state, as PairView does. Surface a failed revoke inline.

### UX-3 [minor] Copying fails silently
- Where: /Users/nacx/src/git-worktrees/dayplan-mac-hub-pairing/ui/src/lib/components/PairView.svelte (`copy()`)
- Rule: Web UI: every flow has an error state.
- Evidence: if `navigator.clipboard.writeText` rejects, the code only calls `errors.warn`, which logs to the core. The button stays "Copy" and the user does not know the link was not copied. I did not check whether `errors.warn` raises a visible notice, and the quoted code shows none.
- Fix: show "Couldn't copy" inline, or select the link text so the user can copy it by hand.

### UX-4 [minor] Terminology and join hint differ from the spec and miss the standalone-worker case
- Where: /Users/nacx/src/git-worktrees/dayplan-mac-hub-pairing/ui/src/lib/components/SyncMenu.svelte (choice "Join an existing hub", view title "Join a hub"); /Users/nacx/src/git-worktrees/dayplan-mac-hub-pairing/ui/src/lib/components/JoinForm.svelte (hint)
- Rule: spec "Join an existing worker" (panel table, S2/S3); copy consistent with the spec's terminology.
- Evidence: the UI says "hub" for something that may be a standalone `dayplan-sync` worker (S3). The join form hint only says "On the other Mac: Sync › Pair a device › Copy." It never mentions the setup link that `dayplan-sync` prints, so a user following S3 gets no pointer to it in the form. The `joinError` message says "worker" while the choice says "hub".
- Fix: use "Join an existing worker" as in the spec, or one term throughout. Extend the hint to "…or the setup link printed by dayplan-sync".

### UX-5 [minor] Focus is lost after "New code" and after a confirmed Reset or Remove
- Where: /Users/nacx/src/git-worktrees/dayplan-mac-hub-pairing/ui/src/lib/components/PairView.svelte (`create()`); /Users/nacx/src/git-worktrees/dayplan-mac-hub-pairing/ui/src/lib/components/InlineConfirm.svelte (the confirm button sets `asking = false` and calls `onconfirm`)
- Rule: Web UI accessibility: focus management.
- Evidence: in PairView, clicking "New code" removes the button from the DOM (`qr` is cleared and the "Making a pairing code…" text renders), so keyboard focus drops to the body. That text is not a `role="status"` region, so screen readers do not announce it. InlineConfirm unmounts its focused button on confirm without moving focus.
- Fix: move focus to the new Copy button when the code arrives, or keep a status element. For InlineConfirm, move focus to a stable container such as the panel title, or the next row.

## Learnings candidates
- none
