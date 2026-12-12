## Reviewer: security
## Scope checked
I reviewed the diff f81452d..HEAD in /Users/nacx/src/git-worktrees/dayplan-calendar-views against the spec's Security & privacy section, settled.md and the Security sections of the go and typescript stacks. Commands run: `git diff --stat`, the full diff of internal/core, api, the generated code, prefs.ts and windowfit.ts, and a grep of the ui/src diff for `@html`, innerHTML, eval, localStorage, href, dataTransfer and JSON.parse. I also read ui/src/lib/filter.svelte.ts and the range-loading part of the tasks store.

Trust boundaries: this is a local-only Wails app, and the change adds no new boundary. The only server-side changes are in MoveTask and undo, both in internal/core.
- **The API surface is unchanged.** Only the doc comment changed, in planner.proto and the generated files. No new RPCs or fields, so the existing server-side bounds on range reads (ADR 0011) still hold, as the spec requires. `coverRange` in ui/src/lib/stores/tasks.svelte.ts only issues the existing reads.
- **`descendants`** (internal/core/planner.go:794) runs with mu held and follows ParentID through a `parents` set. A malformed parent cycle stops it, so it can't loop forever. It only moves the moved task's own descendants, with no input from the caller beyond the already-validated task ID.
- **The undo `overlay` merge** (internal/core/undo.go:149) copies into new maps, so it doesn't change the step that was pushed. A test covers this.
- **Prefs:** `loadPrefChoice` (ui/src/lib/prefs.ts:44) only accepts values from an allowlist, so a tampered localStorage value falls back to the default. Only view-mode strings are stored, no secrets.
- **Filter:** plain lower-cased `includes`, no regex built from input, so no ReDoS.
- **No HTML injection:** none of the new Svelte components use `{@html}`/innerHTML, so task titles and notes render as text.
- **Drag and drop:** the drag payloads are internal objects from the drag library (`getData: () => ({type: "day", ...})`). Nothing is parsed from external DataTransfer text.
- **Window resizing:** windowfit.ts only resizes the app's own window, with sizes taken from constants and kept inside the screen's work area. It catches every error.
- **Dependencies:** no package.json or go.mod changes, so nothing new in the supply chain.

## Findings
No findings.

## Learnings candidates
- none
