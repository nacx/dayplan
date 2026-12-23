---
title: Recurring tasks
description: Make a task repeat daily, on weekdays, weekly, every few days or weeks, or monthly.
---

Some work comes back: the on-call check every morning, a weekly one-to-one, the monthly cost review.
Make the task repeat, and Dayplan adds the next one when you finish the current one.

## Make a task repeat

Select the task and press <Kbd>⇧</Kbd><Kbd>R</Kbd>, or click the **↻** button that appears at the
end of the row. Then pick how often:

<Shot name="repeat" alt="The repeat popover on a daily task, listing Daily, Weekdays, Weekly on, Every N days, Every N weeks and Monthly on day, plus Stop repeating" />

| Key | Choice | Shows as |
|---|---|---|
| <Kbd>1</Kbd> | **Daily** | ↻ daily |
| <Kbd>2</Kbd> | **Weekdays**, Monday to Friday | ↻ weekdays |
| <Kbd>3</Kbd> | **Weekly on…** any days of the week you pick | ↻ Mon Thu |
| <Kbd>4</Kbd> | **Every N days**, 1 to 365 | ↻ every 3d |
| <Kbd>5</Kbd> | **Every N weeks**, 1 to 52 | ↻ every 2w |
| <Kbd>6</Kbd> | **Monthly on day…** 1 to 31 | ↻ monthly 15 |

**Daily** and **Weekdays** apply at once. The others open a small editor: set the days or the
number, then click **Set** or press <Kbd>↩</Kbd>. A monthly task on the 31st falls on the last day
of shorter months.

Only top-level tasks can repeat (not subtasks).

## How the next one appears

When you **complete** or **delete** a repeating task, the next one appears on the next day that
matches its cadence, counting from both today and the task's own day. So if you finish Monday's
daily task on Wednesday, the next one is on Thursday, not Tuesday.

The next task copies the title, notes, priority, subtasks (reopened) and links. It starts as **To
do**, without the status note.

Setting a task to a waiting status or to **Blocked** doesn't create the next one: only finishing or
deleting it does. If you undo the completion, the next one goes away again.

## Stop repeating

Open the repeat popover and choose **Stop repeating** (or press <Kbd>s</Kbd> in it). The task
stays; it just won't come back.
