---
title: Data and privacy
description: Where Dayplan keeps your tasks and logs, how to back them up, and what ever leaves your device.
---

Dayplan keeps everything on your own devices. There is no account and no cloud service. Nothing leaves a device unless you turn on [sync](../sync/overview.md), and then it goes only to your own hub.

## On the Mac

### Where your tasks live

All your tasks are in one SQLite database file:

```text
~/Library/Application Support/dayplan/dayplan.db
```

The folder is readable only by your macOS user. Next to the database you may also see `dayplan.db-wal` and `dayplan.db-shm` while the app runs; they are part of the database.

When this Mac is the [sync hub](../sync/pairing.md), the hub's own data (its certificate, its list of devices and the changes it relays) is in a `hub` folder in the same place.

### The log file

Dayplan writes a log to `dayplan.log`, next to the database:

```text
~/Library/Application Support/dayplan/dayplan.log
```

The log never leaves your Mac. It is useful when you report a problem.

### When something goes wrong

If an action fails, a panel titled **Something went wrong** appears in the window with a short description of the error. It says "Details are in" followed by the log file's path. **Copy details** copies the errors so you can paste them into a bug report, and **Dismiss** closes the panel.

If a change can't be saved, Dayplan undoes it on screen and says "Couldn't save — change reverted", so what you see always matches what is stored.

### Environment variables

You can point Dayplan at other files by setting environment variables before you start it from Terminal. These are mostly useful for testing or for keeping a separate set of tasks.

| Variable | What it does |
|---|---|
| `DAYPLAN_DB` | Path of the database file to use instead of the default. |
| `DAYPLAN_LOG` | Path of the log file. By default the log sits next to the database. |
| `DAYPLAN_DEBUG` | Set to `1` to log every request the window makes to the app, with how long it took. |

For example, to try Dayplan with an empty, separate database:

```sh
DAYPLAN_DB=/tmp/dayplan-test.db ~/Applications/Dayplan.app/Contents/MacOS/dayplan
```

### Back up your tasks

1. Quit Dayplan (<Kbd>⌘</Kbd><Kbd>Q</Kbd>). Closing the window isn't enough: the app keeps running in the background.
2. Copy `dayplan.db` from `~/Library/Application Support/dayplan/` to your backup location. If `dayplan.db-wal` and `dayplan.db-shm` are still there, copy them too.

Copying the database while Dayplan runs can catch it halfway through a write, so always quit first.

To restore, quit Dayplan and put the copied files back in the same folder.

:::note With sync on
If sync is on, every device holds a full copy of your tasks, which is a kind of backup too. A restored database on one device merges with the others the next time it syncs, so newer changes from other devices still win.
:::

## On Android

The phone keeps your tasks in its own database inside the app's private storage, in a folder Android never backs up. Dayplan turns off Android's cloud backup and device-to-device transfer on purpose: the database also holds the phone's sync token, which must not be copied to another phone.

This means a new phone starts empty. To get your tasks onto it, [pair it](../sync/pairing.md) with your hub; sync fills it in.

## What leaves your devices

| Situation | What leaves the device |
|---|---|
| Sync off | Nothing. |
| Sync on | Your tasks, sent over TLS to your own hub (your Mac or your own [sync server](../sync/sync-server.md)), and from there to your other paired devices. |

Dayplan has no analytics, no crash reporting and no ads. Reminders are delivered by each device itself, with no push service. On Android, Dayplan doesn't use Google Play services.

Your tasks are encrypted on the way to the hub, but the hub stores them unencrypted. See [How sync works](../sync/overview.md) for details.

## Uninstall

### Mac

From the folder where you cloned Dayplan, run:

```sh
make uninstall
```

This quits Dayplan and removes `Dayplan.app` from `~/Applications` (use `make uninstall INSTALL_DIR=/Applications` if you installed it there). **Your tasks stay** in `~/Library/Application Support/dayplan/`, so reinstalling brings them back.

To delete your tasks and logs too, remove that folder after uninstalling:

```sh
rm -rf ~/Library/Application\ Support/dayplan
```

This can't be undone. If this Mac was the sync hub, it also deletes the hub, and your other devices stop syncing until they pair with a new one.

### Android

Uninstall Dayplan like any other app. Android deletes the app's data with it, including all tasks on the phone. If the phone was paired, remove it from the hub's **Devices** list too. See [Set up sync](../sync/pairing.md).
