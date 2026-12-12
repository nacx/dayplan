## Reviewer: architecture
## Scope checked
I reviewed the round-1 fix diff `6adb42f..HEAD` (cc73643): 10 files. I read the full diffs of `docs/adr/0001-wails-as-shell.md`, `test/e2e/fixtures.ts`, `ui/src/lib/components/NotesView.svelte` and `NotesView.test.ts`. I grepped every e2e spec for leftover local copies of `setNotes`, `seedNotes`, `rendered`/`renderedNotes`, `notesField`, `disclosure` and inline `"UpdateTask"` seeding. I checked the ADR status style against 0007 and 0013, and checked everything against the round-1 verdict, settled.md, implementation-notes.md and the round-2 checks.md. I ran no build or test commands. checks.md records lint, test, build and check at exit 0, and the only e2e failure is the reorder-perf @perf test, already rejected in round 1.

**FX-1 (from my round-1 ARCH-1) is resolved.** ADR 0001's status line (`docs/adr/0001-wails-as-shell.md:3-4`) now reads "amended by [0023](0023-markdown-notes-and-external-links.md): the shell also opens URLs (Browser.OpenURL); runtime values are imported only by App.svelte". That matches the amendment style of 0007, 0013 and 0017, and agrees with ADR 0023 and the code.

The other fixes raise no architecture concerns:
- **FX-2 (shared e2e helpers):** `setNotes`, `seedNotes`, `renderedNotes`, `notesField` and `disclosure` now live once in `test/e2e/fixtures.ts:130-164`, which is the convention's place for shared helpers. No spec still defines its own copy. The only remaining `"UpdateTask"` string in a spec is `notes-glyph.spec.ts:48`, a request-counting list rather than seeding. `fixtures.ts` adds only a type import (`Locator`), so the layering of `fixtures.ts` and `calendar.ts` is unchanged.
- **FX-3 (links in rendered notes):** the change stays inside the presentational `NotesView` (`NotesView.svelte:107-111, 127-129, 157`). It adds no new dependency, prop or contract change. It reuses the existing `linkOf` helper and the `onopen` path, so the link policy still has the single entry point that ADR 0023 requires. The unit tests now cover the contextmenu and Space behaviour (`NotesView.test.ts:140-165`).

## Findings
None.

## Learnings candidates
- I add nothing new beyond round 1. The stale `.factory/architecture.md:27` runtime rule, the seams row for `UrlOpener`, the ADR "amended by" convention and the abstractions catalogue additions (`markdown.ts`, `openurl.ts`, `NotesView`, `--font-mono`) are still due in the learn phase.
- Add one item to that list: the e2e notes locators (`renderedNotes`, `notesField`, `disclosure`, all exact-name) and the `setNotes`/`seedNotes` helpers now exist in `test/e2e/fixtures.ts`. Record them in the abstractions catalogue's test-helpers section so later features reuse them.
