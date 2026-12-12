- [spec] [project] When the user wants to rethink a feature's model (not just its look), a working prototype of 2–3 models in the spec phase settles it fast; the visual-options rule then still applies in design for the chosen model — evidence: blocker-reason, user asked "show me some design proposals" mid-interview and picked model A from the prototype.
- [design] [project] Brain wording: architecture.md 'One completion rule … (SetPhase to Done delegates to it)' describes the mechanism; reword to the invariant (single completion path: CompleteTask or the private Service.complete it wraps). abstractions: rule mirrors/predicates go in phase.ts, display data in status.ts (isWaiting is a stray precedent) — evidence: blocker-reason design critique ARCH-1/ARCH-2.
- [design] [project] conventions 'Enum request fields' should generalise to any set/update request field whose zero value means something (enum UNSPECIFIED, false, ""): optional + required — evidence: blocker-reason API critique API-1 (SetStatusNoteRequest.note omitted would silently clear).

## From build slice 0 (contracts)
- `buf lint` (and so a design critique that "ran buf lint on a scratch copy") does NOT compile
  protovalidate CEL expressions. They compile lazily at the first request, and a bad expression
  turns every request on that RPC into INVALID_ARGUMENT ("compilation error"). Any new CEL rule needs
  a request-level test through the validate interceptor. Escaping gotcha: CEL string literals take
  `\xHH` (exactly two hex digits) and `\uHHHH`, so RE2's `\x{85}` must not be written as a CEL
  escape. Use CEL `\u0085` (proto source `\\u0085`). Exemplar:
  `internal/adapter/connectapi/validate_test.go`.
- Appending an enum value can collide with an existing acceptance test that uses the next integer
  as "outside the enum" (task-statuses `errors_test.go` used `Phase(7)`). Designs that append enum
  values should list those literals (grep `Phase(N)` / `Priority(N)`) so the edit is planned and not
  a surprise acceptance-test change.
- golangci revive (default rule set, which includes unused-parameter) flags unused function parameters; not exercised here, I avoided it. An extraction that adds a parameter for a
  later slice (E1's `complete(..., note *string)`, always nil for now) has to use it in some
  harmless way, or name it `_`. Plans that stage a parameter ahead of its use should say which.

## From build slice 1 (blocked phase, reopen restore)
- When a design changes an existing rule (here "reopen goes to To do"), its "existing tests that
  change on purpose" list must cover the **acceptance** tests of earlier features too, not only e2e
  and unit tests: grep `test/acceptance/` for assertions of the old rule. Missed here:
  `task-statuses/statuses_test.go` TestAC7 ("UncompleteTask makes it To do … the waiting status is
  not restored", lines 168-189) and TestAC10 (cascade reopen to To do, lines 266-267), and
  `today-list/progress_test.go` TestInProgressCycle (doing → done → todo, line 45). Changing them
  is an acceptance-test edit, so the build has to stop for a deviation mid-slice.

- [slice 2] The conventions' "known gap" list (handler guards shadowed by protovalidate) gains
  `statusNoteFromProto`'s omitted-note guard (`connectapi/convert.go`). Acceptance AC-22 hits the
  validator's `required`, not the guard. Same deferred decision; reviewers shouldn't re-raise it.
- [slice 2] abstractions.md row `taskToProto / … / updateFromProto`: request mappers that keep
  `optional` presence (`setPhaseFromProto`: `req.Note != nil` → `*string`) belong with it. When a
  handler maps more than a phase, the request → command mapping goes in `convert.go` (`xFromProto`),
  not inline in `server.go`.

## From build slice 3 (UI model)
- A change of the reopen rule also changes `actions.test.ts`'s cycle test (Space from done):
  "existing tests that change on purpose" lists should grep unit tests for every key path that
  reopens (cycle, toggleDone), not only the store and subtask helpers.
- Unit-test helpers that hand-copy a mirror's rules (`subtasks.test.ts` `reopenNow`) silently keep
  the old rule when the mirror changes; once a mirror exists in `phase.ts`, test helpers that
  "predict as the store does" call it, while fakes that act as the core's oracle stay hand-written.
- The same rule change hit e2e specs of earlier features that reopen by a click or `x` after
  starting (complete.spec AC-17, show-completed AC-18), and their `toHaveText` row checks broke
  once the reopened row showed a status tag. A design that changes a transition greps `test/e2e`
  for every path through it (click-click-click, `x` after start), not only the feature's own spec.

## From build slice 4 (picker note line)
- A popover's "close commits a pending choice" rule fits in one place: wrap the `onclose` the
  component hands to Popover. Popover's window pointerdown capture runs before the press's
  click selects another row, so hosts that close popovers on selection change (`$effect.pre`) don't
  need their own commit path. Worth noting in abstractions next to the Popover entry.

## From build slice 5 (row note)
- A design that adds a second way into an existing row-anchored popover (here the note click
  → picker on its note line) should name the entry in the contracts: the row callback's flag and
  the popover prop. Slice 4's notes caught it; the design's TaskRow contract listed only `onnote`.
- Adding a button whose accessible name contains another control's word ("Note: Ana's review"
  vs the "Review" tag) breaks substring role locators; e2e locators for short tag names should
  use `exact: true` by default (fixtures/conventions).

## From build slice 6 (docs)
- The design's AC → component map promised tests that the slices didn't write (AC-12 "e2e:
  picker on a done task"). The docs slice should build the README from the actual `// AC-n:`
  comments and test names, not from the design map; worth a line in the docs-slice checklist.
- `git merge-tree --write-tree --name-only HEAD origin/main` lists the real conflicts without
  touching the tree; it's the cheap way to "record the expected doc conflicts" when the slice
  must not merge.
- [review] [project] Brain updates after blocker-reason: architecture.md "One completion rule" (SetPhase(Done) shares Service.complete with CompleteTask); abstractions.md WithPhase clears StatusNote/resets ReopenPhase and Reopen restores; STATUSES/StatusMenu seven statuses 1–7 + note line; server Task.blocked includes the Blocked phase while TaskStore.blocked(id) stays link-only (parity blocked(id) || isBlockedStatus(phase)); lib/phase.ts mirrors (completed/reopened/withPhase/withStatusNote) change together with the domain — evidence: review r1 ARCH learnings.
- [review] [project] When a change alters a transition's semantics, rewrite the Go core.Planner port doc comments alongside the proto docs; designs list both — evidence: review r1 ARCH-1 (deferred).
- [review] [project] Conventions gap: connectapi/validate_test.go tests proto constraints against the pinned protovalidate runtime, but conventions say "never adapter unit tests"; record a permitted exception or move such tests to acceptance — evidence: review r1 ARCH.
- [review] [global] When the server rejects characters an <input> keeps on paste (U+2028/U+2029/U+0085/\v/\f), the client intent normalises them before sending — evidence: review r1 PRAC-1 (deferred).
- [review] [global] Write invisible/ambiguous Unicode in test literals as escapes, never raw bytes — evidence: review r1 PRAC-2 (deferred).
- [post-PR] [project] e2e text selection must use `ControlOrMeta+a` (CI runs WebKit on Linux, where Meta+a doesn't select a field's contents); app-level Meta shortcuts (Meta+z, Meta+Backspace) are fine because the app handles them — evidence: blocker-reason PR #50 CI, 5 failures typed into the old note. Local macOS runs can't catch it.
