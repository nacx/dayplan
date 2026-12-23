<!--
  Copyright 2026 Ignasi Barrera

  Licensed under the Apache License, Version 2.0 (the "License");
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
-->

# dayplan for Android

The Android app runs the dayplan Go core on the phone. It uses the same generated Connect clients
as the desktop, and opens no TCP port
([ADR 0028](../docs/adr/0028-android-shell.md), [ADR 0038](../docs/adr/0038-android-composition-and-build.md)):

```
Compose UI → generated PlannerService / SyncControlService clients (connect-kotlin, app/gen)
  → BridgeHttpClient → gomobile AAR (mobile/bridge) → Connect handlers → core → SQLite
```

## Layout

- `app/src/main/java/dev/nacx/dayplan/`
  - `core/`: `CoreHolder`, the process's one core. It opens off the main thread, and reopens only
    after a failure. Also `BridgeHttpClient` over a `Transport` seam, and the gomobile adapters
    (`GoTransport`, `GoCore`, `LogcatSink`).
  - `shell/`: the one screen, today's date and the live pending count, with its view model.
  - `ui/theme/`: Material 3 colors mapped from `ui/src/styles/tokens.css`.
- `app/gen/`: Kotlin and Java generated from `api/` by `make gen` (`buf.gen.yaml`). It is committed,
  so never edit it.
- `app/libs/`: the AAR built by `make android-aar`. It is never committed.
- `scripts/check-apk.sh`: identity, ABI and backup checks on the built APK.
- `scripts/release-apk.sh`, `scripts/install-apk.sh`: the signed sideload release and its install on
  a phone (`make android-release`, `make android-install`).

## Prerequisites

- **Android Studio**, for its JDK (JBR) and the SDK, plus NDK r30, platform 37.2 and build tools 37:

  ```sh
  sdkmanager "ndk;30.0.16248370" "platforms;android-37.2" "build-tools;37.0.0"
  ```

- **Go.** gomobile and gobind are pinned in `tools/go.mod`, and make builds gobind into `bin/tools`.
  Nothing is installed globally.
- **The environment:**

  ```sh
  export JAVA_HOME="/Applications/Android Studio.app/Contents/jbr/Contents/Home"
  export ANDROID_HOME=~/Library/Android/sdk ANDROID_NDK_HOME=$ANDROID_HOME/ndk/30.0.16248370
  ```

## Build and test (from the repo root)

| Target | What it does |
|---|---|
| `make android-aar` | The Go core as an Android library (arm64 only) |
| `make android-apk` | The debug APK (`dev.nacx.dayplan.debug`) |
| `make android-test` | The bridge's Go tests, the Android unit tests and the APK checks (CI runs this) |
| `make android-test-device` | The instrumented tests, on a running emulator or device (the sync ones need `make android-peer`) |
| `make android-peer` | The host test peer the instrumented sync tests pair with |
| `make android-perf` | The core's open and first-page budgets with 10,000 tasks (`@Perf` tests) |
| `make android-release` | The signed release APK (`dev.nacx.dayplan`) for sideloading; needs your release key (below) |
| `make android-install` | `android-release`, then installs it on the connected phone, keeping its data, and opens it |

Use an emulator with several cores, such as an arm64 AVD with 4 cores and 4 GB. A one-core AVD makes
every number 10 to 20 times worse than on a phone.

### Sync (pairing, tests, manual checks)

A fresh install has no tasks until it pairs: on the Mac, open Sync › Pair a device, then on the phone
tap the sync glyph at the end of Today's date row and scan the QR code (or paste the link under it).

The instrumented sync tests pair with a host test peer instead of a Mac. Start it before
`make android-test-device` and leave it running:

```sh
make android-peer   # a worker at 10.0.2.2:7543 and its control API on :7544 (a Mac hub keeps 7443)
```

What only a real phone and the Mac hub can check:
- scanning the Mac's QR code with the camera (the emulator's camera shows a virtual scene);
- finding the hub over NSD after its address changed (host mDNS doesn't reach the emulator);
- the local network prompt on Android 17+ (`ACCESS_LOCAL_NETWORK`, asked when pairing starts);
  Android 16 and earlier ask nothing.

### Release (sideload)

`make android-install` builds the release APK, signs it with your own key, installs it on the phone
over USB or Wi-Fi, and opens it. Each build installs over the last one, keeping the phone's data:
its `versionCode` is the commit's time in minutes. App info shows the commit as the version
(`0.1.0+<sha>`, with `-dirty` for uncommitted changes). Nothing in CI signs.

**The key, once per Mac.** It lives outside the repo, in `~/Library/Application Support/dayplan/`
(`DAYPLAN_KEYSTORE` picks another path), and its password lives in the login Keychain:

```sh
mkdir -p ~/Library/Application\ Support/dayplan
# Choose a strong password; this prompts for it and stores it in the Keychain:
security add-generic-password -a "$USER" -s dayplan-android-release -w
# Generate the key, entering the same password when asked (PKCS12: one password for store and key):
"$JAVA_HOME/bin/keytool" -genkeypair -v \
  -keystore ~/Library/Application\ Support/dayplan/release.jks \
  -storetype PKCS12 -alias dayplan -keyalg RSA -keysize 4096 -validity 10000 \
  -dname "CN=Dayplan, O=nacx.dev"
chmod 600 ~/Library/Application\ Support/dayplan/release.jks
```

The first build asks to read the Keychain item: choose Always Allow.

**Back it up now.** Put `release.jks` and its password in your password manager. The Keychain holds
only the password, not the file. To build on another Mac, copy the file and add the Keychain item there.

**If you lose the key or its password,** no new build can update the installed app: Android rejects an
update signed with another key (`make android-install` says so). Generate a new key, uninstall the app
(`adb uninstall dev.nacx.dayplan`), install again and pair it again from the Mac. Tasks come back
through sync; only changes the phone hadn't synced yet are lost. If the app ever goes to Google Play,
this key can become its signing key, so sideloaded installs keep updating; losing it would matter more
then. **If it leaks,** someone could sign an APK that installs over yours, but only by getting it onto
your phone; replace the key the same way.

**The phone.** Turn on Developer options (Settings › About phone › tap Build number seven times), then
either:
- **USB:** Developer options › USB debugging, plug the phone in and accept the prompt;
- **Wi-Fi:** Developer options › Wireless debugging › Pair device with pairing code, then on the Mac
  `adb pair <ip>:<pairing port>` and `adb connect <ip>:<port>` (`adb` is in
  `$ANDROID_HOME/platform-tools`).

With several devices connected, pick one with `ANDROID_SERIAL=<serial> make android-install`.

**First install.** The release is a separate app from the debug (`.debug`) and benchmark (`.bench`)
builds, with its own data. Pair it once from the Mac (Sync › Pair a device), then uninstall the others.

## Rules worth knowing

- **Never call a generated client on the main thread.** connect-kotlin's javalite codec loads
  kotlin-reflect on first use, and that is disk I/O. Debug builds kill the app on any disk or network
  access from the main thread (StrictMode).
- **A failed open is retried when the activity is created again,** for example after backing out and
  reopening the app. A cached process doesn't run `Application.onCreate` again.
- **The replica is never backed up or transferred to another device.** It lives in
  `noBackupFilesDir`, and it holds the sync device token.
- **gomobile passes `[]byte` by reference,** valid only during the call. The Go side copies anything
  it keeps.
