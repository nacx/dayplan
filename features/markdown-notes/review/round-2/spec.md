## Reviewer: spec compliance
## Scope checked
I read the spec, settled.md and implementation-notes.md. I reviewed the round-2 delta (cc73643, which touches NotesView.svelte, NotesView.test.ts, the e2e fixtures and specs, and ADR 0001) against the full AC list. I did not re-run the suites. I relied on the round-2 checks.md instead: lint, unit, build and check are clean, and e2e is 166/167. The one failure is `reorder-perf`, which is load-induced, outside this feature, and was already rejected in round 1. I confirmed that e2e `markdown-notes.spec.ts` carries a test for every AC from AC-1 to AC-20, and that the 10k and 100k perf guard is in `markdown-notes-perf.spec.ts`.

| AC | verdict | evidence |
|---|---|---|
| AC-1 to AC-7 | met | Covered by e2e and TaskRow/NotesView unit tests that pass; edit/render/Esc behaviour matches the settled design decisions (settled.md lines 2, 7). |
| AC-8, AC-9 | met | `NotesView.svelte` click and auxclick handlers go through `openExternal` and `linkTarget`. The round-2 `contextmenu` handler (`NotesView.svelte` ~107-111) also keeps WebKit's "Open Link" from navigating the app window. |
| AC-10 | met | GFM-only autolinks (settled.md line 11). |
| AC-11 | met | `tickNotes` and `toggleTask`; undo covered by e2e. |
| AC-12, AC-13, AC-14 | met | markdown.test.ts pins the element and attribute set; e2e covers both ACs. |
| AC-15 | met | e2e covers week and month views, including link handling. |
| AC-16 | met | Render attachment re-runs on `notes` change. |
| AC-17, AC-18, AC-19 | met | e2e covers each. |
| AC-20 | met | Perf e2e guard; `content-visibility` fix recorded in settled.md line 12. |

## Findings
### SPEC-1 [minor] Space on a focused link is now a no-op, and the spec doesn't say so
- Where: `ui/src/lib/components/NotesView.svelte` keydown (~124-131)
- Rule: Scope creep check. The spec does not define keyboard behaviour for links.
- Evidence: Space on a focused link is now `preventDefault`ed and `stopPropagation`ed. A link activates only on Enter, and Space neither scrolls nor opens it. This is small, defensive and arguably the platform norm. It does not contradict any AC or non-goal.
- Fix: None required. If you want it on record, add it to settled.md.

### SPEC-2 [minor] The `contextmenu` suppression on links is not in the spec
- Where: `ui/src/lib/components/NotesView.svelte` ~107-111
- Rule: Scope creep check, tied to Goal "app window never navigates" and AC-8.
- Evidence: The native context menu is suppressed over links only, so the "Open Link" item cannot navigate the app window. It protects the spec goal, and text elsewhere keeps the menu, so copying still works. This is consistent with the spec and not user-visible beyond the missing menu on links.
- Fix: None required.

Every AC is met. No non-goal was implemented. No deviation in implementation-notes.md changes user-visible behaviour without a settled decision. That includes the round-1 fix notes, the whitespace and blank-Esc handling (settled), the mono field font and the fade.

## Learnings candidates
- none
