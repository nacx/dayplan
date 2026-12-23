---
title: Install on the Mac
description: Build Dayplan from source and install it into your Applications folder.
---

Dayplan is built from source with one command. You need a few developer tools first.

## Before you start

- macOS 13 (Ventura) or later
- The Xcode command line tools:

  ```bash
  xcode-select --install
  ```

- [Go](https://go.dev/dl/) 1.27 or later
- [Node.js](https://nodejs.org/) 24 or later

## Install

```bash
git clone https://github.com/nacx/dayplan.git
cd dayplan
make install
```

This builds the app and copies **Dayplan.app** into `~/Applications`. To install it for every user
of the Mac, run this instead:

```bash
make install INSTALL_DIR=/Applications
```

If Dayplan is already running, `make install` quits it first.

## First launch

Open Dayplan from Launchpad, Spotlight or the Applications folder.

macOS asks whether Dayplan may send notifications. Allow them:

- **Reminders** show as macOS notifications.
- **The Dock badge** shows how many tasks are still open today. macOS only draws badges for apps
  that are allowed to notify.

You can change this later in **System Settings › Notifications › Dayplan**.

The first time you open it, the list is empty. Type a task in the bar at the top and press
<Kbd>↩</Kbd>. The [tour](tour.md) shows you around the window.

:::tip Closing the window doesn't quit
Closing the window with the red button or <Kbd>⌘</Kbd><Kbd>W</Kbd> only hides it. Dayplan keeps
running in the Dock, so your reminders still fire and the badge stays up to date. Click the Dock
icon to bring the window back, and use **Dayplan › Quit** (<Kbd>⌘</Kbd><Kbd>Q</Kbd>) to quit.
:::

## Update

Pull the latest changes and install again. Your tasks are kept.

```bash
cd dayplan
git pull
make install
```

## Uninstall

```bash
make uninstall
```

This removes the app and keeps your tasks, so a later install picks them up again. To delete your
tasks too, see [Data and privacy](../reference/data-and-privacy.md).
