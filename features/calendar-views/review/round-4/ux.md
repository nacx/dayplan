## Reviewer: UX
## Scope checked
Diff a0a5b8f..HEAD: CalendarGrid.svelte and ScrollRegion.svelte (sticky weekday row, scroll-padding-top), plus the e2e changes. I read the diff and the surrounding CSS. I did not run the app, because the diff changes no CLI or API and the checks file shows make lint, test, build and test-e2e all exit 0.
## Findings
### UX-1 [minor] The weekday row height is a hard-coded 17px that must match its content
- Where: ui/src/lib/components/CalendarGrid.svelte:580 (`--sticky-top="17px"`) and :655-660 (`height: var(--sticky-top)`)
- Rule: AC-29 (a row scrolled into view stops below the sticky header); general UX robustness
- Evidence: 17px is presumably 11px text at normal line-height (about 13px) plus `--space-1` padding (4px). That is now a fixed height with `box-sizing: border-box`. If the system font or line-height differs, or the uppercase 11px text renders taller than 13px, the label is clipped by the fixed height. If the text is shorter, the row and the scroll padding still agree, since both read the same value, so nothing breaks. I could not confirm the clipping case without running with a different font, so this stays minor.
- Fix: Optional. Set `line-height` explicitly on `.weekday` (for example 13px), so the 17px is derived rather than assumed. Alternatively, measure the weekday row and set `--sticky-top` from its height.
## Learnings candidates
- none
