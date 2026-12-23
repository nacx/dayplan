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

# Checks a built APK's identity, ABI and backup rules (android-skeleton AC-19, AC-20).
# Usage: check-apk.sh <apk> [applicationId]. The id defaults to the debug build's
# (dev.nacx.dayplan.debug); release-apk.sh passes dev.nacx.dayplan.
# Needs ANDROID_HOME (apkanalyzer) and JAVA_HOME.
set -euo pipefail

apk="${1:?usage: check-apk.sh <apk> [applicationId]}"
want_id="${2:-dev.nacx.dayplan.debug}"
here="$(cd "$(dirname "$0")" && pwd)"
analyzer="${ANDROID_HOME:?set ANDROID_HOME}/cmdline-tools/latest/bin/apkanalyzer"
aapt2="$(ls -d "$ANDROID_HOME"/build-tools/*/aapt2 | sort -V | tail -1)"
resources="$("$aapt2" dump resources "$apk")"
failed=0

# res_file <type/name>: the resource's file in the APK. Release builds shorten resource paths
# (res/xml/backup_rules.xml becomes something like res/Qq.xml), so look it up in the resource table.
res_file() {
	echo "$resources" | awk -v r="$1" '$1 == "resource" && $3 == r { found = 1; next }
		found && /\(file\)/ { print $3; exit }'
}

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
expect "applicationId" "$("$analyzer" manifest application-id "$apk")" "$want_id"
expect "minSdk" "$("$analyzer" manifest min-sdk "$apk")" "26"
expect "label" "$("$analyzer" resources value --config default --name app_name --type string "$apk")" "Dayplan"
contains "the launcher icon" "$("$analyzer" resources xml --file "$(res_file mipmap/ic_launcher)" "$apk")" "<adaptive-icon"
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
rules="$("$analyzer" resources xml --file "$(res_file xml/data_extraction_rules)" "$apk" | tr -d ' \n')"
for section in cloud-backup device-transfer; do
	for domain in root file database sharedpref external; do
		contains "data_extraction_rules <$section>" "$(echo "$rules" | sed -n "s|.*<$section>\(.*\)</$section>.*|\1|p")" "<excludedomain=\"$domain\"path=\".\"/>"
	done
done
legacy="$("$analyzer" resources xml --file "$(res_file xml/backup_rules)" "$apk" | tr -d ' \n')"
for domain in root file database sharedpref external; do
	contains "backup_rules" "$legacy" "<excludedomain=\"$domain\"path=\".\"/>"
done

# android-sync AC-30: the debug-only sample-day seed is gone (the phone syncs real data).
if echo "$manifest" | grep -q 'SeedReceiver'; then
	fail "the manifest still declares the retired seed receiver"
fi

# android-sync: no Google Play services in the app (ADR 0030): the QR scanner is CameraX + ZXing.
classes="$("$analyzer" dex packages "$apk" | awk '{ print $NF }')"
if echo "$classes" | grep -q '^com\.google\.android\.gms'; then
	fail "the APK contains Google Play services classes (com.google.android.gms)"
fi

if [ "$failed" -ne 0 ]; then exit 1; fi
echo "check-apk: ok ($apk)"
