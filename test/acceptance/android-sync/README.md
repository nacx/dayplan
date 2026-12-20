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

# Android sync: acceptance criteria

Every acceptance criterion of the android-sync feature (spec: `.factory/features/android-sync/spec.md`)
and where it is tested:

- **Go acceptance**: this folder (package `androidsync`), the bridge with a fake `NsdDiscoverer` against a
  real worker/hub. Each test function carries a `// AC-n: ...` comment.
- **JVM**: `android/app/src/test/java/dev/nacx/dayplan/sync/` (fake core).
- **Instrumented**: `android/app/src/androidTest/java/dev/nacx/dayplan/sync/` (`make android-test-device`,
  with `make android-peer` running for the end-to-end ones).
- **Human check**: on a real phone with the Mac hub.

| AC | Name | Tested in |
|---|---|---|
| AC-1 | Header sync entry, unpaired | to be filled by the tests |
| AC-2 | Pair by pasting a pairing link | to be filled by the tests |
| AC-3 | Pairing pushes the phone's existing data | to be filled by the tests |
| AC-4 | Pair by scanning | to be filled by the tests |
| AC-5 | Scanning a non-dayplan QR | to be filled by the tests |
| AC-6 | Camera permission denied | to be filled by the tests |
| AC-7 | Camera only while scanning | to be filled by the tests |
| AC-8 | Pair by tapping a dayplan:// link | to be filled by the tests |
| AC-9 | A link while already paired | to be filled by the tests |
| AC-10 | Setup link makes the phone the first device | to be filled by the tests |
| AC-11 | Join failures are explained in place | to be filled by the tests |
| AC-12 | Discovery finds a moved hub over NSD | to be filled by the tests |
| AC-13 | Discovery ignores other workers | to be filled by the tests |
| AC-14 | Discovery is bounded and only on demand | to be filled by the tests |
| AC-15 | Address order | to be filled by the tests |
| AC-16 | Foreground sync | to be filled by the tests |
| AC-17 | Local writes sync from the foreground | to be filled by the tests |
| AC-18 | Leaving the foreground stops the live connection | to be filled by the tests |
| AC-19 | Background periodic sync | to be filled by the tests |
| AC-20 | Background job lifecycle | to be filled by the tests |
| AC-21 | Background run bounded and offline-quiet | to be filled by the tests |
| AC-22 | Unpaired means no network | to be filled by the tests |
| AC-23 | Status on the sync screen and header | to be filled by the tests |
| AC-24 | More than a day failing | to be filled by the tests |
| AC-25 | Removed from sync | to be filled by the tests |
| AC-26 | Sync now | to be filled by the tests |
| AC-27 | Unpair keeps tasks | to be filled by the tests |
| AC-28 | Local network access asked when pairing starts (amended at design) | to be filled by the tests |
| AC-29 | Opening never waits on sync | to be filled by the tests |
| AC-30 | Debug seed removed | to be filled by the tests |
