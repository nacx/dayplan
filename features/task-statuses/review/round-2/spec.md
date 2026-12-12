## Reviewer: spec compliance (SPEC)
## Scope checked
I traced every AC and the edge cases from spec.md through the code in `ca09ddf..HEAD`. I compared the result against settled.md and implementation-notes.md. I read the Go domain, core, adapter and store, the UI store, actions, TaskRow, StatusMenu and status.ts, and grepped the UI for other uses of `Phase.*`. I did not re-run the checks. checks.md shows lint, test and check at exit 0. In `make test-e2e`, one `@perf` timing spec failed, then passed 3/3 alone. task-statuses.spec.ts passed 13/13.

| AC | verdict | evidence |
|----|---------|----------|
| AC-1 | met | `server.go` SetPhase → `planner.go` SetPhase → `task.go` WithPhase changes only phase, completion fields and UpdatedAt |
| AC-2 | met | `task.go` WithPhase: Done delegates to Complete (sets the completion time); any other phase clears CompletedAt |
| AC-3 | met | `planner.go` SetPhase passes `applies = t.Phase != cmd.Phase`, so the shared `setPhase` helper returns the current revision with no apply, event or undo step. The UI's `actions.setPhase` and the store's `#expected` return NONE too. |
| AC-4 | met | `convert.go` `phaseFromProto` rejects UNSPECIFIED and unmapped values as ErrInvalid. `planner.go` `Phase.Valid()` check gives INVALID_ARGUMENT. An unknown task gives NOT_FOUND via `s.get`. |
| AC-5 | met | `setPhase` goes through `s.apply(..., true)`, so it is one undo step. Covered by `TestSetPhase` and the `task-statuses/undo_test.go` acceptance test. |
| AC-6 | met | `s.applied` publishes the change through WatchChanges. `Upserted` is returned in the response. |
| AC-7 | met | `planner.go:319-326`: Start applies when the phase is not DOING. Stop applies only when the phase is DOING. Complete and Uncomplete are unchanged. |
| AC-8 | met | Open-ness is `!Done()` everywhere: `task.go:88-110`, `links.go:137`, `tree.go`. The UI uses `isDone` and `Phase.DONE` (`links.ts:54`, `order.ts:318`, `tree.ts`). No `== TODO` checks remain. |
| AC-9 | met | The waiting phases don't touch `Blocked()`. The UI `aria-checked` for waiting is "mixed", and the blocked glyph is a separate element. |
| AC-10 | met | The `tree.go` cascade works on `Done()` transitions, so it applies to any route. Covered by the `TestTreeComplete` cases. |
| AC-11 | met | `store.go:276` read bound raised to `PhaseFollowUp`. `TestPhaseRoundTrip` and `TestLoadRejectsUnknownPhase` cover it. |
| AC-12 | met | `TaskList.openStatus` (Shift+S); StatusMenu keys 1–6 call `onchoose`; the host applies the status before unmounting; focus goes back to `restore` |
| AC-13 | met | `StatusMenu.svelte:keydown`: ↓/↑ move, Enter chooses, Esc goes to Popover. The menu starts on the current item. |
| AC-14 | met | `TaskRow` `oncontextmenu` and the `.tag.waiting` button call `onstatus`. `statusAt` selects the row first. A plain click still runs `ontoggle`; Ctrl+click is treated as the right-click. |
| AC-15 | met | `actions.ts` `statusOf` reads a waiting task as "open". Space → doing, `s` → doing, `x` → done, `x` again → To do (`store.uncomplete`). |
| AC-16 | met | Each setPhase is its own undo step (`#merges` untouched). |
| AC-17 | met | `aria-description={status.name}` and the tooltip carry the full name. The check keeps the name "Done", which settled.md amended. The tags Feedback, Review and Follow-up differ. |
| AC-18 | met | CalendarGrid `openStatus`, DayCell `onstatus` and the Shift+S + 5 e2e |
| AC-19 | met | The store's optimistic `#expected` for setPhase uses the existing rollback path |
| AC-20 | met | `⇧S status` hint in TaskList and CalendarGrid |
| AC-21 | met | `case "S"` requires `e.shiftKey` and a selected task. The window key handler ignores text fields, as it does for the other keys. |

Edge cases: all are covered. The picker closes when its task disappears (the `$effect.pre` close effects, `statusTask` derived from the selection). A done task can be changed in the picker. Choosing the current status only closes the menu.

Non-goals: none implemented. I found no `/` filter matching on status, no restore of waiting or subtask statuses, no blocked treatment of waiting tasks, and no change to sorting or counts.

Deviations in implementation-notes.md: none of them change user-visible behavior without a settled decision.
- The To do tooltip wording is covered by settled.md `[build]`.
- The aria-description change is covered by settled.md `[design]`.
- The r1 fix that blocks undo/redo while the picker is open does not conflict with the spec. AC-16 only exercises undo after the picker closes.

## Findings
### SPEC-1 [minor] Picker handles Home and End, which the spec doesn't mention
- Where: /Users/nacx/src/git-worktrees/dayplan-task-statuses/ui/src/lib/components/StatusMenu.svelte:keydown (Home/End branches)
- Rule: spec "Choosing" lists 1–6, ↑/↓ with Enter, click, and Esc. Scope creep rule.
- Evidence: `e.key === "Home"` and `"End"` jump to the first and last item. No AC or behavior line asks for this. It is invisible and harmless, and it matches standard menu behavior.
- Fix: Keep it, or remove it for strict scope. It does no harm, so I'd keep it. Mention it in the final report.

## Learnings candidates
- none
