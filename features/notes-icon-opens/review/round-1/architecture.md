## Reviewer: architecture
## Scope checked
I read the diff `0253546..HEAD` in `/Users/nacx/src/git-worktrees/dayplan-notes-icon-opens`: `TaskRow.svelte`, `TaskRow.test.ts`, the e2e specs and the acceptance README. I checked it against `design.md`, `settled.md`, `implementation-notes.md`, the UI rules in `/Users/nacx/src/dayplan/.factory/architecture.md`, and the ADR list. I also looked at `end()` and `oncommit` in `TaskRow.svelte` (lines 116 and 257) to judge the build-time deviation. Commands run: `git diff`, `grep`.

## Findings
No findings.

- **Dependency rules:** the change stays inside `ui/src/lib/components/TaskRow.svelte`. It adds no backend calls or imports. Notes still save through the existing path (`notesField` → `onnotes` → actions → store → `client.ts`), so `architecture.md:27` is respected.
- **Placement and interfaces:** the code matches the design. It adds no new prop, interface or seam: the glyph reuses `onexpand`, and `TaskList`, `CalendarGrid` and `DayCell` are unchanged. The markup matches the design contract: `aria-label="Show notes"`, `aria-expanded`, `title="Notes (⇧↩)"`, `tabindex="-1"`, and `stopPropagation`. The CSS joins the existing `.quiet, .priority` hit-area and hover rules rather than duplicating them. This follows the priority-dot exemplar (#26).
- **Deviation:** while the title is being edited, the glyph's `onmousedown` calls `preventDefault`, and its click calls `end("notes")` instead of `onexpand()`. This is listed in `implementation-notes.md` (slice 1) and recorded in `settled.md` [build]. It is architecturally sound: it reuses the existing `oncommit(draft, "notes")` path (Shift+Enter) that the parents already handle, it stays inside TaskRow, and it adds no contract.
- **Abstractions:** no extraction is needed. The glyph and the disclosure share a callback, not logic.
- **ADRs and learnings:** nothing contradicts them. The design proposes no new pattern.

## Learnings candidates
- None found in this review. The design notes that `test/acceptance/today-list/README.md` AC-16 is stale and has already sent it to the learnings inbox.
