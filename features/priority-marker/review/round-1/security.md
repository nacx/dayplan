## Reviewer: security
## Scope checked
I read every non-test source change in d0e8f45..HEAD under /Users/nacx/src/git-worktrees/dayplan-priority-marker/ui/src: App.svelte, CalendarGrid.svelte, TaskList.svelte, TaskRow.svelte, the new PriorityCounter.svelte, order.ts, the new phase.ts, priority.ts and stores/tasks.svelte.ts. I also checked the diff for changes to dependency manifests and lockfiles, and read the Security section of the typescript stack file and the spec's security considerations. The only commands run were git diff, grep and sed.
## Findings
None.

What the diff touches:
- **Trust boundaries:** none new. The only input is task data the local core already supplies (priority, phase, title). The changes only add up numbers and move UI elements around.
- **Rendering:** no `{@html}` or innerHTML. PriorityCounter only interpolates numbers and fixed level names into text, `aria-label` and `title`. Svelte escapes all of these. The task title (`task.title` and the filter-highlight `marked` segments) is still rendered as escaped text. Reordering the title input and the priority button in TaskRow keeps the same bindings, `maxlength={MAX_TITLE_LEN}` and handlers.
- **No new network, storage or API surface:** no new RPC calls, no URLs, no localStorage or prefs keys, and no secrets or env vars in the bundle.
- **No new dependencies:** no package.json, lockfile, go.mod or proto changes.
- **The `isDone`/`isDoing` move into phase.ts** is a pure refactor with the same behaviour. The store re-exports both functions, so existing callers still work.
## Learnings candidates
- none
