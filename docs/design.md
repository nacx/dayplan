# Visual design

Minimal but beautiful (tenet 11). Tokens live in [`ui/src/styles/tokens.css`](../ui/src/styles/tokens.css);
components use tokens, never raw values.

- **Type.** System font only (SF Pro on macOS); no web fonts. Base 14 px, line height 1.45; day
  headings 22 px / 600. Text is the interface: metadata never competes with titles.
- **Space.** 4 / 6 / 10 / 16 / 32 px scale. Rows breathe; the list is centred with a max width
  of 720 px so lines stay readable.
- **Layout ("Command").** A command bar on top is the brightest surface: typing adds a task, a
  leading `/` filters the list in place. Below it, a small uppercase date header with the open
  count and the show-completed toggle, then the rows and a footer of key hints.
- **Color.** Graphite neutrals, one orange accent, light and dark themes via
  `prefers-color-scheme`. Hover is a tint, not a border; the selected row is a tint plus a short
  accent bar. No focus rings on the bar, rows, title edits or notes: the caret is the cue.
  Completed tasks get a toned-down orange check and a grey (still readable) title.
- **Glyphs.** Priority, phase, blocked, carried-over and links are small, quiet glyphs beside the
  title, never badges with text. The row's actions are glyphs too: a chevron for the notes
  disclosure and a trash can for delete.
- **Priority.** A small dot after the title, the same size at every level: grey for low, amber
  for medium, red for high (`--priority-*`); no priority shows a faint ring on hover and selection.
- **Motion.** 120 ms for feedback, 160 ms for layout changes, `cubic-bezier(0.2, 0, 0, 1)`.
  Reorders and moves use FLIP; only `transform` and `opacity` animate. Motion turns off under
  `prefers-reduced-motion`.
- **Window.** Hidden title bar with translucent backdrop; the header is the drag region.
