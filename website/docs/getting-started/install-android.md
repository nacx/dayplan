---
title: Install on Android
description: Build the Android app from source and install it on your phone with one command, then pair it with your Mac.
---

The Android app runs the same core as the Mac app, on the phone, and works offline. It gets its
tasks by syncing with your Mac.

<Phones>
  <Phone name="today" alt="Today's tasks on Android" />
  <Phone name="detail" alt="A task's detail page on Android" />
</Phones>

## Requirements

- A phone with **Android 8.0** or later and a **64-bit ARM** processor (almost every phone sold in
  recent years).
- A Mac with Dayplan installed, to build the app and to sync with.

## Set up the Mac, once

1. Install [Android Studio](https://developer.android.com/studio). It brings the JDK and the
   Android SDK.
2. Install the NDK, the platform and the build tools the app needs:

   ```bash
   sdkmanager "ndk;30.0.16248370" "platforms;android-37.2" "build-tools;37.0.0"
   ```

3. Point the build at them (add these lines to your shell profile to keep them):

   ```bash
   export JAVA_HOME="/Applications/Android Studio.app/Contents/jbr/Contents/Home"
   export ANDROID_HOME=~/Library/Android/sdk
   export ANDROID_NDK_HOME=$ANDROID_HOME/ndk/30.0.16248370
   ```

4. Create your signing key. Android only installs signed apps, and only lets an update replace the
   installed app when both are signed with the same key. The key stays on your Mac, in
   `~/Library/Application Support/dayplan/`, and its password goes in your login Keychain:

   ```bash
   mkdir -p ~/Library/Application\ Support/dayplan
   # Choose a strong password; this asks for it and stores it in the Keychain:
   security add-generic-password -a "$USER" -s dayplan-android-release -w
   # Create the key, entering the same password when asked:
   "$JAVA_HOME/bin/keytool" -genkeypair -v \
     -keystore ~/Library/Application\ Support/dayplan/release.jks \
     -storetype PKCS12 -alias dayplan -keyalg RSA -keysize 4096 -validity 10000 \
     -dname "CN=Dayplan"
   chmod 600 ~/Library/Application\ Support/dayplan/release.jks
   ```

   The first build asks to read the Keychain item: choose **Always Allow**.

:::warning Back up the key
Save `release.jks` and its password in your password manager. If you lose either, no new build can
update the app on your phone: you would have to uninstall it, install it again and pair it again.
Your tasks come back through sync, but changes the phone hadn't synced yet are lost.
:::

## Connect the phone, once

On the phone, turn on **Developer options**: open **Settings › About phone** and tap **Build
number** seven times. Then connect it in one of two ways:

- **USB:** in **Developer options**, turn on **USB debugging**, plug the phone into the Mac and
  accept the prompt on the phone.
- **Wi-Fi:** in **Developer options › Wireless debugging**, choose **Pair device with pairing
  code**, then on the Mac run the two commands below with the address and ports the phone shows
  (`adb` is in `$ANDROID_HOME/platform-tools`):

  ```bash
  adb pair <ip>:<pairing port>
  adb connect <ip>:<port>
  ```

## Install

From the `dayplan` folder:

```bash
make android-install
```

This builds the app, signs it with your key, installs it on the phone and opens it. If more than
one phone or emulator is connected, choose one with `ANDROID_SERIAL=<serial> make android-install`
(`adb devices` lists them).

**To update**, pull the latest changes and run `make android-install` again. Each build installs
over the last one and keeps the phone's tasks and pairing. **Settings › Apps › Dayplan** shows
which version is installed.

## Connect it to your Mac

A fresh install has no tasks. Pair it with your Mac to get them:

1. On the Mac, open the sync menu in the bottom-right corner of the window, choose **Make this Mac
   the hub**, then **Pair a device**. A QR code appears.
2. On the phone, tap the sync glyph at the top right of the Today screen, then **Scan QR code**,
   and point the camera at the code.

The phone downloads your tasks, and from then on both stay in step.
[Set up sync](../sync/pairing.md) explains each step and the other ways to pair.
