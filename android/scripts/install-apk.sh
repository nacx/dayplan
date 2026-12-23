#!/usr/bin/env bash
# Copyright 2026 Ignasi Barrera
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# Installs the release APK on the one connected phone (or ANDROID_SERIAL), keeping its data, and
# launches it. make android-install runs it after make android-release.
# Usage: install-apk.sh <app-release.apk>
set -euo pipefail

apk="${1:?usage: install-apk.sh <app-release.apk>}"
adb="${ANDROID_HOME:?set ANDROID_HOME}/platform-tools/adb"

if [ -z "${ANDROID_SERIAL:-}" ]; then
	devices="$("$adb" devices | awk 'NR > 1 && $2 == "device"' | wc -l | tr -d ' ')"
	if [ "$devices" != 1 ]; then
		cat >&2 <<EOF
install-apk: $devices devices connected; connect exactly one phone, or set ANDROID_SERIAL ($adb devices lists them).
  USB:   Settings > Developer options > USB debugging, then accept the prompt on the phone.
  Wi-Fi: Developer options > Wireless debugging > Pair device with pairing code, then
         $adb pair <ip>:<pairing port>   and   $adb connect <ip>:<port>
EOF
		exit 1
	fi
fi

# -r keeps the app's data; never -d: Android refuses a downgrade, and so does this.
if ! out="$("$adb" install -r "$apk" 2>&1)"; then
	echo "$out" >&2
	if echo "$out" | grep -q INSTALL_FAILED_UPDATE_INCOMPATIBLE; then
		cat >&2 <<EOF
install-apk: the installed dev.nacx.dayplan is signed with another key. Uninstall it first:
  $adb uninstall dev.nacx.dayplan
That deletes the phone's local data (and its pairing): pair it again from the Mac afterwards.
EOF
	fi
	exit 1
fi
echo "$out"
"$adb" shell am start -n dev.nacx.dayplan/.shell.MainActivity
