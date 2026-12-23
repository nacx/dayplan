---
title: Linking tasks
description: Say that one task is blocked by, or depends on, another.
---

Work often waits on other work: you can't roll out before the fix is merged. Links record that,
across any days.

There are two kinds:

- **Blocked by**: a hard dependency. The task counts as blocked until the other task is done.
- **Depends on**: a soft one. It is a reminder of the order, and doesn't block anything.

## Link two tasks

Select the task that waits and press <Kbd>l</Kbd>, or click the link glyph after its title. In the
popover:

1. Choose the kind, **Blocked by** or **Depends on**. <Kbd>Tab</Kbd> switches between them.
2. Type part of the other task's title. Dayplan searches your unfinished tasks on any day, the
   closest days first.
3. Press <Kbd>↩</Kbd> or click the task.

<Shot name="link" alt="The link popover open on a task, with Blocked by selected and two tasks matching the search" />

The popover stays open, so you can add more links. Choosing a task that is already linked, with
the same kind, removes the link. Tasks that would create a loop of blockers are greyed out.
<Kbd>Esc</Kbd> closes the popover.

## See the links

The glyph after the title tells you how a task is linked:

| Glyph | Means |
|---|---|
| A rose "no entry" sign | Blocked by at least one task that isn't done yet |
| An orange arc between two dots | Linked to other tasks, and not blocked |
| A faint chain (when you point at the row) | No links yet: click it to add one |

Expand the task (<Kbd>⇧</Kbd><Kbd>↩</Kbd>) to see each link, grouped as **Blocked by**,
**Blocks**, **Depends on** and **Needed by**. Each one shows the other task's title, and its day
when it is on another day. A blocker that isn't done yet stands out; a finished one is dimmed.

<Shot name="links" alt="A rollout task expanded, showing it is blocked by the session cache fix" />

Click the **×** next to a link to remove it.
