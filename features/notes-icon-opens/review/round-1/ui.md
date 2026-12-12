## Reviewer: UI
## Scope checked
I read the TaskRow.svelte diff (0253546..HEAD) against the surrounding component and its styles. The other changes in the range are tests and docs. I ran git diff and grep and read the file. I did not run the app.
## Findings
No findings. The notes glyph reuses the existing `.glyph` class and the `.quiet`/`.priority` padding and hover pattern. It uses theme tokens (`--surface-hover`, `--text`, `--text-faint`) and adds no new component, library or hard-coded colour. The component's existing `button { all: unset }` reset covers it. The glyph is not a Tab stop (`tabindex="-1"`), which matches the other glyphs and `settled.md`. The row's doc comment and the `onexpand` prop doc were updated to match.
## Learnings candidates
- none
