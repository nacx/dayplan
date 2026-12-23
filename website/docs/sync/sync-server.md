---
title: Run a sync server
description: Run the standalone dayplan-sync server on an always-on machine so your devices sync even when your Mac is asleep.
---

When a Mac is the hub, your phone can only sync while that Mac is awake and running Dayplan. If you have a machine that is always on, such as a home server, a NAS or a small cloud VM, you can run the hub there instead with `dayplan-sync`, the standalone sync server.

`dayplan-sync` is the same hub that runs inside the Mac app, as a single command-line program. It stores and forwards changes; it has no planner and no user interface.

:::warning Run it on a machine you trust
Tasks travel to the server over TLS, but the server stores them as plain data. Anyone who can read the server's data directory can read your tasks. See [How sync works](overview.md).
:::

## Build it

`dayplan-sync` is built from the Dayplan repository with Go:

```sh
make build-sync
```

This writes the program to `bin/dayplan-sync`. To build it for another machine, use Go's cross-compiling, for example:

```sh
GOOS=linux GOARCH=amd64 go build -o bin/dayplan-sync ./cmd/dayplan-sync
```

Copy the binary to the server.

## Start the server

```sh
dayplan-sync
```

By default it listens on port 7443 on every network interface and keeps its data in `$XDG_DATA_HOME/dayplan-sync`, or `~/.local/share/dayplan-sync` when `XDG_DATA_HOME` isn't set. It creates the directory, its certificate and its database the first time.

On start it logs the address it listens on, the data directory and its certificate fingerprint. While no device has paired yet, it also prints a setup code and a setup link:

```text
setup code: ABCD-EFGH-…
setup link: dayplan://setup?…
```

It runs until you stop it with Ctrl-C (or a SIGTERM from your service manager). To keep it running across reboots, run it as a service, for example with systemd or launchd.

### Flags

| Flag | Default | What it does |
|---|---|---|
| `--listen ADDR` | `:7443` | The address and port to listen on, such as `:8443` or `192.168.1.20:7443`. |
| `--data DIR` | `$XDG_DATA_HOME/dayplan-sync` or `~/.local/share/dayplan-sync` | Where the server keeps its database and certificate. |
| `--address HOST` | none | An address devices can reach the server at, added to the setup link after the machine's own addresses. Use a host name, `host:port` or an `https://` URL, such as `nas.local` or `sync.example.net:443`. Repeat the flag for several. |
| `--debug` | off | Log more detail. |

The setup link always includes the machine's own network addresses. Add `--address` when devices reach the server by another name, such as a public host name or a port forwarded by your router.

## Connect your first device

The setup link is how the first device joins. It holds the server's address and certificate fingerprint, and the setup code.

1. Copy the `dayplan://setup?…` link from the server's output.
2. On your Mac, open **Sync** › **Join an existing hub**.
3. Paste the link into **Pairing link** and click **Join**.

The first device to join creates the sync key that all your devices share. The setup code works only until a device has paired; after that the server stops printing it.

If you lost the setup link before any device paired, print a new one (this replaces the old code):

```sh
dayplan-sync setup-code --address nas.local
```

`setup-code` takes the same `--data`, `--listen` and `--address` flags as the server, so the link names the right port and addresses.

## Add more devices

Once one Mac has joined, pair every other device from that Mac: **Sync** › **Pair a device**, then scan the QR code with your phone or paste the link on another Mac. See [Set up sync](pairing.md). Pairing links from the Mac work once, for 10 minutes.

When a Mac is joined to a sync server, its Sync popover has no **Devices** or **Hub settings**: you manage devices on the server.

## Manage devices

List the paired devices:

```sh
dayplan-sync devices
```

Each line shows the device ID, its name, when it paired and when it was last seen (or `never`), separated by tabs.

Remove a device, using an ID from that list:

```sh
dayplan-sync revoke 3f1c…
```

The device's access stops at once. It shows "This device was removed from sync" and must pair again to come back.

Print the server's certificate fingerprint, to compare with what a device pinned:

```sh
dayplan-sync fingerprint
```

All three commands take `--data DIR` when the server doesn't use the default directory. They never create a data directory, so a mistyped path fails instead of starting an empty server. Run `dayplan-sync <command> --help` for a command's flags.

## Network and firewall

- Open the server's port (7443 by default, TCP) in the machine's firewall for the networks your devices use.
- Devices on the same local network find the server through the addresses in the link. To sync from outside, forward the port on your router or use a VPN such as Tailscale, and pass the reachable name with `--address` before you create the setup link.
- The connection is always TLS with the server's own certificate. Devices pin its fingerprint when they pair, so you don't need a certificate from a public authority.
- If the port is already in use, the server exits with a `listen:` error. Pick another with `--listen`.

## Back up the server

The data directory holds the server's certificate and its copy of your changes. Every device keeps a full copy of your tasks too, so losing the server doesn't lose tasks. But if you lose the directory, the certificate changes and every device must pair again with a new server.
