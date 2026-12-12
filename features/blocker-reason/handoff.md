# Handoff: blocker-reason

## Source
GitHub issue #28, "Mark a task as blocked with a reason, without linking another task":

> Mark a task as blocked by something outside the app, such as waiting on a person, a review or an outside event, with a short note on what it's waiting for. No link to another task is needed.
>
> Today a task can only be blocked by another task, through a `blocks` link (#12, PR #27). When the blocker isn't a task, the only workaround is to create a placeholder task just to link to it.
>
> ## Scope
> - **Set a blocker in place:** from the link popover (`l`) or a key of its own, type a one-line reason and press Enter. No dialog, no separate editor. Decide in the spec whether this is a third choice in the link popover next to Blocked by and Depends on, or its own key.
> - **Clear it** the same way, or by deleting the text. Setting, editing and clearing are optimistic and undoable, with no confirmation.
> - **Blocked state:** a task is blocked if it has a blocker reason, or if any of its `blocks` predecessors is unfinished. It shows the same quiet blocked glyph either way. Hovering or focusing the glyph shows the reason.
> - **Expanded row:** the reason appears at the top of the links section, editable in place.
> - **Not locked:** like task-blocked tasks, a task with a blocker can still be edited, completed and moved. Completing it doesn't clear the reason automatically; decide in the spec whether reopening should show it again.
> - **Core and API:** the reason is a field on the task, owned by the core. Expose it through an intent RPC such as `SetBlocker` (ADR 0011), and include it in the derived `blocked` state that `Task` already carries.
> - **Storage:** a nullable column added in a new migration.
>
> ## Related
> - #12 / PR #27 added task links, the derived `blocked` state, the blocked glyph and the anchored `Popover` component. Build on those.
> - #19 (standup report): a "blockers" section should list these reasons.
>
> ## Rules
> Tenets 1, 3, 5 and 7, and ADRs 0011 and 0018.
>

## Context
- Main already has everything this builds on (base 2e319c1):
  - dependencies (#12, PR #27): `blocks`/`depends_on` links, the derived `blocked` state, the blocked glyph, the anchored `Popover`.
  - link-ui (#33, PR #44): the link popover now opens by clicking the link glyph, and link glyphs are colored (blocked is red-ish). A blocker reason should reuse that glyph and color, and the click entry point. Read `.factory/features/link-ui/` (settled, design).
  - task-statuses (#35, PR #43): waiting statuses (Waiting for feedback, Waiting for review, Needs follow-up) as phase values with a Shift+S picker. **Settled boundary (task-statuses settled.md):** #35 = named waiting statuses, not blocked, no free text; #28 = external *hard* block with a free-text reason; distinct glyphs. Keep that line; the spec should confirm how a blocker reason coexists with a waiting status.
  - priority-marker (#41), reminders (#42): more row glyphs; keep the row uncluttered.
- Issue says "ADRs 0011 and 0018": re-check the current highest ADR and migration numbers on main before adding any.
- **Visual-options rule (project.md, Quality bars):** this changes how rows/popover look. In design, give the user 3 distinct visual options in one interactive HTML prototype (`design-options.html` in this folder, published as a private Artifact, never committed); the user picks one before the design gate.

## First step
Feature done. Next: ask whether to open a PR (/factory:feature blocker-reason pr).
