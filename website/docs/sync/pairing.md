---
title: Set up sync
description: Make a Mac the sync hub, pair your phone and other Macs, and manage or reset the devices that sync.
---

Setting up sync takes two steps: choose a hub, then pair each of your other devices with it. If you haven't read it yet, [How sync works](overview.md) explains what a hub is.

All the sync controls on the Mac live in the **Sync** popover. Open it with the sync button (two arrows) in the corner of the Dayplan window.

<Shot name="sync" alt="The Sync popover with sync off, offering Make this Mac the hub and Join an existing hub" />

## Make this Mac the hub

Pick the Mac that is on most of the time, usually your main one.

1. Open **Sync**.
2. Click **Make this Mac the hub**.

That's it. The Mac starts listening on port 7443 and announces itself on your local network. Other devices sync through it whenever this Mac is awake and Dayplan is running. The window can be closed; only quitting Dayplan stops the hub.

The first time, macOS may ask whether Dayplan can find devices on your local network. Allow it, so your phone can find the Mac.

:::tip Prefer an always-on machine?
If you have a home server or another machine that never sleeps, you can run a standalone sync server there instead of making a Mac the hub. See [Run a sync server](sync-server.md).
:::

## Pair a device

On the hub (or any Mac that already syncs), open **Sync** and click **Pair a device**. Dayplan shows:

- a QR code, with "Scan with dayplan on your phone · expires in 9:41";
- the same code as a pairing link, with a **Copy** button.

The code works **once**, for **10 minutes**. When it expires, the popover says **Code expired**; click **New code** for a fresh one. Pair each device with its own code.

:::warning Share the link only with your own devices
The pairing link holds your sync key. Anyone who uses it within 10 minutes gets a copy of all your tasks. Don't paste it into chats, issues or shared documents.
:::

## Pair your phone

You need the phone and the hub Mac on the same network for the first pairing (unless the hub is reachable another way, such as Tailscale).

1. On the Mac, open **Sync** › **Pair a device**.
2. On the phone, tap the sync glyph at the end of the small line at the top of the Today screen. The Sync page opens.
3. Tap **Scan QR code** and point the camera at the QR code on your Mac. Or tap **Paste link**, paste the link you copied on the Mac, and tap **Pair**.

<Phone name="sync" alt="The Sync page on the phone before pairing, with Scan QR code and Paste link" />

The phone pairs right away and starts syncing. Its tasks and the Mac's tasks are merged, so nothing on either side is lost.

### Permissions the phone asks for

- **Camera**: asked only when you tap **Scan QR code**. If you say no, use **Paste link** instead. If you denied it for good, **Open settings** takes you to Dayplan's settings.
- **Local network** (Android 17 and later): asked when you start pairing. Allow it so the phone can reach your Mac at home. If you deny it, Dayplan can still try addresses outside your local network, such as Tailscale. Earlier Android versions don't ask.

If you open a pairing link from another app on the phone, Dayplan opens the Sync page with the link filled in. Check the hub addresses it shows, then tap **Pair**.

## Join another Mac to a hub

A second Mac joins an existing hub the same way, with a pairing link:

1. On the hub, open **Sync** › **Pair a device** and click **Copy**.
2. Get the link to the other Mac (for example with Universal Clipboard).
3. On the other Mac, open **Sync**, click **Join an existing hub**, paste the link in **Pairing link** and click **Join**.

While you are on this screen, Dayplan lists hubs it finds on the network ("Found on this network: …") as a reminder of which Mac to ask for a link.

A Mac that joined a hub can also show **Pair a device**, so you can pair your phone from either Mac.

## See and remove devices

On the hub, open **Sync** › **Devices**. The list shows this Mac first (marked "this Mac" and "Hub"), then every other device with when it was last seen and when it was paired, for example "Last seen 2 h ago · paired Dec 19".

To remove a device, such as a phone you sold, click **Remove** next to it and confirm. It stops syncing right away and would have to pair again to come back. Its tasks stay on that device.

## Hub settings

On the hub, open **Sync** › **Hub settings**:

| Setting | What it does |
|---|---|
| **Port** | The port the hub listens on, 7443 by default. Use a port from 1024 to 65535 and press Enter. Devices on the same network find the new port by themselves. |
| **Extra addresses for links** | Addresses that new pairing links carry, besides this Mac's own network addresses. Add a host name, `host:port` or an `https://` URL, for example a name your router forwards from outside. Add them before you pair a device. |
| **Stop hub** / **Start hub** | Stops or restarts the hub without turning sync off. While it is stopped, other devices can't sync. |
| **Reset sync…** | Turns this Mac back into a single device. See below. |

## Reset sync or unpair

### On the hub Mac

**Hub settings** › **Reset sync…** makes this Mac stop being the hub and forget its devices. They stop syncing until they pair with a new hub. Your tasks stay on this Mac.

### On a Mac that joined a hub

**Sync** › **Reset sync…** makes this Mac leave the hub and forget the sync key. Your tasks stay on this Mac. To sync again, join with a new pairing link.

### On the phone

On the Sync page, tap **Unpair…**, then **Unpair**. The phone stops syncing and forgets the hub and the sync key. Your tasks stay on the phone.

If the phone was removed from the hub, the Sync page says so and offers **Pair again**.

Having trouble? See [Sync troubleshooting](troubleshooting.md).
