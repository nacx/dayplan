## Reviewer: spec compliance (SPEC)
## Scope checked
I read spec.md, settled.md and implementation-notes.md. I traced the code in swipe.ts, pager.svelte.ts, App.svelte, view.svelte.ts and dnd.ts. I skimmed the swipe.spec.ts titles and checks.md. I did not re-run the checks; checks.md shows them green (157 e2e passed). I did not review the visual feedback beyond what the spec requires, because that was a design choice (option A, settled).

| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | App.svelte attaches `swipeable` on `<main>`. swipe.ts:169-176 calls `pager.go(dir)`, which calls `view.step` (pager.svelte.ts:95). `step` is the same code path as →. |
| AC-2 | met | Same path, dir = -1 (swipe.ts:107). |
| AC-3 | met | `neighbour` gives ±7 days in the week view (view.svelte.ts:190-193). |
| AC-4 | met | `neighbour` uses `addMonths(focused, dir)`, which clamps. `step` goes through `focusDay`, the same as the keys. |
| AC-5 | met | `commit.dir` is the sign of Σdx (swipe.ts:107). Positive means next, and WebKit's deltaX already follows the system direction. |
| AC-6 | met | After a commit the phase is "committed", so the rest of the gesture returns `consumed` until a pause above 30 ms (swipe.ts:93-94, 106). |
| AC-7 | met differently, covered by settled.md | A new gesture starts after a 30 ms pause in wheel events, not on rising deltas (swipe.ts:87). The settled `[design]` entry covers this and replaces the AC-7 wording. `go` runs `#rest()` first, so a running slide ends at once (pager.svelte.ts:94). |
| AC-8 | met | Below the threshold the result is "track". The idle timer calls `settle()`, which slides back (swipe.ts:143-146, pager.svelte.ts:107-113). |
| AC-9 | met | Axis lock at gesture start. The vertical phase returns "scroll" and the event is not prevented (swipe.ts:93, 102-103). |
| AC-10 | met | A horizontal "pending" event is prevented (swipe.ts:161). Events after the lock are prevented too. |
| AC-11 | met | `watchDrags` sets `dragging`, and `ignored()` skips the event (swipe.ts:148-155, dnd.ts:241-247). The drag start is reported at the native dragstart, a minor deviation already in settled.md. |
| AC-12 | met | The event is ignored when the target is a text field and is `document.activeElement` (swipe.ts:153). An unfocused field does not block the swipe. The blur on commit (swipe.ts:174-175) matches a ‹ › click. |
| AC-13 | met | `closest('[role="dialog"]')` (swipe.ts:152). Popover.svelte:89 has `role="dialog"`. |
| AC-14 | met | The same `view.step` and `focusDay` path as the keys. |
| AC-15 | met | `follow` does nothing when `--motion` is 0 (pager.svelte.ts:80). `go` only steps, with no peek or animation (pager.svelte.ts:98). |
| AC-16 | met | The destination is the same prefetched page as for the keys. The peek and the live page both render from the store. |
| AC-17 | met | App.svelte routes ←/→ and ‹ › through `pager.go`, the same function a committed swipe calls. Reduced motion steps instantly. |

Edge cases:
- **Magic Mouse and Shift+wheel:** both arrive as wheel events and are handled the same way. Shift+wheel stays a human check, as settled.md records.
- **Diagonal gestures:** the axis is decided at the start (swipe.ts:98-103). A tie locks vertical.
- **Swipe during a running transition:** `go()` and `follow()` call `#rest()`, so the running slide finishes at once.
- **Swipe while editing with the pointer elsewhere:** the field is blurred on commit.
- **WKWebView back/forward swipe:** I found no `allowsBackForward` setting in the repo, and Wails does not enable it by default. Wheel events are also prevented on `<main>`.
- **Error states:** none, as the spec says.

Non-goals: none implemented. There is no setting, no view-switch gesture and no multi-page skimming.

## Findings
### SPEC-1 [minor] Page-change peek is deferred by a frame (settled, noted only)
- Where: ui/src/lib/pager.svelte.ts:79-85, 138-147
- Rule: spec Feedback ("within one frame") and AC-8
- Evidence: the page offset is set at once, so there is movement within the first frame. The neighbouring page mounts one frame later. Implementation-notes lists this as a deviation, and settled.md approves it (user, slice 5), so I am not raising it again.
- Fix: none needed.

### SPEC-2 [minor] Reveal change is outside the spec but approved
- Where: ui/src/lib/reveal.svelte.ts, TaskList.svelte
- Rule: scope creep check
- Evidence: the first-rows cap now re-arms on every page change. This is user-visible, but settled.md records "keep it — user".
- Fix: none.

No blocking or major findings.

## Learnings candidates
- none
