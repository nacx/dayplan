# Handoff: markdown-notes

## Source: GitHub issue #17 (https://github.com/nacx/dayplan/issues/17), verbatim

### Support Markdown in task notes

Render task notes as Markdown, so they can hold links, lists, code and emphasis.

## Scope
- Notes are stored as plain Markdown text. The API and the database don't change.
- An expanded row shows the rendered notes. Clicking them switches to editing the raw text in place, and leaving the field renders them again (tenet 1). No split preview, no toolbar.
- Support CommonMark plus GitHub-style task lists, tables, strikethrough and autolinks.
- Links open in the default browser, never inside the app's webview.
- **Sanitize the rendered HTML.** Notes are user text, but they can be pasted from anywhere, so no scripts, event handlers, iframes or remote images may run or load.
- Rendering must keep the never-wait budget (tenet 9): pick a small, fast parser and render only expanded rows.
- The rendered notes follow the design tokens (type, spacing, colors) in light and dark mode.

## Rules
Tenets 1, 7, 9 and 11, and `docs/design.md`.


## Issue metadata
- Type Feature, Priority Medium, Effort Medium, label `area: list`.
- The user's words: "support markdown in the task notes".

## What already exists (base 0253546)
- Notes are a plain `textarea` in the expanded row of `ui/src/lib/components/TaskRow.svelte` (today list, #1). The expanded row also shows task links (`TaskLinks`, #27), and the week/month cells reuse TaskRow (#29). Check how notes behave in calendar cells.
- Notes are stored as plain text in the API and the database; the issue says nothing there changes. This is a UI-only feature unless the spec finds otherwise.
- The app runs in WKWebView inside Wails. Links must open in the default browser, never navigate the webview: check how Wails v3 opens external URLs (shell concern in `main.go`, ADR 0001), and whether the UI can call it without a Wails import outside `main.go`.

## Security (from the issue)
- Sanitize rendered HTML: no scripts, event handlers, iframes, or remote images. Pick a small, fast, maintained parser and sanitizer; any new npm dependency must respect `ui/.npmrc` (minimum release age) and be pinned. The security reviewer will check this.

## Visual design rule (user, 2026-12-05)
This feature changes how notes are presented (rendered vs. editing, typography of headings, lists, code, task lists, tables). The design phase must give the user **3 visual design options in one interactive HTML prototype** (`design-options.html` in the feature folder, published as a private Artifact), with real interactions (click to edit, blur to render, light/dark), and let them choose before the design gate. See `.factory/project.md` → Quality bars.

## Parallel work
- **subtasks** (#8) and **swipe-navigation** (#36) are in build; **scheduling** (#9) is paused in design. subtasks also adds content to the expanded row: keep the expanded row's layout coherent and keep this change confined to the notes area.

## User constraints (from earlier sessions)
- Tenets in docs/tenets.md are non-negotiable: in place (no split preview, no toolbar), never wait (render only expanded rows, fast parser), minimal but beautiful, design tokens in light and dark.
- macOS only. Verify by launching the real installed app before saying done (including clicking a link).
- Repo conventions: ADRs committed in docs/adr (check the highest number on main and every sibling branch/worktree); e2e tests in test/e2e for key flows; acceptance tests only if the API changes; `make check` must pass before finishing.
- The PR description should say `Closes #17`.

## First step
Run the spec phase.
