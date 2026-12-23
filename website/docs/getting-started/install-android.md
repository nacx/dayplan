---
title: Install on Android
description: Build the Android app from source, install it on your phone and pair it with your Mac.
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
- A Mac with Dayplan installed, to sync with.

## Build the app

The app is built from source on the Mac, with Android Studio's tools.

1. Install [Android Studio](https://developer.android.com/studio). It brings the JDK and the
   Android SDK.
2. Install the NDK, the platform and the build tools the app needs:

   ```bash
   sdkmanager "ndk;30.0.16248370" "platforms;android-37.2" "build-tools;37.0.0"
   ```

3. Point the build at them:

   ```bash
   export JAVA_HOME="/Applications/Android Studio.app/Contents/jbr/Contents/Home"
   export ANDROID_HOME=~/Library/Android/sdk
   export ANDROID_NDK_HOME=$ANDROID_HOME/ndk/30.0.16248370
   ```

4. From the `dayplan` folder, build the app:

   ```bash
   make android-apk
   ```

   The app is written to `android/app/build/outputs/apk/debug/app-debug.apk`.

## Install it on your phone

1. On the phone, turn on **Developer options** and **USB debugging**.
2. Connect the phone to the Mac with a cable, and accept the prompt on the phone.
3. Install the app:

   ```bash
   adb install -r android/app/build/outputs/apk/debug/app-debug.apk
   ```

Dayplan appears in the app drawer.

## Connect it to your Mac

A fresh install has no tasks. Pair it with your Mac to get them:

1. On the Mac, open the sync menu in the bottom-right corner of the window, choose **Make this Mac
   the hub**, then **Pair a device**. A QR code appears.
2. On the phone, tap the sync glyph at the top right of the Today screen, then **Scan QR code**,
   and point the camera at the code.

The phone downloads your tasks, and from then on both stay in step.
[Set up sync](../sync/pairing.md) explains each step and the other ways to pair.
