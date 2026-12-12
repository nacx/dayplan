# Handoff: task-statuses

## Source
GitHub issue #35, "Add more status values for each task":

> Add more statuses for each task. Right now we show tasks that are "In Progress", but I'd like to also have some tasks that are "waiting for feedback", "need follow-up", "waiting for review", etc. there are a variety of reasons where tasks can have a status that is not Blocked, but it is something that depends on external factors, so I want to be able to set those statuses for the tasks.

## Context
- Today's "In Progress" is the task **phase** (todo / doing / done) from priority-phase (#10, PR #26), cycled with a single key. Read `.factory/features/priority-phase/` for how phase is modelled (proto enum, domain, glyph, key cycling). Decide with the user whether the new statuses extend the phase enum or are a separate "waiting" state/reason, and whether the list is fixed or user-defined (fixed values are simpler and fit the tenets; free text overlaps with #28).
- **Overlap with #28** ("Mark a task as blocked with a reason, without linking another task", still open, not started): both describe a task held up by something external. The spec should settle the boundary (e.g. #35 = named waiting statuses, #28 = hard block with a free-text reason), or whether one subsumes the other. Ask the user.
- Interaction with blocked (derived from `blocks` links, #12): a waiting status is not blocked; keep the glyphs distinct.
- In-flight siblings touching the same row glyphs and colors: link-ui #33 (colored link glyphs), priority-marker #32. Keep the palette coherent.
- Likely an API change (proto enum values or a new field: add values, never renumber; `buf breaking` must pass) plus a migration if storage changes. Check migration and ADR numbers across sibling branches.
- Tenets: setting a status must be one key or one click, in place; minimal chrome (a small glyph or label, details on demand); the `/` filter should probably match statuses.
- **Visual-options rule (project.md, Quality bars):** the feature changes how rows look. In design, give the user 3 distinct visual options in one interactive HTML prototype (`design-options.html` in this folder, published as a private Artifact, never committed); the user picks one before the design gate.

## First step
Run the spec phase.
