## Reviewer: architecture
## Scope checked
I reviewed the feature diff against the branch point. The brief's range `d0e8f45f..HEAD` doesn't resolve because of a trailing "f" typo. `d0e8f45..HEAD` is the merged origin/main tip, so it gives the same feature-only diff as `merge-base(HEAD, origin/main)..HEAD`: 24 files. I read in full:
- `ui/src/lib/openurl.ts`, `NotesView.svelte` (script), the `TaskRow.svelte` diff, and the `App.svelte`, `actions.ts`, `tokens.css` and `package.json` diffs
- `docs/architecture.md`, `docs/adr/0023-markdown-notes-and-external-links.md`, and the ADR 0001/0007/0013 status lines

I also read the `markdown.ts` imports and exports and grepped every `@wailsio/runtime` and `errors.svelte` importer. I checked all of this against brain architecture/abstractions/conventions/learnings, design.md, settled.md, implementation-notes.md and checks.md. I ran no build or test commands; checks.md already records lint, test and build at exit 0.

The dependency rules hold:
- Only `App.svelte` imports runtime values (`Browser`, `Window`). `openurl.ts` and `windowfit.ts` import runtime types only.
- No new RPC. Saves go through `RowActions.saveNotes` → `TaskStore.update`.
- `markdown-it` is imported only in `markdown.ts`.

Placement, interfaces and abstractions all match the design:
- **Placement:** `NotesView` is a presentational component like the `TaskLinks` exemplar, and `markdown.ts` is a pure lib module. The props contract is exact: `onnotes(text, session?)` and `saveNotes(t, text, session?)`.
- **Interfaces:** `UrlOpener` is a justified seam (the runtime, a test fake, a future web shell), and `docs/architecture.md` records it in the seams table.
- **Abstractions:** the `--font-mono` extraction is warranted (one inline copy becomes one token; `kbd` uses it).
- **ADR 0023:** it states the amended runtime rule, and `docs/architecture.md` now has it.
- **Deviations:** all are listed in implementation-notes.md and are architecturally neutral: the stricter task-item detection, the `tickNotes` no-op skip, the `content-visibility` fix and the unchanged TaskList/DayCell lambdas.

## Findings
### ARCH-1 [major] ADR 0001 has no back-reference to the ADR that amends it
- Where: `docs/adr/0001-wails-as-shell.md:3` (status) and `:10` ("Wails is only the window shell (window, menus, asset …")
- Rule: the repo's ADR amendment pattern. Amended ADRs carry "amended by [NNNN]" in their status line: `docs/adr/0007-pragmatic-dnd.md:3-6` (amended by 0020), `docs/adr/0013-undo-steps.md:3-5` (amended by 0020), `docs/adr/0017-explicit-neighbour-moves.md:20` (amended by 0020). The brain says `docs/adr/` is the source of truth (`.factory/architecture.md:3`).
- Evidence: ADR 0023 says "amends [0001]" (`docs/adr/0023-markdown-notes-and-external-links.md:19`, `:49`). ADR 0001's status still reads only "accepted (2026-12-01)", and its body still says Wails is only the window shell. Someone who reads ADR 0001 gets a rule the code now breaks (`App.svelte` calls `setOpener(Browser)`) with nothing pointing them to 0023.
- Fix: extend ADR 0001's status line, for example: `accepted (2026-12-01); amended by [0023](0023-markdown-notes-and-external-links.md): the shell also opens URLs (Browser.OpenURL), runtime values imported only by App.svelte`.

## Learnings candidates
- The brain's `.factory/architecture.md:27` is stale. It still says "the Wails runtime is allowed only for window concerns (`App.svelte:37`)". After ADR 0023 the rule is: shell concerns (the window and opening URLs); runtime values are imported only by `App.svelte`; lib seams (`windowfit.ts`, `openurl.ts`) import runtime types only and get the value from `App`. Update it in the learn phase. Also add a "UI → OS URL handler · `UrlOpener`" line.
- Abstractions catalogue (learn phase): add `markdown.ts` (`renderNotes` / `toggleTask` / `hasNotes` / `NOTES_TAGS`, the token-to-DOM walker; extend `NOTES_TAGS` and the AC-14 attribute test together) and `openurl.ts` (`linkTarget` is **the** link policy, plus `setOpener` / `openExternal` / `UrlOpener`). Under UI components add `NotesView`, and the `--font-mono` token under design tokens.
- Possible convention: when an ADR amends an earlier one, the same change adds "amended by" to the earlier ADR's status line. Today this is only implicit in 0007, 0013 and 0017.
