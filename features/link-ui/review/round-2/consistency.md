## Reviewer: consistency & duplication (CONS)
## Scope checked
Round 2 diff 98ca091..HEAD: only two e2e test additions (link-click.spec.ts, notes-glyph.spec.ts). I grepped test/e2e for existing helpers (listRows, cellRows, selectTitled, linkGlyph, glyph, fill("")) and compared the changes against the e2e conventions in conventions.md lines 103-104.
## Findings
No findings.
- The new tests reuse the existing `calendar.ts` helpers (`listRows`, `cellRows`) and the spec-local `linkGlyph`, `selectTitled` and `glyph`. They don't define new helpers.
- They follow the convention for rows in title edit: locate by role and position, not `filter({ hasText })`.
- Both tests carry the one-line `// AC-n` comment and use the `noErrors` fixture.
- The only repeated code is the short "clear the title, then click the glyph of the row at index 1" flow. It appears once per spec, in two different views and two different glyph helpers, so it is not a near-copy worth extracting.
## Learnings candidates
- none
