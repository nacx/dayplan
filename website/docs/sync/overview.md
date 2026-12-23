---
title: How sync works
description: What sync does, what it shares between your devices, when it runs and how your data is protected.
---

Sync keeps your tasks the same on your Mac, your phone and your other Macs. It is optional: Dayplan works fully on one device, and nothing leaves that device until you turn sync on.

## The idea

- **Every device keeps a full copy.** Your Mac and your phone each have all your tasks and work offline for as long as you like. You never wait for a network to add or change a task.
- **A hub passes changes along.** When a device can reach the hub, it sends the changes it made and picks up the changes from the others. The hub only stores and forwards changes; it doesn't need to be reachable for you to work.
- **The hub is your Mac, or a sync server.** Usually one Mac is the hub, inside the Dayplan app. If you have an always-on machine, such as a home server, you can run a standalone [sync server](sync-server.md) there instead.

```text
   Phone                    Mac (hub)                 Other Mac
 ┌─────────┐   changes   ┌─────────────┐   changes   ┌─────────┐
 │ all your│ ──────────▶ │ Dayplan app │ ◀────────── │ all your│
 │  tasks  │ ◀────────── │  + the hub  │ ──────────▶ │  tasks  │
 └─────────┘             └─────────────┘             └─────────┘
```

With a sync server, the picture is the same, except the hub runs on the server and every Mac and phone connects to it.

To turn sync on, see [Set up sync](pairing.md).

## What syncs

Everything about your tasks:

- titles, notes, statuses and status notes, priorities;
- days, order and subtasks;
- links between tasks;
- repeating tasks;
- reminders;
- whether a task's subtasks are collapsed;
- deleted tasks (so a delete on one device deletes everywhere).

What doesn't sync is how each app looks: the theme, the current view, whether completed tasks are shown. Each device keeps its own.

Undo works on the changes you made on that device. Changes that arrive from another device aren't part of your undo history.

## When two devices change the same task

Each part of a task (its title, its notes, its status, its place in the list, and so on) keeps its newest change.

- If you edit **different parts** of a task on two devices, for example the title on the phone and the day on the Mac, both changes survive.
- If you edit **the same part** on two devices before they sync, the newer edit wins. The older one is dropped without a warning. For one person using mostly one device at a time, this is rare.
- A deleted task stays deleted. An older edit from another device can't bring it back.
- If you complete the same repeating task on two offline devices, you get one next occurrence, not two.

## When devices sync

| Device | When |
|---|---|
| Mac | All the time while Dayplan runs, even with its window closed. It sends a change within a moment and receives others' changes live. |
| Phone, app open | When you open it, a moment after each change, and live while it stays open. |
| Phone, app closed | About every 15 minutes, when the phone is on a network. Android may batch these runs to save battery. |

If the hub is your Mac, your phone can only sync while that Mac is awake and running Dayplan (the window may be closed). A [sync server](sync-server.md) on an always-on machine removes that limit.

Being offline is normal. Your changes wait on the device and go out the next time it reaches the hub. Dayplan only asks for your attention after a full day without syncing, or if the device was removed. See [Troubleshooting](troubleshooting.md).

## Reminders across devices

Each device shows reminders on its own, so a reminder rings on your Mac and on your phone. The first device to show it marks it as shown, and that syncs to the others so they don't show it again later.

A device that was off or asleep at the reminder's time first tries to sync for a few seconds before showing the late reminder. If both devices are on at the reminder's time, both may show it.

## How devices find the hub

Your Mac's address changes as it moves between networks, so each device tries, in order:

1. the address that worked last time;
2. the hub announced on the local network (Bonjour);
3. the addresses stored in the pairing link: the hub's network addresses, its `.local` name and any extra addresses you added in **Hub settings**;
4. the hub's Tailscale address, if the hub was on Tailscale when it made the link.

If none answers, the device is offline and tries again later, quietly. Devices on the same Wi-Fi find each other without any setup. If the hub and your phone are both on Tailscale, they can also sync away from home. For any other route, add an address the device can reach under **Hub settings** before you pair. See [Set up sync](pairing.md).

## Security

- **Encrypted connection.** Devices talk to the hub over TLS. Each device stores the hub's certificate fingerprint when it pairs, and refuses to talk to anything else, even on a public network or if someone answers in the hub's place.
- **A token per device.** Pairing gives each device its own secret token. The hub stores only a hash of it. Removing a device from the hub cancels its token at once.
- **One-time pairing codes.** A pairing link works once, for 10 minutes.

:::warning Your tasks are not end-to-end encrypted yet
Your tasks are encrypted on the way to the hub, but the hub stores them as plain data. Anyone with access to the hub's files (your Mac's account, or the machine that runs your sync server) can read them. Run the hub only on a machine you trust. End-to-end encryption is prepared but not turned on yet.
:::

The pairing link also carries a sync key that devices share for that future encryption. Treat a pairing link like a password: share it only with your own devices.
