## Reviewer: architecture
## Scope checked
Round-2 diff 38ea198..HEAD (b7ca2f4), which holds the round-1 fixes FX-1 to FX-4: the harness helpers, the shared hints and key-cap style, the `reachable` count in the command bar, and AC-28 traceability. I checked it against architecture.md, conventions.md, abstractions.md, settled.md and the implementation-notes "[fix round 1]" entries. Tools run: `git diff`, a grep for leftover `kbd` and `.hints` copies, a grep for duplicate move/sameDay helpers, and a compile of the `reachable = matches` prop fallback with Svelte 5.59.2. I did not re-run make; the round-2 checks file shows lint, test, build and e2e all exiting 0.

## Findings
No findings.

Notes from the verification:
- **ARCH-1 (round 1) is resolved.** `harness.SameDay` and `harness.Move` were added at the end of `/Users/nacx/src/git-worktrees/dayplan-calendar-views/test/acceptance/harness/helpers.go:305-326`, as conventions.md:83 requires. Both copies of `sameDay` are gone. drag-reorder keeps `moveReq`/`move` (`test/acceptance/drag-reorder/helpers_test.go:73`). That is not a duplicate: it carries the move session and the raw error path, and conventions.md:83 lists it as feature-specific.
- **The Hints piece is placed sensibly.** `/Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/components/Hints.svelte` is a presentational component. It exports its `Hint` type from `<script module>`, and TaskList and CalendarGrid each pass their own list. No component reaches into another's internals.
- **The global key-cap style is acceptable.** The global `kbd` rule in `/Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/styles/tokens.css:128-143` sits next to the existing `html, body` base rules, and it uses only tokens. LinkPopover's scoped override has higher specificity than the global rule, so its look is unchanged. No component copies of the rule remain.
- **The `reachable` default stays reactive.** `reachable = matches` in `ui/src/lib/components/CommandBar.svelte:29` compiles to `$.prop(..., 19, () => $$props.matches)`. Flag 19 includes both the lazy and the runes flags, so in Svelte 5.59.2 the fallback is a derived value. TaskList, which doesn't pass `reachable`, therefore follows `matches` as it changes, so it is not stuck at its first value. The prop keeps the CommandBar contract backward compatible.
- **No dependency direction changed.** No ADR is affected, and nothing in settled.md is contradicted.

## Learnings candidates
- conventions.md:48 says "Component-scoped `<style>`", but tokens.css now holds shared base element styles (`html`/`body`, and now `kbd`). Suggest recording that base element styles shared across components go in `ui/src/styles/tokens.css`, using tokens only, and that components keep only overrides.
- abstractions.md:63 and conventions.md:83 don't list the new harness helpers `SameDay` and `Move(t, c, client, id, day, after, before)`. abstractions.md also lacks a row for `ui/src/lib/components/Hints.svelte` (the shared key-hint footer, `items: Hint[]`). Both are stale until the learn step.
