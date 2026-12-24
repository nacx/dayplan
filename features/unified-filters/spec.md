# Unified task filters (priority + status) on mac and Android
Source: free-text idea (handoff.md) · Size: medium · Format: lean

## Problem
On Android the only filter is "show completed" (the "N done" toggle). You can't narrow the day or
week to one priority, as you can on mac. Neither app can filter by status: you can't ask "what am I
blocked on?" or "what needs follow-up?" without scanning every row's glyph. The two apps also filter
in different ways (mac: header counters and digit keys; Android: one toggle), so the habits you
build on one app don't carry over to the other.

## Goals
- **Status filter on both apps**: show only the tasks in the chosen statuses: To do, In progress,
  Waiting for feedback, Waiting for review, Needs follow-up, Blocked or Done (Done added at the
  design gate).
- **Priority filter on Android**, with the same levels and rules as mac (high, medium, low, none).
- **One filter model** on both apps:
  - the same dimensions (priority, status, show completed);
  - the same matching rules, the same selection mode and the same counts;
  - the same behaviour for rows that stop matching and for tasks added while a filter is on.
- **mac stays fast**: the priority filter keeps its one-click, all-on-screen header control and its
  digit keys. The filters sit in a strip the header's filter icon shows (hidden at start; revised 2026-12-24 by the user); then every value is one click, with no menu.
- **Android consolidates** show completed, priority and status into one filter place, reachable
  from the day and week views. An active filter is always visible, and one action clears every
  filter.
- The exact controls, their placement and their look on each platform are chosen in design from
  several visual proposals per platform.

## Non-goals
- Persisting the priority or status filter across app restarts. Both stay in memory, as the mac
  filters do today. "Show completed" stays persisted, as it is today on both apps.
- A keyboard route for the status filter on mac. It is click-only. The digit keys keep filtering
  priority.
- A text filter or search on Android, and status or priority syntax in mac's `/` filter.
- Filtering inside the task detail (subtask lists), the Android month picker, notifications or the
  Dock badge.
- Saved filter presets, sorting or grouping by priority or status.
- Any API, core or data model change. Filtering stays a view of the tasks each app has loaded, as
  mac's filters are today.

## Behavior

**Dimensions.** A task is shown when it passes every active filter (AND across dimensions):
- **Priority:** high, medium, low, or none (no priority). These are mac's four levels today.
- **Status:** To do, In progress, Waiting for feedback, Waiting for review, Needs follow-up, Blocked,
  Done.
  - **Blocked** matches every task drawn as blocked: tasks whose status is Blocked, and tasks blocked
    by an unfinished prerequisite link, whatever their own status. So a To do task waiting on a
    prerequisite matches both To do and Blocked.
  - **Done** matches completed tasks. A done task matches no other status option.
- **Show completed:** unchanged as a control. When it is off, done rows are hidden, except during
  their grace period after completion, **unless the Done status is selected**: selecting Done shows
  the done rows that pass the other filters, whatever show completed is. When it is on, done rows
  show, dimmed, if they pass the filters. While a status filter without Done is active, done rows
  are hidden whatever show completed is, because they match none of the selected statuses.
- **mac text filter `/`:** unchanged, and ANDed with the other filters.

**Selection mode: multi-select** (chosen at the design gate), the same for priority and status, on
both apps:
- Choosing an option toggles it in or out of that dimension's selected set.
- A task matches the dimension when it matches any selected value (OR within a dimension).
- An empty set means the dimension is off.
- This changes mac's priority filter, where choosing a second level used to replace the first.

On mac, the digit keys `3`/`2`/`1`/`0` toggle high, medium, low and none in or out of the set.

**Counts.** Every priority and status option shows how many open tasks it would match in the current
view. Like mac's priority counter today, a dimension's counts ignore that dimension's own filter but
apply every other active filter: the `/` text, and the other dimension. For example, while Needs
follow-up is active, the priority counts say how many follow-ups are high, medium, low or none.
Counts are of open (not done) tasks, except Done's own count, which counts completed tasks. While
Done is selected, the priority counts include the done tasks it shows. A task can count under both
To do and Blocked (see Blocked above).

**Where filters apply.**
- mac: the day list, and every week and month cell, including the rows behind a month cell's
  "+N more".
- Android: the day list and the week agenda.
- Filters stay active across day, week and month navigation and view switches. They are kept in
  memory, and reset when the app restarts.

**Indication and clearing.**
- Whenever a priority or status filter is active, the view shows it without the user opening
  anything:
  - mac: the active options are highlighted in the strip, and the header's filter icon shows how many are on, strip open or not.
  - Android: a visible indicator in the day and week views.
- On mac, Esc on the rows with no row selected clears the `/` text, priority and status filters,
  which extends today's Esc. Show completed is not touched.
- On Android, one action clears both the priority and status filters.

**Rows that stop matching.** When a shown row's priority or status changes so that it no longer
matches the active filters (by `p`, a dot click, the status picker, Space, `s`, `x`, the Android
action sheet, a check tap or any other route), it stays visible with its new state for the same
grace period as a completed task on that platform (600 ms on mac, 2 s on Android), then hides. Several changes within the grace keep it
visible. Undo restores the old value, and the row shows again. This is mac's priority rule today,
extended to status and to Android.

**Adding while filtered.**
- A task added while any filter is active is created as on an unfiltered view: To do, with no
  priority. It never inherits the active priority or status.
- It stays visible in the filtered view until you move to another day or period, or change or clear
  a filter. Moving to another day means navigating to it on Android, or the day list on mac moving to
  another day.
- On mac this **replaces** today's rule from priority-filter, where a task added under a priority
  filter got that priority. That covers `n`, Enter, a click on the empty line, and the calendar cells.

**Subtasks.**
- On mac, the day list keeps the rule `/` and priority use today. A matching subtask shows under its
  parent. When the parent doesn't match, it shows as a dimmed context row with only its matching
  subtasks under it, even when it is collapsed. A matching parent shows with all its subtasks.
  "Matches" means it passes every active filter. Week and month cells show top-level tasks only.
- On Android, the day list and week agenda follow the same rule. A matching subtask shows under its
  parent, and a non-matching parent shows as a context row with only its matching subtasks.
- Counts are of top-level tasks only, as mac's priority counts are today.

**Empty result.** When nothing matches, the mac day list shows its existing "No matches." line, and
the week and month cells are simply empty. On Android, the day list and each week-agenda day show a
short "No matching tasks" line instead of the usual empty state.

**Other mac interactions** keep their current priority-filter behaviour, extended to the status
filter:
- Swipe previews show the same filtered rows.
- Opening a task from a reminder clears any filter that would hide it.
- When a filter hides the selected row, selection behaves as it does under `/`.
- Drag and drop and Alt+↑/↓ act on the day's full order.

**Android, opening a task from a reminder or a notification.** If the active filters would hide the
task, they are cleared, so the task shows.

**Docs.** `docs/design.md` (filters, key table, Android section) and the user docs
(`website/docs/mac/filtering.md`, the Android pages) describe the new filters, and drop the "new
tasks take the active priority" rule.

## Acceptance criteria
- **AC-1** mac: status filter shows only that status
  Given a day with tasks in To do, In progress, Needs follow-up and Blocked, When the user clicks
  the Needs follow-up option, Then the day list shows only the Needs follow-up tasks and that
  option is highlighted.
- **AC-2** mac: status filter clears
  Given the Needs follow-up filter is active, When the user chooses it again (single-select) or
  deselects it (multi-select), Then every task shows again.
- **AC-3** Blocked includes link-blocked tasks
  Given task A (To do) is blocked by unfinished task B, and task C has status Blocked, When the
  Blocked filter is active, Then A and C show and B doesn't (unless B is itself blocked), on mac and
  on Android.
- **AC-4** Priority and status combine
  Given tasks covering high and low priority in both To do and Needs follow-up, When the high and
  Needs follow-up filters are both active, Then only high-priority Needs follow-up tasks show, on mac
  and on Android.
- **AC-5** mac: status combines with `/`
  Given the Blocked filter is active, When the user types a `/` query, Then only Blocked tasks whose
  title or notes match the query show.
- **AC-6** mac: status filter applies in week and month
  Given the In progress filter is active, When the user switches to week and then to month, Then
  every cell shows only In progress tasks (including the rows behind "+N more"), and the filter is
  still active when they switch back to the day list.
- **AC-7** Counts per option
  Given a view with 2 open Blocked tasks (one high, one low), 1 open high To do task and 1 done high
  task, When no filter is active, Then the Blocked option shows 2, To do shows 1, and high shows 2.
  When Blocked is then made active, high shows 1 and low shows 1, and Blocked still shows 2. This
  holds on mac and on Android.
- **AC-8** A status filter without Done hides done rows
  Given show completed is on and a done task exists, When a status filter without Done is active
  (e.g. Blocked), Then the done task is hidden. When the status filter is cleared, Then the done
  task shows again, dimmed.
- **AC-25** Done status filter
  Given show completed is off, a done task D and an open Blocked task B, When the user selects Done,
  Then only done tasks show, D included, dimmed. When the user then also selects Blocked, Then D and
  B both show. The Done option's count is the number of completed tasks. This holds on mac and on
  Android.
- **AC-9** Show completed under a priority filter
  Given show completed is on, When the high filter is active, Then done high tasks show (dimmed) and
  done low tasks don't, on mac and on Android.
- **AC-10** Row that stops matching hides after a grace period
  Given the Needs follow-up filter is active and a Needs follow-up task is shown, When the user
  changes its status to In progress, Then the row stays visible with its new status for the
  platform's completion grace (600 ms on mac, 2 s on Android) and then hides. When the user then
  undoes it (on Android, where a status change has no undo: sets it back within the grace), Then
  it shows again as Needs follow-up. The same holds for a priority change under a priority
  filter, on mac and on Android.
- **AC-11** Adding while filtered does not inherit
  Given the high and Blocked filters are active, When the user adds a task, Then it is created as
  To do with no priority, and it stays visible in the current day or period. When the user moves
  to another day and back, Then it is hidden. This holds on mac (day list and calendar cells) and
  on Android.
- **AC-12** mac: Esc clears every filter
  Given a `/` query, a priority filter and a status filter are active, and no row is selected,
  When the user presses Esc on the rows, Then all three are cleared and show completed is
  unchanged.
- **AC-13** mac: priority filter keeps its speed; the strip opens from the header
  (revised 2026-12-24 by the user) Given the mac day list, When the user presses `3`, Then the
  high filter toggles at once with no menu or popover. The filter strip is hidden at start; one
  click on the filter icon next to "N done" shows it, and then each priority and status option is
  a single click. While a filter is on, the icon shows the number of active values, whether the
  strip is open or not.
- **AC-14** Filters are not persisted, show completed is
  Given a priority and a status filter are active and show completed is on, When the app is
  restarted, Then no priority or status filter is active and show completed is still on, on mac and
  on Android.
- **AC-15** Android: priority filter
  Given the Android day view with high, low and no-priority tasks, When the user selects the high
  option, Then only high tasks show. When the user selects "none", Then only tasks without a
  priority show.
- **AC-16** Android: status filter
  Given the Android day view with To do, Waiting for review and Blocked tasks, When the user selects
  Waiting for review, Then only Waiting for review tasks show.
- **AC-17** Android: filters are consolidated and visible
  Given the Android day or week view, When the user opens the filters, Then show completed, priority
  and status are all in that one place. When any priority or status filter is active, Then the day
  and week views show an indicator without opening anything.
- **AC-18** Android: one action clears filters
  Given a priority and a status filter are active on Android, When the user uses the clear action,
  Then neither is active and show completed is unchanged.
- **AC-19** Android: week agenda filters each day
  Given the high filter is active, When the user switches to the week agenda, Then every day
  section shows only high tasks, and a day with none shows "No matching tasks".
- **AC-20** Filters persist across navigation
  Given a status filter is active, When the user moves to another day or week (on mac, also to
  another view), Then the same filter is still active and applied.
- **AC-21** Subtasks under a non-matching parent
  Given a To do parent with a Blocked subtask and a To do subtask, When the Blocked filter is
  active, Then the parent shows as a context row with only the Blocked subtask under it, on mac (day
  list) and on Android (day list and week agenda).
- **AC-22** Same selection mode for both dimensions
  Given multi-select, When the user selects two options of the same dimension in turn (two
  priorities, or two statuses), Then both are selected and tasks matching either show. When the
  user chooses one of them again, Then only the other stays selected. The rule is the same for both
  dimensions and on both apps, and on mac the digit keys follow it.
- **AC-23** Empty result
  Given no task matches the active filters, Then the mac day list shows "No matches." and the
  Android day list shows "No matching tasks".
- **AC-24** Opening a task from a reminder clears hiding filters
  Given a status filter that hides task T is active, When the user opens T from its reminder
  notification, Then the filters are cleared and T shows, on mac and on Android.

## Edge cases & errors
- A task matching both To do and Blocked (To do, link-blocked) counts under both and shows under
  either filter (AC-3, AC-7).
- A blocking prerequisite is completed while Blocked is active, so the dependent task stops being
  link-blocked: the dependent task stops matching and follows the grace rule (AC-10). The same
  applies when a link is added or removed.
- A remote sync change (another device) moves a shown task out of the filter: it hides with the
  same grace rule. A synced task that starts matching appears.
- A filter whose count is 0 can still be selected, and shows the empty result (AC-23).
- Esc with a row selected deselects first, as today. A second Esc clears the filters (AC-12).
- Subtask counts: counts are top-level only.
- No error paths: filtering is local and makes no requests.

## Open questions
None. Selection mode (multi) and the Done option were settled at the design gate.
