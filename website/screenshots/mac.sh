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

# Takes the documentation's Mac screenshots from the real app, with made-up engineering tasks.
#
#   website/screenshots/mac.sh [scene ...]     (from the repo root; `make docs-screenshots-mac`)
#
# It builds the app, copies the bundle under its own bundle id (dev.nacx.dayplan.docs), so your
# installed Dayplan, its data and its preferences are never touched, and runs it against a
# database written by ./seed. Every scene starts from a fresh copy of that database and fresh
# WebKit storage, sets the theme, drives the app with keys and the accessibility tree (ax.swift),
# and captures the window with its shadow. When a Retina display is connected, the window is
# moved there so the shots are 2x.
#
# It needs the Accessibility permission for the terminal that runs it. Keys go to the app's
# process only; each capture briefly brings its window forward.
set -euo pipefail

ROOT=$(cd "$(dirname "$0")/../.." && pwd)
OUT="$ROOT/website/static/img/screenshots/mac"
BUNDLE_ID=dev.nacx.dayplan.docs
PID=""

# Each scene runs in its own process (`mac.sh --scene <name> <theme> <w> <h>`), so a failed step
# stops only that attempt, and the scene gets one retry. WORK is shared with them.
if [ "${1:-}" != "--scene" ]; then
	WORK=$(mktemp -d "${TMPDIR:-/tmp}/dayplan-docs-shots.XXXXXX")
	export WORK
	trap '/bin/rm -rf "$WORK"' EXIT
fi
APP="$WORK/DayplanDocs.app"
AX="$WORK/ax"

log() { printf '\033[36m==>\033[0m %s\n' "$*"; }

prepare() {
	log "building the app"
	make -C "$ROOT" build >/dev/null
	ditto "$ROOT/bin/Dayplan.app" "$APP"
	/usr/libexec/PlistBuddy -c "Set :CFBundleIdentifier $BUNDLE_ID" "$APP/Contents/Info.plist"
	codesign --force --deep --sign - "$APP" 2>/dev/null
	swiftc -O "$ROOT/website/screenshots/ax.swift" -o "$AX"
	log "seeding the database"
	(cd "$ROOT" && go run ./website/screenshots/seed -db "$WORK/seed.db" ${TODAY:+-today "$TODAY"})
	mkdir -p "$OUT"
}

# launch starts the app on a fresh database and fresh WebKit storage, and waits for the UI.
launch() {
	stop
	/bin/rm -rf "$HOME/Library/WebKit/$BUNDLE_ID" "$HOME/Library/Caches/$BUNDLE_ID"
	/bin/rm -f "$WORK"/run.db* "$WORK/run.log"
	/bin/cp -f "$WORK/seed.db" "$WORK/run.db"
	DAYPLAN_DB="$WORK/run.db" DAYPLAN_LOG="$WORK/run.log" "$APP/Contents/MacOS/dayplan" >/dev/null 2>&1 &
	PID=$!
	for _ in $(seq 1 100); do
		grep -q 'ui ready' "$WORK/run.log" 2>/dev/null && break
		sleep 0.1
	done
	grep -q 'ui ready' "$WORK/run.log" || { echo "the app did not start, see $WORK/run.log" >&2; exit 1; }
	if grep -q 'ui error' "$WORK/run.log"; then
		echo "the app reported a UI error:" >&2
		grep 'ui error' "$WORK/run.log" >&2
		exit 1
	fi
}

stop() {
	if [ -n "$PID" ]; then
		kill "$PID" 2>/dev/null || true
		wait "$PID" 2>/dev/null || true
		PID=""
	fi
}

# frame <w> <h>: size the window on the main display, where its accessibility tree is reachable.
# The app sizes its own window for the week and month views when they open.
frame() {
	"$AX" "$PID" frame 80 80 "$1" "$2"
	sleep 0.3
}

# retina moves the window to a Retina display, if there is one, for a 2x capture. The window's
# accessibility tree may be out of reach there (a display in another Space), but keys still work.
retina() {
	local at
	at=$("$AX" 0 retina)
	[ -n "$at" ] || return 0
	# shellcheck disable=SC2086
	"$AX" "$PID" move $at
	sleep 0.8
}

press() { "$AX" "$PID" press "$1"; sleep 0.35; }

# Keys are posted to the app's process only (ax key/type), never to the app that has focus, so
# nothing leaks into your other windows while this runs.
key() { "$AX" "$PID" key "$@"; sleep 0.3; }
type() { "$AX" "$PID" type "$1"; sleep 0.3; }
down() { local n=$1; while [ "$n" -gt 0 ]; do type j; n=$((n - 1)); done; }
esc() { key 53; }
shift_enter() { key 36 shift; }

# unbar moves focus out of the command bar, which has it at launch, so keys reach the app's
# shortcuts instead of typing a task.
unbar() {
	esc
	"$AX" "$PID" focus "Previous day"
	sleep 0.2
}

theme() {
	press "Appearance"
	case "$1" in
	light) press "Light" ;;
	dark) press "Dark" ;;
	esac
	esc
}

shoot() {
	# Bring the window forward for the active look (coloured traffic lights). Activation does not
	# move focus back to the command bar once the app has handled a key.
	osascript -e "tell application \"System Events\" to tell (first process whose unix id is $PID) to set frontmost to true" >/dev/null
	"$AX" "$PID" unhover
	retina
	sleep 0.6 # let popovers and slides settle
	screencapture -x -l "$("$AX" "$PID" window)" "$OUT/$1.png"
	log "$1.png"
}

# --- scenes: each starts from a fresh launch, in list view on today, nothing selected ---------

scene_today() { :; }
scene_notes() {
	down 2 # Review the rate limiter design doc (after the carried-over task)
	shift_enter
}
scene_links() {
	down 9 # Roll out v2.3 to production, blocked by the session cache fix
	shift_enter
}
scene_status() {
	down 6 # Fix the race in the session cache
	type S
}
scene_reminder() {
	down 10 # Write the postmortem
	type r
}
scene_repeat() {
	down 8 # Check the on-call dashboard
	type R
}
scene_link() {
	down 10
	type l
	type "rate"
}
scene_filter() {
	type /
	type "the r"
}
scene_filters() {
	press "Filters" # show the filter strip
	type 3          # high priority
	press "Filter by Blocked"
}
scene_completed() { type h; }
scene_week() {
	type h # show the week's finished work too
	type w
}
scene_month() {
	type h
	type m
}
scene_shortcuts() { type "?"; }
scene_sync() { press "Sync"; }
scene_appearance() { press "Appearance"; }

# name width height (the list's size; week and month size themselves)
SCENES=(
	"today 784 720"
	"notes 784 800"
	"links 784 760"
	"status 784 720"
	"reminder 784 720"
	"repeat 784 720"
	"link 784 720"
	"filter 784 640"
	"filters 784 640"
	"completed 784 760"
	"week 784 720"
	"month 784 720"
	"shortcuts 784 760"
	"sync 784 720"
	"appearance 784 720"
)

# scene <name> <theme> <w> <h>: one capture, from a fresh launch.
scene() {
	trap stop EXIT
	launch
	frame "$3" "$4"
	theme "$2"
	unbar
	"scene_$1"
	shoot "$1-$2"
}

main() {
	prepare
	local want=" $* " failed=""
	for entry in "${SCENES[@]}"; do
		# shellcheck disable=SC2086
		set -- $entry
		local name=$1 w=$2 h=$3
		if [ "$want" != "  " ] && [[ "$want" != *" $name "* ]]; then continue; fi
		for t in light dark; do
			"$0" --scene "$name" "$t" "$w" "$h" ||
				{ log "retrying $name-$t" && "$0" --scene "$name" "$t" "$w" "$h"; } ||
				failed="$failed $name-$t"
		done
	done
	if [ -n "$failed" ]; then
		echo "failed:$failed" >&2
		exit 1
	fi
}

if [ "${1:-}" = "--scene" ]; then
	shift
	scene "$@"
else
	main "$@"
fi
