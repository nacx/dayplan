---
title: The Today screen
description: Find your way around Dayplan on Android, from the header to the day list, the Week agenda and the month grid.
---

Dayplan on Android opens on one screen: **Today**. It shows one day (or one week) of tasks, with a header on top and a **New task** bar at the bottom. Everything else, such as a task's notes or reminder, opens on top of it.

To get the app on your phone first, see [Install on Android](../getting-started/install-android.md). A fresh install has no tasks until you add some or [pair it with your Mac](../sync/pairing.md).

<Phones>
  <Phone name="today" alt="The Today screen in Day view, with a list of tasks for the day" caption="Day view" />
  <Phone name="week" alt="The Week agenda, with a card for each day of the week" caption="Week view" />
</Phones>

## The header

From top to bottom, the header shows:

- **The context line.** A small line that says where you are. In Day view it reads "Today · Tuesday", "Yesterday · …", "Tomorrow · …", or just the weekday. In Week view it reads "This week", "Next week", "Last week" or "Week N", plus the year when it isn't the current one.
- **The Day/Week switch.** A small sliding switch at the end of the context line, with the letters **D** (Day view) and **W** (Week view). Tap a letter and the raised thumb slides under it. Dayplan remembers your choice.
- **The sync glyph.** At the very end of the context line, after the switch. Its color tells you how sync is doing: green when synced, yellow when waiting or offline, red when something needs your attention, faint when sync is off. Tap it to open the Sync page. See [How sync works](../sync/overview.md).
- **The date.** The day's date in Day view, or the week's range in Week view. When space is tight it takes a shorter form, but it is never cut off. Tap it to open the [month grid](#the-month-grid).
- **‹ and ›.** Step one day back or forward (one week in Week view, one month while the month grid is open).
- **The Today button.** A calendar icon with a dot, just left of **‹**. It shows only when today is not in view. Tap it to go back to today. If the month grid is open on another month, the first tap brings the grid back to the current month.
- **The counts line.** "3 open · 1 in progress · 2 done". In Week view the counts cover the whole week.

You change days by tapping. The header doesn't respond to swipes.

### Filters

The funnel button at the end of the counts line opens the filters:

- **Show completed** shows or hides completed tasks. Dayplan remembers it.
- **Priority** and **Status** chips show only the tasks you pick, each chip with its count. Tap a
  chip to add it and tap it again to remove it, so you can pick several: a task shows when it
  matches any chip you picked in a group, and every group you used. **Blocked** also shows tasks
  waiting on an unfinished task they are linked to; **Done** shows completed tasks.
- **Clear** removes every priority and status filter.

While a filter is on, the funnel is highlighted with the number of values you picked in a small circle beside it, and chips under the counts
name them: tap one to remove it. A task you change so that it no longer matches stays for two
seconds, then hides. A task you add while filtering stays visible until you move to another day.
The filters reset when Dayplan restarts.

With completed tasks hidden, a task you just completed stays in place for 2 seconds, so you can tap its check again to reopen it if you made a mistake.

## The day list

The tasks of the day sit in one rounded card, a row per task. Subtasks are indented under their parent.

A row can show:

| What you see | What it means |
|---|---|
| The square check on the left | The task's status. Tap it to move the task forward: To do (or a waiting status, or Blocked) becomes In progress, In progress becomes Done, and Done reopens. |
| A dot next to the check | The priority (top-level tasks only). A hollow ring means no priority. |
| A struck-through title | The task is done. |
| A small tag, such as **In progress** or **Blocked** | The status, for In progress, Feedback, Review, Follow-up and Blocked. To do and Done have no tag. |
| A short line of text under the title | The status note, for example what the task is blocked on. |
| "↻ daily", "↻ Mon Thu", "↻ every 2w"… | The task repeats. See [Task detail](task-detail.md). |
| A bell with "15:00", "Tue 09:00" or "Dec 8, 09:00" | The reminder time. It turns to the accent color when it is due within the hour. |
| A small arrow | The task was carried over from an earlier day. |
| A notes glyph | The task has notes. |
| A link glyph | The task is blocked by an unfinished task, or linked to another task. |
| "1/3" and a chevron | The task has subtasks, and this many are done. Tap the chevron to collapse or expand them. |

Tap a row to open its [task detail page](task-detail.md). To complete, delete or move tasks with your finger, see [Gestures and moving tasks](gestures.md).

## Adding tasks

The **New task** bar is docked at the bottom of the screen, just above the keyboard. Type a title and press the keyboard's Done key, or tap the arrow that appears once you start typing. The task goes to the end of the day you are looking at, not necessarily today.

The keyboard stays up, so you can type the next task right away. A few details:

- Titles are one line. Line breaks in pasted text become spaces.
- A blank title adds nothing.
- If adding fails, the title goes back into the bar so you don't lose it.

The magnifier at the start of the bar opens [search](search.md): find any task by words in its title or notes, on any day.

## The Week agenda

Switch to **Week view** to see the whole week as a list of day cards, Monday first.

- Each card's heading shows the day ("Tuesday 22 Dec"), a small **Today** pill on today's card, and how many tasks are open.
- Rows work just like in Day view.
- Each card ends with **+ Add to Thu** (with that day's name). Tap it to type a task straight into that day. The field stays open after each task; an empty field closes when you tap elsewhere.
- **‹** and **›** step whole weeks.

When you open Week view or change weeks, the list scrolls to the day you were looking at.

## The month grid

Tap the date in the header to unfold a month grid above the list. Tap the date again to fold it.

<Phone name="month" alt="The month grid open above the day list, with dots under days that have unfinished tasks" />

- Weeks start on Monday. Days from the neighboring months are faint.
- Dots under a day show unfinished tasks: one dot for one task, two for two or three, three for four or more.
- Today is in the accent color, and the day you are looking at has a ring.
- Swipe sideways on the grid, or use **‹** and **›**, to page through months.
- Tap a day to fold the grid and show that day (or its week, in Week view).

While the grid is open you can also drag a task onto one of its days to move it there. See [Gestures and moving tasks](gestures.md).

## Carried-over tasks

An unfinished task from an earlier day shows up in today's list, marked with the small carried-over arrow. It keeps its original day: you can still find it there, and it stays in today's list until you complete it. In Week view it shows under both its own day and today.

Tasks only carry into today, never into other days.

## Empty days and other messages

- A day with no tasks says **Nothing planned for today.** (for today) or **Nothing planned.** (for any other day).
- In Week view, an empty day shows only its **+ Add to …** row.
- If a day has a very large number of tasks, the last line reads "N more tasks not shown".
- When you come back to Dayplan after a while, it shows today again. It keeps your Day or Week choice, and it never opens the keyboard by itself.
