# Handoff: priority-filter

## Source: GitHub issue #30 (https://github.com/nacx/dayplan/issues/30), verbatim

### Filtering: allow filtering tasks by priority

We need to allow filtering tasks by priority. This could be triggered from the search box or with a priority dropdown somewhere, etc. There are several ways in which this could be done.

## Issue metadata
- Type Feature, labels `area: list` and `area: prioritization`.

## What already exists (base 0253546)
- A command bar / `/` filter exists (`ui/src/lib/components/CommandBar.svelte`): typing filters the current view in place, client-side (tenet 10), and it applies in list, week and month views (#29). The natural fit is a priority term in that same filter (e.g. a token like `!high` or `p:high`) plus a one-key shortcut, rather than a new dropdown. Present the trade-offs and let the user decide in the spec.
- Priority exists since #26 (`p` / Shift+P, a clickable dot). Decide: single priority vs. "this priority and above", how no-priority tasks are treated, interaction with "show completed", subtasks (a matching subtask with a non-matching parent), and carried-over tasks.
- Filtering stays a UI projection of loaded tasks (no API change) unless the spec finds a reason; reads are paginated with prefetch (ADR 0011), so consider what the filter means for days not loaded yet.

## Closely related: priority-marker (#32), in spec now
- Its optional part is a per-priority counter, and the spec there may make it clickable to filter by priority. That overlaps directly with this feature. Read `.factory/features/priority-marker/spec.md` before writing this spec, and agree one model with the user: either the counter is the filter control (and one feature owns it), or they stay separate. Don't build two priority filters.

## Visual design rule (user, 2026-12-05)
If the filter changes what the UI shows (a token chip in the command bar, a filter indicator, a dropdown, the counter as control), the design phase must give the user **3 visual design options in one interactive HTML prototype** (`design-options.html` in the feature folder, published as a private Artifact) and let them choose before the design gate. See `.factory/project.md` → Quality bars.

## Parallel work
- TaskRow and the header are busy (subtasks #8, markdown-notes #17, notes-icon-opens #31, priority-marker #32, scheduling #9, reminders #34). Keep this to the filter logic and its control.

## User constraints (from earlier sessions)
- Tenets in docs/tenets.md: find anything instantly (tenet 10), minimum clicks with keyboard parity, one screen, no waiting, minimal chrome.
- macOS only. Verify by launching the real installed app before saying done.
- e2e tests in test/e2e for the key flows; acceptance tests only if the API changes; `make check` must pass before finishing.
- The PR description should say `Closes #30`.

## First step
Done. PR #46 open (head 7c1e235, rebased on main b37e0e8).
