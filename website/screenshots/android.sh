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

# Takes the documentation's Android screenshots from the real app, with the same made-up
# engineering tasks as the Mac shots.
#
#   website/screenshots/android.sh [scene ...]   (from the repo root; `make docs-screenshots-android`)
#
# It needs a running emulator or device (ANDROID_SERIAL picks one) and the debug APK
# (`make android-apk`). It installs the APK, replaces the debug app's database with one written
# by ./seed (through run-as, so only a debuggable build works), sets the time zone to the seed's,
# puts the status bar in demo mode, and drives the app with uiautomator: it matches controls on
# their content description or text. A read-only emulator keeps your AVD untouched:
#
#   emulator -avd <name> -read-only -no-snapshot -no-window
set -euo pipefail

ROOT=$(cd "$(dirname "$0")/../.." && pwd)
OUT="$ROOT/website/static/img/screenshots/android"
APK="$ROOT/android/app/build/outputs/apk/debug/app-debug.apk"
PKG=dev.nacx.dayplan.debug
ACTIVITY=dev.nacx.dayplan.shell.MainActivity
ADB="${ANDROID_HOME:-$HOME/Library/Android/sdk}/platform-tools/adb"
WORK=$(mktemp -d "${TMPDIR:-/tmp}/dayplan-docs-android.XXXXXX")
trap '/bin/rm -rf "$WORK"' EXIT

log() { printf '\033[36m==>\033[0m %s\n' "$*"; }
sh() { "$ADB" shell "$@"; }

prepare() {
	[ -f "$APK" ] || { echo "no $APK: run make android-apk first" >&2; exit 1; }
	"$ADB" wait-for-device
	log "installing the app"
	"$ADB" install -r "$APK" >/dev/null
	log "seeding the database"
	(cd "$ROOT" && go run ./website/screenshots/seed -db "$WORK/seed.db" ${TODAY:+-today "$TODAY"})
	"$ADB" push "$WORK/seed.db" /data/local/tmp/dayplan-docs.db >/dev/null
	sh cmd alarm set-timezone "$(readlink /etc/localtime | sed 's|.*/zoneinfo/||')"
	sh pm grant "$PKG" android.permission.POST_NOTIFICATIONS 2>/dev/null || true
	# A clean status bar: fixed time, full battery and signal, no notifications.
	sh settings put global sysui_demo_allowed 1
	demo enter
	demo clock -e hhmm 0941
	demo battery -e level 100 -e plugged false
	demo network -e wifi show -e level 4 -e fully true -e mobile hide
	demo notifications -e visible false
	# No banners: the seed's reminders may already be due when the shots are taken.
	sh settings put global heads_up_notifications_enabled 0
	demo status -e volume hide -e bluetooth hide -e location hide -e alarm hide -e sync hide \
		-e tty hide -e eri hide -e mute hide -e speakerphone hide -e managed_profile hide
	mkdir -p "$OUT"
}

demo() {
	local cmd=$1
	shift
	sh am broadcast -a com.android.systemui.demo -e command "$cmd" "$@" >/dev/null
}

finish() {
	demo exit
	sh settings put global heads_up_notifications_enabled 1
	sh am force-stop "$PKG"
	# The README's framed phone, from the new Today shots.
	make -C "$ROOT" e2e-deps >/dev/null
	node "$ROOT/website/screenshots/readme-phone.mjs"
	log "readme/android-today-light.png, android-today-dark.png"
}

# launch starts the app on a fresh copy of the seeded database.
launch() {
	sh am force-stop "$PKG"
	sh run-as "$PKG" sh -c "'mkdir -p no_backup && rm -f no_backup/dayplan.db* && cp /data/local/tmp/dayplan-docs.db no_backup/dayplan.db'"
	sh run-as "$PKG" sh -c "'rm -rf shared_prefs files/datastore'" || true
	sh am start -W -n "$PKG/$ACTIVITY" >/dev/null
	wait_for "Answer the vendor security questionnaire"
}

# bounds_of <attr> <value>: the centre of the first node whose attr (text or content-desc)
# starts with value, from a uiautomator dump.
center_of() {
	sh uiautomator dump /data/local/tmp/ui.xml >/dev/null
	sh cat /data/local/tmp/ui.xml | tr '>' '\n' | grep -F "$1=\"$2" | head -1 |
		sed -E 's/.*bounds="\[([0-9]+),([0-9]+)\]\[([0-9]+),([0-9]+)\]".*/\1 \2 \3 \4/' |
		awk '{ printf "%d %d", ($1 + $3) / 2, ($2 + $4) / 2 }'
}

wait_for() {
	for _ in $(seq 1 30); do
		sh uiautomator dump /data/local/tmp/ui.xml >/dev/null
		sh cat /data/local/tmp/ui.xml | grep -qF "$1" && return 0
		sleep 0.5
	done
	echo "timed out waiting for \"$1\"" >&2
	exit 1
}

tap() {
	local at
	at=$(center_of "$1" "$2")
	[ -n "$at" ] || { echo "nothing with $1=\"$2\" on screen" >&2; exit 1; }
	# shellcheck disable=SC2086
	sh input tap $at
	sleep 1
}
tap_text() { tap text "$1"; }
tap_desc() { tap content-desc "$1"; }

theme() {
	case "$1" in
	light) sh cmd uimode night no >/dev/null ;;
	dark) sh cmd uimode night yes >/dev/null ;;
	esac
	sleep 1
}

# unnotify snoozes the app's notifications (a seeded reminder that is already due), so the status
# bar shows no notification icon.
unnotify() {
	local key
	for key in $(sh dumpsys notification --noredact | grep -o "key=0|$PKG|[^ :]*" | sed 's/^key=//' | sort -u); do
		sh cmd notification snooze --for 3600000 "'$key'" >/dev/null || true
	done
}

shoot() {
	unnotify
	sleep 0.8
	"$ADB" exec-out screencap -p >"$OUT/$1.png"
	log "$1.png"
}

# --- scenes: each starts from a fresh launch on today, in Day view ---------------------------

scene_today() { :; }
scene_week() { tap_desc "Week view"; }
scene_month() { tap_desc "Today · "; }
scene_detail() { tap_text "Review the rate limiter design doc"; }
scene_subtasks() { tap_text "Migrate the user service to gRPC"; }
scene_status() {
	tap_text "Fix the race in the session cache"
	tap text "Review"
}
scene_sync() { tap_desc "Sync"; }
scene_filters() {
	tap_desc "Filters"
	tap_text "High"
	tap_text "Blocked"
}
scene_search() {
	tap_desc "Search tasks"
	sh input text "the%sr"
	sleep 1
	sh input keyevent 4 # hide the keyboard; search stays open
	sleep 0.5
}

SCENES=(today week month detail subtasks status sync filters search)

main() {
	prepare
	local want=" $* "
	for name in "${SCENES[@]}"; do
		if [ "$want" != "  " ] && [[ "$want" != *" $name "* ]]; then continue; fi
		for t in light dark; do
			theme "$t"
			launch
			"scene_$name"
			shoot "$name-$t"
		done
	done
	finish
}

main "$@"
