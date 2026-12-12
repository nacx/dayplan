## Reviewer: security
## Scope checked
I read the round-1 context pack and the diff for fc71b51..b685d22. I looked closely at ui/src/App.svelte, ui/src/lib/components/ShortcutHelp.svelte, ui/src/lib/windowfit.ts, ui/src/styles/tokens.css and ScrollRegion.svelte. I grepped the UI diff for risky sinks (`{@html}`, innerHTML, eval, href, window.*, fetch, storage) and checked for any manifest or lockfile changes (package.json, go.mod, go.sum). I did not run any code.

## Findings
None.

The only trust boundary this change touches is local keyboard and mouse input in the Wails webview:
- **What the panel shows:** the shortcuts panel renders a fixed, hard-coded table (`shortcutsFor(mode)` in ui/src/lib/shortcuts.ts) through normal Svelte text interpolation. It shows no user or task data, and there is no `{@html}` or other raw HTML.
- **What the keys do:** `?` and Esc only flip a local `help` boolean in App.svelte. They make no backend or API calls and don't touch files, links or the shell.
- **Dependencies:** none were added. No manifest or lockfile changed.
- **Removed code:** deleting Hints.svelte and the old hint markup in CalendarGrid and TaskList takes code away without adding anything that could be attacked.
- **The flagged CSS file:** the context pack listed ui/src/styles/tokens.css as security-sensitive. The diff there only changes two comments, so that flag is a false positive.

The spec has no security considerations section. That fits a feature that only changes how the UI looks.

## Learnings candidates
- The risk trigger that marks `ui/src/styles/tokens.css` as a "security-sensitive path" is too broad. It probably matches on "tokens" in the file name. Narrow the pattern so CSS design-token files don't trigger a security review.
