---
title: Sync troubleshooting
description: What each sync status line means and how to fix the common sync problems.
---

Sync is designed to stay quiet. Being offline for a while is normal: your changes wait on the device and go out the next time it reaches the hub. Dayplan only asks for your attention when something needs you.

## Where to look

- **On the Mac**, the sync button in the corner of the window shows a colored dot, and the **Sync** popover shows the status line at the top.
- **On the phone**, the sync glyph at the end of the small line at the top of the Today screen is tinted: green when synced, yellow when waiting or offline, red when something needs attention, faint when sync is off. Tap it to see the status line on the Sync page.

### The red dot

A red dot (or a red sync glyph on the phone) means sync needs you. It appears in three cases only:

- the device hasn't synced for a whole day while trying;
- the device was removed from sync;
- the hub Mac can't listen on its port.

Shorter outages show as "Offline" and don't turn red.

## Status lines

| Status line | What it means | What to do |
|---|---|---|
| **Sync is off** (Mac) / **Set up sync** (phone) | This device doesn't sync. | Nothing, or [set up sync](pairing.md). |
| **Synced 5 min ago** | All good. "3 changes waiting" under it means some of your changes haven't gone out yet. | Nothing. They go out with the next sync. |
| **Waiting for first sync** | The device paired but hasn't completed a sync yet. | Wait a moment. Keep the hub reachable. |
| **Offline · last synced 3 h ago** | The device can't reach the hub right now. "Changes are kept and sync when the hub is back." | Nothing, unless it lasts. See [Can't reach the hub](#cant-reach-the-hub). |
| **Not synced since Dec 3** (red) | The device has failed to sync for a day. The reason shows under it. | See [Can't reach the hub](#cant-reach-the-hub). |
| **This device was removed from sync** (red) | The hub no longer accepts this device. | See [The device was removed](#the-device-was-removed). |
| **Hub stopped** (hub Mac) | You stopped the hub in **Hub settings**. Other devices can't sync. | Click **Start hub** in **Hub settings**. |
| **Can't listen on port 7443: …** (hub Mac, red) | Another program uses the hub's port. | See [Port already in use](#port-already-in-use). |

On the phone, **Sync now** on the Sync page runs a sync right away and shows **Syncing…** while it works.

## Can't reach the hub

Check these in order:

1. **Is the hub running?** If the hub is a Mac, it must be awake with Dayplan running. Closing the window is fine; quitting Dayplan or putting the Mac to sleep stops the hub. If you use a [sync server](sync-server.md), check that `dayplan-sync` is running.
2. **Is the hub started?** On the hub Mac, the Sync popover should not say **Hub stopped**.
3. **Same network?** Devices find the hub on the local network. Away from home they can only reach it through an address in the pairing link, such as a Tailscale address or an extra address from **Hub settings**.
4. **Local network access.** Both the Mac and an Android 17 phone need permission to use the local network. See below.
5. **A firewall.** Make sure the hub's port (7443 by default) is allowed through the hub machine's firewall.

### Local network access is off

- **On the Mac:** if **Hub settings** says the hub is "Not visible on this network", allow Local Network access for Dayplan in **System Settings › Privacy & Security › Local Network**.
- **On the phone (Android 17 and later):** the Sync page shows "dayplan can't reach your Mac on this network, so it only tries addresses outside it." Tap **Allow**. If you denied it for good, **Allow** opens Dayplan's settings, where you can turn the permission back on.

## Pairing problems

| Message | What to do |
|---|---|
| "This isn't a dayplan pairing link." | Copy the link again from **Sync › Pair a device** on the Mac. Make sure you copied all of it. |
| "This code expired or was already used." / "This link has expired or was already used." | Each link works once, for 10 minutes. Click **New code** on the Mac and use the new one. |
| "Couldn't reach the hub…" / "Couldn't reach the worker…" | Put the device on the same network as the hub and try again. On the phone, if local network access is off, the message says so and offers **Allow**. |
| "This phone is already paired." / "Sync is already on. Reset sync first." | The device already syncs with a hub. [Unpair or reset it](pairing.md) first. |
| "This QR code isn't a dayplan pairing code." | Scan the QR code in the Mac's **Pair a device** view. |
| "The camera isn't available." | Tap **Paste link** and paste the link shown under the QR code. |

## The device was removed

When a device is removed from the hub's **Devices** list (or revoked on a sync server), it can no longer sync. Its tasks stay on it.

- **On the phone**, the Sync page offers **Pair again**. Get a new code from your Mac with **Sync › Pair a device**.
- **On a Mac**, open **Sync**, click **Reset sync…**, then join again with a new pairing link.

## Port already in use

The hub Mac shows **Can't listen on port 7443** when another program, or a second copy of Dayplan, uses that port. Open **Hub settings**, enter another port from 1024 to 65535 and press Enter. Devices on the same network find the new port by themselves.

A sync server shows a `listen:` error and exits. Start it with another `--listen` port.

## The phone doesn't sync in the background

When Dayplan is closed, the phone syncs about every 15 minutes, and only on a working network. Android may batch these runs to save battery, so the gap can be longer. Open the app to sync at once; it syncs live while it is open.

If background syncs never seem to happen:

- check that the hub is reachable (see above);
- check your phone's battery settings: some phones restrict background work for apps unless you allow it.

Sync never shows an Android notification of its own.

## Still stuck?

The Mac writes details to its log file. See [Data and privacy](../reference/data-and-privacy.md) for where it is, and `dayplan sync status` in [Command line](../reference/command-line.md) for the Mac's pairing details.
