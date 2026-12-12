# Handoff: shortcut-help

Source: GitHub issue #57 (https://github.com/nacx/dayplan/issues/57), "Hide the keyboard shortcuts".
Labels: area: list, area: calendar, area: dependencies.

> Hide the keyboard shortcuts by default, and provide an icon, like a `?` help icon that can be clicked to reveal the shortcuts, in a nicely aligned presentation.

Mode: lean (requested with `--lean`).

Context so far: the footer key hints render through `Hints` (`ui/src/lib/components/Hints.svelte`, `items: Hint[]`), fed by the views' `HINTS` (static in TaskList, `$derived` in CalendarGrid). This is a UI-visible change, so the design gate needs 3 visual options in an interactive HTML prototype (project.md quality bars). Nothing else agreed with the user yet.

First step: Run the spec phase.
