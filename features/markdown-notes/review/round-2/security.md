## Reviewer: security
## Scope checked
Round-2 diff `6adb42f..HEAD` (cc73643). Only `ui/src/lib/components/NotesView.svelte` and its unit test change runtime code. The other changes are e2e fixtures and specs, plus an amendment to ADR 0001. I re-read the round-1 security report, settled.md and the round-2 checks, and read the following code in the worktree: NotesView's `linkOf`, `click`, `auxclick`, `contextmenu` and `keydown` handlers; the anchor construction in `ui/src/lib/markdown.ts`; and the drag/drop code (`dnd.ts`, `dragfix.ts`). I ran only grep and git. Nothing was executed.

Round-1 SEC-1 is resolved. A right-click on a native-menu link could have navigated the webview. `/Users/nacx/src/git-worktrees/dayplan-markdown-notes/ui/src/lib/components/NotesView.svelte` now has an `oncontextmenu` handler that calls `preventDefault()` whenever `linkOf(e)` finds an anchor inside the notes root. Event targets are always elements, so right-clicking a link's text still resolves to the `<a>` through `closest("a")`. Selected non-link text keeps the native menu, so Copy still works. A new unit test (`NotesView.test.ts`) checks both cases.

I also checked the related ways out of the window:
- Left, modifier and middle clicks still go through `preventDefault`, then `onopen`.
- Space on a focused link is now default-prevented, so it can't trigger a native activation. Enter still activates natively as a click, which reaches the guarded `click` handler.
- Dragging a link can't drop its URL into the webview and navigate. Anchors get `draggable="false"` (`markdown.ts:256`), and NotesView sets `-webkit-user-drag: none`.

The new e2e helpers (`setNotes`, `seedNotes`) only call the existing test-only `/__e2e` RPC path under the seed client. They add no production surface. There are no new dependencies.

## Findings
None.

## Learnings candidates
- The round-1 candidate still stands, now as a confirmed pattern. Wails v3 on macOS has no navigation policy. Any `<a>` rendered in selectable text needs clicks, middle clicks and `contextmenu` intercepted, plus `draggable=false`. That way no native path (Open Link, drop) can navigate the app window. Candidate home: architecture.md shell/webview notes, or the Security section of the typescript stack.
