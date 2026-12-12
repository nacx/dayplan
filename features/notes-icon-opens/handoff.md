# Handoff: notes-icon-opens

## Source: GitHub issue #31 (https://github.com/nacx/dayplan/issues/31), verbatim

### Show notes when clicking the notes icon

Right now notes are only opened when clicking the link to expand. I'd like the notes icon to also open the notes when clicked, because that's what's intuitive for users.

## Issue metadata
- Type Feature, label `area: list`. A small UI change.

## What already exists (base 0253546)
- `ui/src/lib/components/TaskRow.svelte` shows a notes glyph on rows that have notes, and a separate disclosure chevron that expands the row (notes textarea, plus task links from #27). Today the notes glyph is not clickable; only the disclosure expands. The week/month cells reuse TaskRow (#29), so check the behaviour there too.
- Decide in the spec: does clicking the notes glyph just expand the row (same as the disclosure), or expand and put the caret in the notes? Does clicking it again collapse? Keyboard parity (Shift+Enter already expands).

## Parallel work (avoid conflicts)
- **markdown-notes** (#17) is in spec and changes how notes render in the expanded row; **subtasks** (#8) is in build and also adds content to the expanded row. Both touch TaskRow. Keep this change to the notes glyph's click handling and its affordance, and expect a small rebase.

## Visual design rule (user, 2026-12-05)
If the feature changes how the UI presents things (for example the notes glyph gets a hover state or a pointer, or the row gains a new affordance), the design phase must give the user **3 visual design options in one interactive HTML prototype** (`design-options.html` in the feature folder, published as a private Artifact) and let them choose before the design gate. A pure behaviour change with no visual difference skips this; say which applies at the design gate. See `.factory/project.md` → Quality bars.

## User constraints (from earlier sessions)
- Tenets in docs/tenets.md: in place, minimum clicks, keyboard parity, quiet glyphs.
- macOS only. Verify by launching the real installed app before saying done.
- e2e test in test/e2e for the click flow; `make check` must pass before finishing.
- The PR description should say `Closes #31`.

## First step (updated)
Done (HEAD 7a0f8de). Remaining: the human clicks the glyph in the real app; open the PR when asked (Closes #31). Still to do before done: click the glyph in the real installed app.
