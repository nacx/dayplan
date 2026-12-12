## Reviewer: spec
## Scope checked
Read the spec, `settled.md`, `implementation-notes.md` and `checks.md`. Spot-checked the key table in `ui/src/App.svelte:93-115`, the e2e spec lists (`calendar-views`, `calendar-drag`, `calendar-perf`) and the Go tests `TestMoveTaskCarriesSubtasks` and `TestMoveTaskSameDayKeepsSubtasks`. I traced the AC-to-test mapping rather than re-running anything. `checks.md` reports lint, test, build, breaking and 116 e2e tests all green at HEAD.

| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `App.svelte:110-112` (`L`/`w`/`m`); e2e `calendar-views.spec.ts:71`, `:104` |
| AC-2 | met | `ViewTabs` role=tab; e2e `:159`, `:178` |
| AC-3 | met | `ViewState.focusDay` keeps the focused day; e2e `:208`, `:225` |
| AC-4 | met | `isTextField` guard at `App.svelte:98`; e2e `:244` |
| AC-5 | met | `loadPrefChoice` (slice 2/3); e2e `:270` |
| AC-6 | met | `calendar-perf.spec.ts:102` (`@perf`, 34 ms measured); Reveal and trimmed compact rows |
| AC-7 | met | e2e `:295`, `:314` |
| AC-8 | met | `echoes()` twin logic; e2e `:327` (wording amended, settled #17) |
| AC-9 | met | e2e `:357` |
| AC-10 | met | `capRows`, `MONTH_CAP=4`, `.more`; e2e `:382` |
| AC-11 | met | e2e `:417`, `:454` |
| AC-12 | met | `coverRange` prefetch; e2e `:482` |
| AC-13 | met | e2e `:515` |
| AC-14 | met | `rowStep`/`dayStep`; e2e `:531` (wording amended, settled #17) |
| AC-15 | met | `rowActions` shared; e2e `:589` |
| AC-16 | met | `NewTaskLine` and `.space`; e2e `:630` |
| AC-17 | met | `planCellDrop`; `calendar-drag.spec.ts:93` |
| AC-18 | met | `planAppend`; `calendar-drag.spec.ts:118` |
| AC-19 | met | `calendar-drag.spec.ts:140` |
| AC-20 | met | `calendar-drag.spec.ts:161` |
| AC-21 | met | `calendar-drag.spec.ts:188` |
| AC-22 | met | `canDrop` in `dnd.ts`; `calendar-drag.spec.ts:221` |
| AC-23 | met | `calendar-drag.spec.ts:252` |
| AC-24 (API) | met | `Service.MoveTask` carries descendants; `planner_test.go:815` |
| AC-25 | met | `calendar-drag.spec.ts:282` |
| AC-26 | met | e2e `:678` |
| AC-27 | met | e2e `:724` |
| AC-28 | partially met, accepted | Pure `fittedSize`/`placed` and `WindowFit` in `windowfit.ts`, with unit tests. There is no e2e check, which matches the spec's "quiet no-op" edge case. A 6-week busy month on a 994 pt work area scrolls. `settled.md:22` accepts this, so it is not raised again. |

Non-goals: none implemented. There is no dedicated move-day shortcut, no postpone counting, no infinite scroll and no year view.

## Findings
### SPEC-1 [minor] List no longer focuses the command bar on every mount for an empty day
- Where: `TaskList.svelte` (module-level `shown` flag), implementation-notes slice 4, line 35
- Rule: spec "list (today's single-day list, unchanged)"; `settled.md` has no entry for this change.
- Evidence: Focusing the bar on an empty day now happens only on the list's first mount in the page. The reason given is that the old behaviour stole focus after Shift+L, so the app's ←/→ were typed as text. Launch behaviour is unchanged. After a view switch back to the list on an empty day, the bar is no longer auto-focused. This is user-visible, small and not settled.
- Fix: Record it in `settled.md` (or the spec), or confirm with the user. No code change is needed unless they object.

### SPEC-2 [minor] "Show less" text on an expanded week's "+N more" button
- Where: `DayCell.svelte`, implementation-notes slice 5, line 36
- Rule: spec "Month overflow" (collapse by click, Enter or Esc).
- Evidence: The spec doesn't define the expanded label. It is a small addition, and the design names only the collapsed text. Behaviour is consistent with the spec.
- Fix: None needed. Mention it in the final report.

## Learnings candidates
- None.
