---
title: Notes
description: Markdown notes on any task, written and read in place.
---

Every task can carry notes: context, a checklist, links to the pull request or the design doc.
Notes open right below the task, in the list.

<Shot name="notes" alt="A task expanded in place: its status line, Markdown notes with a heading, a list and a link, the task it is needed by, and its reminder" />

## Open and close the notes

- Select the task and press <Kbd>⇧</Kbd><Kbd>↩</Kbd>.
- Or click the chevron at the end of the row, or the notes glyph after the title (it shows when a
  task has notes).

The expanded task shows, in order: its status line with the [status note](status-and-priority.md#status-notes),
the notes, its [links](links.md), and its [reminder](reminders.md). Press <Kbd>⇧</Kbd><Kbd>↩</Kbd>
or <Kbd>Esc</Kbd> to fold it again.

## Write

Notes show formatted. Click them, or press <Kbd>↩</Kbd>, to edit the text itself. Press
<Kbd>Esc</Kbd> or click elsewhere to see it formatted again. A task without notes opens straight
into an empty **Notes** field.

There is no save button: Dayplan saves a moment after you stop typing. A whole editing session
counts as one step for undo.

## Markdown

Notes use Markdown, the same plain-text formatting as GitHub:

| You type | You get |
|---|---|
| `**bold**`, `*italic*`, `~~struck~~` | **bold**, *italic*, ~~struck~~ |
| `# Heading` | A small uppercase label |
| `- item` or `1. item` | A list |
| `- [ ] item`, `- [x] item` | A checklist |
| `` `code` `` and fenced code blocks | Code |
| `> quote` | A quote |
| `[text](https://example.com)` | A link |
| A bare `https://` address, `www.` address or email | A link |
| A table, with pipes | A table |

### Checklists

Click a checklist item's box to tick or untick it. Dayplan updates the `[ ]` in the text for you, as
its own undo step.

### Links

Links open outside Dayplan: web pages in your browser, and app links such as `slack://` or
`obsidian://` in their apps. For safety, links that would run code or read local files are not
followed and show as plain text. Images are never loaded; they show as a link to their source.
