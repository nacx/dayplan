# Search in the mobile app
Source: free-text idea (user request: "the phone app has no search feature and no way of searching tasks") · Size: medium · Format: lean

## Problem
The Android app shows one day or one week at a time and has no way to find a task by its text. To
find a task from last month or next week you have to page through days. The desktop app only has an
in-place `/` filter over the tasks already loaded for the visible view, which can't find tasks on
other days either.

## Goals
- Find any task or subtask, on any day (past or future, open or done), by text in its title or notes.
- See enough in each result to recognise the task (day, priority, phase, parent) without opening it.
- From a result, land on the task where it lives (its day, in the view you were using) with the row
  flashed.
- Never wait: results follow the typing live, with no submit step.

## Non-goals
- Changing the desktop app (its `/` filter stays as it is).
- An in-place filter of the Android day/week view.
- Search syntax: no operators, fields, dates, status or priority filters, fuzzy matching or ranking by
  relevance.
- Matching the status note (the short "tag"), links, or recurrence rules.
- Search history or saved searches beyond keeping the last query while the app runs.
- Choosing the entry point's look and placement: that is decided in design from several visual
  proposals (see Behavior → Opening and closing).

## Behavior

**Opening and closing.** Search opens from a control reachable from both the day view and the week
view. Its placement and look are a design decision (the user will choose among several proposals).
When search opens, the query field has focus and the keyboard is up. Closing search (its close control
or the system Back gesture) returns to the view exactly as it was (same view, day, and scroll
position), unless a result was chosen.

**Query and matching.** The query is trimmed. A task matches when its title or its notes contain the
query as a substring, ignoring case (Unicode-aware lower-casing, as the desktop filter does). Every
task in the local store is searched: top-level tasks and subtasks, every day, every phase (to do, in
progress, blocked, done). Deleted tasks never match. An empty (or whitespace-only) query shows no
results and a hint.

**Live results.** Results update as the query changes, with no submit step. A result list always
belongs to the current query: results computed for an older query never replace those of a newer one.

**Order.**
1. Open tasks (any phase except done) first, nearest day to today first (by absolute distance in days).
   At equal distance, the future day comes before the past day. Within one day, in the order the day
   view shows them (a subtask right after its parent when both match, otherwise by its parent's
   position).
2. Then done tasks, most recently completed first.

**Paging and count.** The first 50 results show. When there are more, a "Show more" row at the end of
the list loads the next 50 (and so on). The total number of matches is shown with the results
(e.g. "73 results").

**Result row.** Each result shows:
- the title, with the matched text highlighted (every occurrence);
- the task's day: "Yesterday", "Today" or "Tomorrow", otherwise a short weekday and date
  (e.g. "Mon 21 Dec"), with the year when it isn't the current year;
- its priority and phase, the same way the day view shows them; done tasks are dimmed;
- for a subtask, its parent's title;
- when the query matches the notes but not the title, a one-line excerpt of the notes containing the
  match, with the match highlighted.

**Choosing a result.** Tapping a result closes search and shows the task where it lives:
- from the day view: the day view moves to the task's day;
- from the week view: the week view moves to the week containing the task's day;

then scrolls so the task's row is visible and flashes it, the same flash as the existing reveal. If the
view would hide that row (a done task while "show completed" is off, or a subtask under a collapsed
parent), that one row is shown anyway (its parent expanded) and flashed. "Show completed", the parent's
stored collapsed state and every other row stay as they were. The revealed row stays visible until you
move to another day (or week). Tapping the row then opens its details as usual.

**Reopening.** While the app runs, reopening search shows the last query, with its results computed
again against the current data (tasks added, edited, completed or deleted since appear accordingly).
Clearing the field, or restarting the app, starts empty.

**States.**
- Empty query: a short hint of what search finds (titles and notes, all days).
- No matches: "No tasks match “<query>”".
- Results: the count, then the list.

## Acceptance criteria

- **AC-1** Open from the day and week views
  Given the day view (and, separately, the week view) is showing
  When the user activates the search control
  Then the search screen shows with an empty query field focused and the empty-query hint.

- **AC-2** Close returns unchanged
  Given the day view on a day that isn't today, scrolled down, and search opened from it
  When the user closes search (close control, and separately the system Back gesture) without choosing a result
  Then the same view, day and scroll position show as before search opened.

- **AC-3** Matches title or notes, ignoring case, across all days and phases
  Given tasks "Call Dentist" (today, to do), "Pay rent" with notes "ask the DENTIST about the bill" (40 days ago, done), a subtask "dentist form" under "Paperwork" (in 10 days, in progress), and "Groceries" (today)
  When the user types "dentist"
  Then exactly the first three appear and "Groceries" does not.

- **AC-4** Non-matching fields and deleted tasks
  Given a task whose status note is "dentist" but whose title and notes don't contain it, and a deleted task titled "dentist visit"
  When the user types "dentist"
  Then neither appears.

- **AC-5** Query is trimmed; empty query shows the hint
  Given tasks exist
  When the query is "  call  " Then the results are those for "call"
  And when the query is empty or only spaces Then no results show and the empty-query hint shows.

- **AC-6** Live results, latest query wins
  Given tasks matching "re" and fewer matching "rent"
  When the user types "r", "e", "n", "t" in quick succession without submitting
  Then the list updates without a submit action, and once typing stops it shows exactly the "rent" results, never the results of an earlier prefix.

- **AC-7** Order: open by distance to today, then done by completion
  Given matching open tasks on today+3, today-1, today+1, today-3 and two on today (A then B in the day view), and matching done tasks completed yesterday and 3 days ago
  When the user searches
  Then the order is: A, B, today+1, today-1, today+3, today-3, the done task completed yesterday, then the one completed 3 days ago.

- **AC-8** Paging and total count
  Given 120 tasks matching "item"
  When the user searches "item"
  Then "120 results" shows with the first 50 and a "Show more" row
  And after tapping "Show more" twice all 120 show in order, with no duplicates and no "Show more" row.

- **AC-9** No matches
  Given no task matches "zzqx"
  When the user types "zzqx"
  Then "No tasks match “zzqx”" shows and no result rows.

- **AC-10** Result row content
  Given a matching subtask "dentist form" under "Paperwork", high priority, in progress, on tomorrow; a done task "Call dentist" last year; and a task "Pay rent" on a non-relative day this year whose notes contain "dentist"
  When the user searches "dentist"
  Then the subtask's row shows its title with "dentist" highlighted, "Tomorrow", its priority and in-progress phase, and "Paperwork";
  the done task's row is dimmed and shows its date with the year;
  the "Pay rent" row shows a short weekday-and-date without the year and a one-line notes excerpt with "dentist" highlighted.

- **AC-11** Choose a result from the day view
  Given the day view on today and a matching task on a day 20 days ago
  When the user taps that result
  Then search closes, the day view shows that day, the task's row is visible and flashes.

- **AC-12** Choose a result from the week view
  Given the week view on the current week and a matching task in a week 5 weeks ahead
  When the user opens search from the week view and taps that result
  Then search closes, the week view shows the week containing that day, the task's row is visible and flashes.

- **AC-13** Reveal a hidden done task or collapsed subtask
  Given "show completed" is off, a matching done task on some day, and on another day a matching subtask under a collapsed parent
  When the user chooses the done task
  Then its row shows and flashes, "show completed" is still off and the day's other done tasks stay hidden;
  and when the user reopens search and chooses the subtask
  Then its parent is expanded on screen, the subtask flashes, and the parent's other hidden rows and stored collapsed state are unchanged (after leaving the day and returning, it is collapsed again).

- **AC-14** Reopen keeps the query, refreshed
  Given the user searched "rent", chose a result, then completed a different matching task and added a new task "rent car"
  When the user reopens search
  Then the query is "rent" and the results reflect the change ("rent car" included, the completed task in the done section).

- **AC-15** Clearing and restart start empty
  Given a kept query
  When the user clears the field Then the empty-query hint shows;
  and given a kept query When the app is restarted and search opened Then the field is empty.

- **AC-16** Tapping a revealed row opens details
  Given the user chose a result and its row flashed
  When the user taps that row
  Then its task detail opens, as for any row.

- **AC-17** Result gone or moved before it is chosen
  Given search shows a result for task X, and X is then deleted (e.g. by sync) before the user taps it
  When the user taps X's result
  Then a brief "Task no longer exists" message shows, search stays open, and X is no longer in the refreshed results;
  and given a result for task Y whose day is changed to another day before the tap
  When the user taps Y's result Then Y is shown and flashed on its current day.

## Edge cases & errors
- Whitespace-only query → AC-5.
- Query matches both title and notes → title highlighted, no notes excerpt (AC-10 covers the notes-only case).
- Subtask and its parent both match → both listed, each in its own position by the order rules (AC-7).
- Task deleted, or moved to another day, between showing results and tapping it (e.g. by sync): tapping
  a deleted task's result shows a brief "Task no longer exists" message and stays in search with the
  results refreshed; a moved task is shown on its current day (AC-17).
- Sync changes data while search is open: the open list is refreshed on the next query change or
  reopen (AC-14); live refresh while idle is not required.
- Very long titles/notes: rows truncate to fit; the excerpt is one line.
- Recurring tasks: each occurrence is its own task and appears as its own result.

## Open questions
- None. The entry point's placement and look are deferred to the design phase by the user's choice
  (several visual proposals, user picks).
