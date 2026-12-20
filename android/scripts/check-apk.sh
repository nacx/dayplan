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

# Checks the built debug APK's identity, ABI and backup rules (android-skeleton AC-19, AC-20).
# Usage: check-apk.sh <app-debug.apk>. Needs ANDROID_HOME (apkanalyzer) and JAVA_HOME.
set -euo pipefail

apk="${1:?usage: check-apk.sh <app-debug.apk>}"
here="$(cd "$(dirname "$0")" && pwd)"
analyzer="${ANDROID_HOME:?set ANDROID_HOME}/cmdline-tools/latest/bin/apkanalyzer"
failed=0

fail() {
	echo "check-apk: $*" >&2
	failed=1
}

expect() { # expect <what> <got> <want>
	if [ "$2" != "$3" ]; then fail "$1 is '$2', want '$3'"; fi
}

contains() { # contains <what> <text> <needle>
	case "$2" in
	*"$3"*) ;;
	*) fail "$1 lacks '$3'" ;;
	esac
}

# AC-20: identity and ABI.
expect "applicationId" "$("$analyzer" manifest application-id "$apk")" "dev.nacx.dayplan.debug"
expect "minSdk" "$("$analyzer" manifest min-sdk "$apk")" "26"
expect "label" "$("$analyzer" resources value --config default --name app_name --type string "$apk")" "dayplan"
contains "the launcher icon" "$("$analyzer" resources xml --file res/mipmap-anydpi-v26/ic_launcher.xml "$apk")" "<adaptive-icon"
abis="$(unzip -l "$apk" | awk '$4 ~ /^lib\// { split($4, p, "/"); print p[2] }' | sort -u | tr '\n' ' ')"
expect "native ABIs" "$abis" "arm64-v8a "
# The release variant keeps the permanent identity: debug only adds the suffix.
grep -q 'applicationId = "dev.nacx.dayplan"' "$here/../app/build.gradle.kts" ||
	fail "app/build.gradle.kts doesn't set applicationId dev.nacx.dayplan"

# AC-19: no backup, no device transfer of the replica.
manifest="$("$analyzer" manifest print "$apk")"
contains "the manifest" "$manifest" 'android:allowBackup="false"'
contains "the manifest" "$manifest" 'android:dataExtractionRules='
contains "the manifest" "$manifest" 'android:fullBackupContent='
rules="$("$analyzer" resources xml --file res/xml/data_extraction_rules.xml "$apk" | tr -d ' \n')"
for section in cloud-backup device-transfer; do
	for domain in root file database sharedpref external; do
		contains "data_extraction_rules <$section>" "$(echo "$rules" | sed -n "s|.*<$section>\(.*\)</$section>.*|\1|p")" "<excludedomain=\"$domain\"path=\".\"/>"
	done
done
legacy="$("$analyzer" resources xml --file res/xml/backup_rules.xml "$apk" | tr -d ' \n')"
for domain in root file database sharedpref external; do
	contains "backup_rules" "$legacy" "<excludedomain=\"$domain\"path=\".\"/>"
done

# The sample-day seed (AC-21) is debug-only: the debug APK's receiver needs DUMP (only the adb shell
# holds it), and the main source set (all a release build has) never mentions it.
contains "the debug manifest's seed receiver" "$(echo "$manifest" | tr -d ' \n' | grep -o '<receiver[^>]*SeedReceiver[^>]*>' || true)" 'android:permission="android.permission.DUMP"'
if grep -rq "SeedReceiver\|dev\.nacx\.dayplan\.debug" "$here/../app/src/main"; then
	fail "the main source set mentions the debug seed (release builds must not have it)"
fi

# android-sync: no Google Play services in the app (ADR 0030): the QR scanner is CameraX + ZXing.
classes="$("$analyzer" dex packages "$apk" | awk '{ print $NF }')"
if echo "$classes" | grep -q '^com\.google\.android\.gms'; then
	fail "the APK contains Google Play services classes (com.google.android.gms)"
fi

if [ "$failed" -ne 0 ]; then exit 1; fi
echo "check-apk: ok ($apk)"
