---
title: Filtering
description: Narrow the tasks you see by text, priority or status.
---

## Filter by text

Press <Kbd>/</Kbd>, anywhere outside a text field, or type <Kbd>/</Kbd> as the first character in
the bar. The bar turns into a filter (**Filter tasks**), and as you type, the list keeps only the
tasks whose title or notes contain what you typed. Case doesn't matter, and the match is
highlighted in each title.

<Shot name="filter" alt="The list filtered by the text 'the r', showing four matching tasks with the match highlighted" />

- A matching subtask shows under its task, with the task dimmed for context.
- The filter applies to every view, and stays when you switch views.
- <Kbd>↩</Kbd> or <Kbd>↓</Kbd> jumps to the first match.
- <Kbd>Esc</Kbd> clears the filter. <Kbd>⌫</Kbd> on an empty filter leaves filter mode.

The filter is plain text: there is no special syntax for statuses or dates.

## Filter by priority and status

Click the filter icon (the funnel after **N done** in the header) to show the filter strip; click
it again to hide it. The strip starts hidden. While a filter is on, the icon is highlighted and
shows how many values you picked, even with the strip hidden. The strip holds every filter, each
with its count:

<Shot name="filters" alt="The filter strip open under the header, with High priority and Blocked picked and the list showing the matching tasks" />

- **Priority.** The colored dots: high, medium, low and no priority. Press <Kbd>3</Kbd>,
  <Kbd>2</Kbd>, <Kbd>1</Kbd> or <Kbd>0</Kbd>, or click a dot.
- **Status.** The status glyphs: To do, In progress, Waiting for feedback, Waiting for review,
  Needs follow-up, Blocked and Done. Click one; hover it to see its name.

Each click or key adds that value, and a second one removes it, so you can pick several: High and
Medium, or Needs follow-up and Blocked. A task shows when it matches any value you picked in a
group, and every group you used. The filters apply in every view and combine with the text filter.

- **Blocked** also shows tasks waiting on an unfinished task they are linked to.
- **Done** shows completed tasks, even with completed tasks hidden.
- Each count says how many tasks that value matches, given what you picked in the other group.
- A task you change so that it no longer matches stays a moment, then hides.
- A task you add while filtering stays visible until you move to another day or change the
  filters. It doesn't take the filter's priority or status.

## Clear the filters

Click **Clear** at the end of the filter strip, or press <Kbd>Esc</Kbd> with no task selected: it
clears the text, priority and status filters.
