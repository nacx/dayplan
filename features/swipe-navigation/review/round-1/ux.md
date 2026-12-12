## Reviewer: UX
## Scope checked
I read the spec, `settled.md`, `swipe.ts`, `pager.svelte.ts`, `PageTrack.svelte`, and the `App.svelte` and `view.svelte.ts` diffs. I checked reduced motion against `ui/src/styles/tokens.css:111-114`, where `--motion` and `--motion-fast` are 0 under `prefers-reduced-motion`, and `pager.go`/`follow`/`settle` honour that. I did not run the app or any tests, and the real-trackpad check stays a human step per the spec's rollout section.
## Findings
No findings. Behaviours checked against the spec and the existing product:
- **Same code path as the keys:** ←/→ and the ‹ › buttons now go through `pager.go`, which calls `view.step`. A swipe, a key press and a button click therefore share one destination and one set of side effects (AC-14, AC-17). The button `title` and `aria-label` text is unchanged.
- **Reduced motion:** nothing follows or slides. The page changes instantly once the threshold is crossed (AC-15).
- **Editing:** a committed swipe blurs the focused text field, which matches what a click on ‹ › does natively. Swipes are ignored over a focused field, over a dialog and during a drag.
- **Axis lock:** a horizontal start calls `preventDefault` before the axis locks, so the list doesn't scroll sideways (AC-10). A vertical gesture is left alone (AC-9).
- **Peek pane:** it is `inert` and `aria-hidden`, so keyboard focus and screen readers never reach the neighbouring page.
- **Springing back:** a swipe released below the threshold settles back over `--motion-fast`.
## Learnings candidates
- none
