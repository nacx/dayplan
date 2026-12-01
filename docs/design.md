# Visual design

Minimal but beautiful (tenet 11). Tokens live in [`ui/src/styles/tokens.css`](../ui/src/styles/tokens.css);
components use tokens, never raw values.

- **Type.** System font only (SF Pro on macOS); no web fonts. Base 14 px, line height 1.45; day
  headings 22 px / 600. Text is the interface: metadata never competes with titles.
- **Space.** 4 / 6 / 10 / 16 / 32 px scale. Rows breathe; the list is centred with a max width
  of 720 px so lines stay readable.
- **Color.** Near-neutral surfaces, one accent, light and dark themes via `prefers-color-scheme`.
  Hover is a 4–6% tint, not a border. Completed tasks are dimmed, not struck through loudly.
- **Glyphs.** Priority, phase, blocked, carried-over and links are small, quiet glyphs beside the
  title, never badges with text.
- **Motion.** 120 ms for feedback, 160 ms for layout changes, `cubic-bezier(0.2, 0, 0, 1)`.
  Reorders and moves use FLIP; only `transform` and `opacity` animate. Motion turns off under
  `prefers-reduced-motion`.
- **Window.** Hidden title bar with translucent backdrop; the header is the drag region.
