## Reviewer: UI
## Scope checked
I reviewed the diff 9d448a8..HEAD for ui/src/lib/components/TaskList.svelte and ui/src/lib/swipe.ts. I read the diff, the `.peek` and `.empty` CSS, and `dayName` in view.svelte.ts. I did not run the app, so this is a code read only. I checked component reuse, design tokens, layout, and visual states.
## Findings
No findings.
- **Reuse:** the new `empty` snippet replaces the inline message and is shared by the live page and the peek page. It adds no new component, and `nameOfDay` is the existing `dayName` helper from view.svelte.ts.
- **Design tokens:** `.empty` still uses `var(--space-4)` and `var(--text-muted)`, with no hard-coded values.
- **Visual states:** the peek page now shows the same empty message as the live page, so the slide-in matches the settled page. The existing `.peek` rule (`min-height: 0; overflow: hidden`) bounds the message's height, so it can't overflow.
- **`swipe.ts`:** this is gesture logic, not UI. There is nothing to flag at the UI level.
## Learnings candidates
- none
