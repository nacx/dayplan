# Handoff: link-ui

## Source
GitHub issue #33, "Improvements to issue linking" (area: dependencies):

> Linking issues can only be triggered from the keyboard now. I want to be able to trigger that also by clicking in the UI.
> Also, the icons that show the links on each task are not very visible. I'd like the blocked icon to be something around a red color, and the dependent icon to also be colored so they're easier to notice.

## Context
- Links (hard `blocks`, soft `depends_on`) came from the dependencies feature (#12, PR #27). It also added the shared anchored Popover component; the click entry point should reuse that link popover/flow rather than add a new one. Read `.factory/features/dependencies/` (design, settled) for how the keyboard flow works today.
- "Issue" in the source means "task".
- Tenets: one click from where the user is looking, in place, no modals, minimal chrome. The click affordance must not add permanent clutter to every row (e.g. reveal on hover/expanded row, or from the link glyph itself).
- Colors: use tokens from `ui/src/styles/tokens.css`, adding semantic tokens (e.g. blocked/red, depends/another hue) with light and dark values; keep contrast readable and don't rely on color alone.
- **Visual-options rule (project.md, Quality bars):** this feature changes how the UI looks. In design, give the user 3 distinct visual options in one interactive HTML prototype (`design-options.html` in this folder, published as a private Artifact, never committed) covering both the click entry point and the glyph colors; the user picks one before the design gate.
- Overlaps: many in-flight features touch `TaskRow.svelte` (priority-marker #32 adds/changes row glyphs, priority-filter #30, scheduling #9, reminders #34). Keep the glyph palette coherent with priority-marker's colors (avoid red meaning both "high priority" and "blocked" without distinction). Check ADR numbers across sibling branches before adding one.
- Likely UI-only (no API change), so probably sized small.

## First step
Run the spec phase.
