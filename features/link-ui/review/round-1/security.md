## Reviewer: security
## Scope checked
I read the whole diff for ca09ddf..HEAD in /Users/nacx/src/git-worktrees/dayplan-link-ui. That covers the UI source in ui/src/lib (linking.svelte.ts, TaskRow, TaskList, CalendarGrid, DayCell, Popover, LinkPopover, tokens.css) and the test files. I checked it against the Security section of the typescript/svelte stack: innerHTML, URL handling, secrets, dependencies. I ran `git diff --stat` and `git diff` on the UI sources, and grepped the added lines for `{@html`, `innerHTML`, `href`, `eval`, `window.open`, `BrowserOpenURL` and `style=`.

## Findings
None.

- **No new trust boundaries.** This change is client-side UI state only: open, close and toggle of the link popover, a link glyph button, and an unknown-ID guard. It adds no Go, protobuf or RPC changes and no new store mutations. Linking still goes through the existing LinkPopover and store calls.
- **Task titles are escaped.** They reach the DOM only through Svelte's escaped interpolation: `aria-label={linkName}`, `title="{linkName} · link (l)"` and the Popover `label="Link {task.title}"`. The only `innerHTML` uses are in test files: test/e2e/link-click.spec.ts:840 reads it, and the TaskRow test (diff line ~992) writes a constant fixture.
- **No unsafe attribute spread.** `{...{ [LINK_TOGGLE]: "" }}` in ui/src/lib/components/TaskRow.svelte spreads a constant attribute name, so input can't inject attributes.
- **No unsafe selectors.** `isLinkToggle` in ui/src/lib/linking.svelte.ts uses a constant selector with `closest`. The `querySelector('li[aria-selected="true"]')` call in ui/src/lib/components/CalendarGrid.svelte is also constant, so no input reaches a selector.
- **No dependency changes.** Neither package.json nor any lockfile is in the diff.
- **No secrets, URLs or other risky sinks.** Nothing in the change stores secrets, handles URLs, or uses a new navigation or external-open path.

## Learnings candidates
- none
