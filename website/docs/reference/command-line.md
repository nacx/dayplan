---
title: Command line
description: The dayplan sync commands built into the Mac app, and the make targets you use to install and build Dayplan.
---

You don't need a terminal to use Dayplan. This page is for the few things you can only do, or may prefer to do, from the command line.

## The Mac app's sync commands

The Dayplan app binary doubles as a small command-line tool for sync. It lives inside the app bundle:

```sh
~/Applications/Dayplan.app/Contents/MacOS/dayplan
```

(or `/Applications/Dayplan.app/Contents/MacOS/dayplan` if you installed it there). To type less, add an alias to your shell profile:

```sh
alias dayplan="$HOME/Applications/Dayplan.app/Contents/MacOS/dayplan"
```

The `sync` commands work on the same database as the app: the default one in `~/Library/Application Support/dayplan/`, or the file named by `DAYPLAN_DB` if you set it. They don't open a window. See [Data and privacy](data-and-privacy.md).

| Command | What it does |
|---|---|
| `dayplan sync status` | Shows whether this Mac is paired and how sync is going. |
| `dayplan sync pair …` | Pairs this Mac with a hub or sync server. |
| `dayplan sync unpair` | Forgets the pairing. Your tasks and any changes not yet synced stay on this Mac. |

Run `dayplan sync -h`, or `dayplan sync pair -h`, for the built-in help.

:::tip Use the app when you can
For everyday setup, the **Sync** popover in the app is simpler and does more: **Join an existing hub** takes the whole pairing link, including the sync key. See [Set up sync](../sync/pairing.md).
:::

### dayplan sync status

```sh
dayplan sync status
```

When the Mac isn't paired it prints `paired: no`. Otherwise it prints one line per field:

| Field | Meaning |
|---|---|
| `state` | How the last sync attempt went, for example `not authorized` when the device was removed. |
| `worker` | The hub addresses this Mac tries, in order. |
| `device` | This Mac's device ID on the hub. |
| `fingerprint` | The hub certificate fingerprint this Mac trusts. |
| `last sync` | When this Mac last synced. |
| `last error` | The last error and when it happened, or `none`. |
| `pending` | How many local changes are waiting to go out. |
| `cursor`, `skipped` | Sync bookkeeping, useful in bug reports. |

### dayplan sync pair

```sh
dayplan sync pair --url https://nas.local:7443 --fingerprint 3a7f… --code ABCD-EFGH-…
```

| Flag | Required | What it is |
|---|---|---|
| `--url URL` | yes | The hub's address as `https://host[:port]`. Repeat the flag to give several addresses; they are tried in order. |
| `--fingerprint HEX` | yes | The SHA-256 fingerprint of the hub's certificate. For a sync server, `dayplan-sync fingerprint` prints it. |
| `--code CODE` | no | The setup or pairing code. Without it, the command reads the code from standard input, so it doesn't end up in your shell history. |
| `--name NAME` | no | This Mac's name in the hub's device list. Defaults to the Mac's host name. |

On success it prints `paired as` followed by the device ID and the address it used. It fails with "certificate fingerprint mismatch" if the hub's certificate doesn't match, and with "pairing code refused" if the code expired or was already used. A Mac that is itself the hub can't pair: reset sync in the app first.

### dayplan sync unpair

```sh
dayplan sync unpair
```

Prints `unpaired from` followed by the hub's addresses, or `not paired`. Your tasks stay on the Mac.

## The sync server: dayplan-sync

`dayplan-sync` is a separate program that runs a sync hub on an always-on machine. Its commands (`devices`, `revoke`, `setup-code`, `fingerprint`) and flags are described in [Run a sync server](../sync/sync-server.md).

## Make targets

Dayplan is installed from source. Run these from the folder where you cloned the repository. Setup and prerequisites are in [Install on the Mac](../getting-started/install-mac.md) and [Install on Android](../getting-started/install-android.md).

| Command | What it does |
|---|---|
| `make install` | Builds `Dayplan.app` and copies it to `~/Applications`, quitting a running Dayplan first. Run it again to update after pulling new changes. |
| `make install INSTALL_DIR=/Applications` | The same, for all users of the Mac. |
| `make uninstall` | Quits Dayplan and removes the app. Your tasks stay. Pass the same `INSTALL_DIR` if you used one. |
| `make build-sync` | Builds the standalone sync server into `bin/dayplan-sync`. |
| `make android-install` | Builds the Android app, signs it with your key, installs it on the connected phone (keeping its data) and opens it. Run it again to update. `ANDROID_SERIAL` picks a phone when several are connected. |
| `make android-release` | Only builds the signed app, into `android/app/build/outputs/apk/release/app-release.apk`. |
| `make help` | Lists every target, including the ones for development. |

For development targets such as tests and hot reload, see [Contributing](../contributing.md).
