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

# Builds the signed sideload release APK (dev.nacx.dayplan); make android-release runs it after
# building the AAR. The key is the keystore in DAYPLAN_KEYSTORE (default below), and its password is
# the login Keychain's "dayplan-android-release" item (or DAYPLAN_KEYSTORE_PASSWORD, when set): see
# android/README.md, Release (sideload).
# versionCode is the HEAD commit's time in minutes, so every new commit installs over the last one;
# versionName names the commit. Prints the APK's path last.
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
android="$(cd "$here/.." && pwd)"
keystore="${DAYPLAN_KEYSTORE:-$HOME/Library/Application Support/dayplan/release.jks}"
keychain_item="dayplan-android-release"
apk="$android/app/build/outputs/apk/release/app-release.apk"

setup() {
	echo "release-apk: $1" >&2
	echo "  set it up once: android/README.md, Release (sideload)" >&2
	exit 1
}

[ -f "$keystore" ] || setup "no release key at $keystore"
password="${DAYPLAN_KEYSTORE_PASSWORD:-}"
if [ -z "$password" ]; then
	password="$(security find-generic-password -s "$keychain_item" -w 2>/dev/null)" ||
		setup "no '$keychain_item' password in the login Keychain"
fi
# --check: only check that the key is set up (make runs it before the slow AAR build).
[ "${1:-}" != "--check" ] || exit 0

code=$(($(git log -1 --format=%ct) / 60))
name="0.1.0+$(git rev-parse --short HEAD)"
git diff --quiet HEAD || name="$name-dirty"
echo "release-apk: $name (versionCode $code)"

(cd "$android" && DAYPLAN_KEYSTORE="$keystore" DAYPLAN_KEYSTORE_PASSWORD="$password" \
	./gradlew --console=plain :app:assembleRelease \
	-Pdayplan.versionCode="$code" -Pdayplan.versionName="$name")

"$here/check-apk.sh" "$apk" dev.nacx.dayplan

# Refuse an unsigned or debug-signed APK.
apksigner="$(ls -d "${ANDROID_HOME:?set ANDROID_HOME}"/build-tools/*/apksigner | sort -V | tail -1)"
certs="$("$apksigner" verify --print-certs "$apk")"
if echo "$certs" | grep -q "CN=Android Debug"; then
	echo "release-apk: $apk is signed with the debug key" >&2
	exit 1
fi
echo "$certs" | grep -m1 "certificate DN"
echo "$apk"
