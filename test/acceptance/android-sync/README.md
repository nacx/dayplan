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
| AC-1 | Header sync entry, unpaired | JVM (SyncViewModel) + instrumented (header entry opens the unpaired page) |
| AC-2 | Pair by pasting a pairing link | Instrumented with `make android-peer` |
| AC-3 | Pairing pushes the phone's existing data | Go acceptance `TestAC3_PairingPushesThePhonesData` |
| AC-4 | Pair by scanning | Instrumented (fake `QrSource`); real camera scan of the Mac QR: human check |
| AC-5 | Scanning a non-dayplan QR | JVM (SyncViewModel) + instrumented (fake `QrSource`) |
| AC-6 | Camera permission denied | Instrumented (permission denied via UiAutomator / `pm revoke`) |
| AC-7 | Camera only while scanning | Instrumented (`QrSource` bound only while the viewfinder shows) |
| AC-8 | Pair by tapping a dayplan:// link | Go acceptance `TestAC8_ParseLinkShowsTheLinksAddresses` (ParseLink) + instrumented (VIEW intent, no join until Pair) |
| AC-9 | A link while already paired | JVM (SyncViewModel) + instrumented |
| AC-10 | Setup link makes the phone the first device | Go acceptance `TestAC10_SetupLinkMakesThePhoneTheFirstDevice` |
| AC-11 | Join failures are explained in place | Go acceptance `TestAC11_JoinFailuresCarryTheirCodes` (codes) + JVM (`SyncLabels.joinError` wording, text kept) |
| AC-12 | Discovery finds a moved hub over NSD | Go acceptance `TestAC12_DiscoveryFindsAMovedHub` + JVM (`NsdBrowser` matching); real NSD with the Mac hub: human check |
| AC-13 | Discovery ignores other workers | Go acceptance `TestAC13_DiscoveryIgnoresOtherWorkers` + JVM (`NsdBrowser` ignores another `fp`) |
| AC-14 | Discovery is bounded and only on demand | Go acceptance `TestAC14_DiscoveryIsBoundedAndOnDemand` + JVM (`NsdBrowser` timeout and stop) |
| AC-15 | Address order | Go acceptance `TestAC15_AddressOrder` |
| AC-16 | Foreground sync | JVM (SyncDriver) + instrumented with `make android-peer` |
| AC-17 | Local writes sync from the foreground | Instrumented with `make android-peer` |
| AC-18 | Leaving the foreground stops the live connection | Go acceptance `TestAC18_StopSyncEndsTheLiveConnection` + JVM (SyncDriver stops on background) |
| AC-19 | Background periodic sync | Instrumented (`work-testing` `TestDriver`) |
| AC-20 | Background job lifecycle | Instrumented (`work-testing` `TestDriver`) |
| AC-21 | Background run bounded and offline-quiet | Go acceptance `TestAC21_SyncNowIsBoundedWhenOffline` + instrumented (worker result `success`) |
| AC-22 | Unpaired means no network | Go acceptance `TestAC22_UnpairedMeansNoNetwork` + JVM (SyncDriver: no start, no job) |
| AC-23 | Status on the sync screen and header | JVM (SyncLabels, SyncViewModel) + instrumented (header and page) |
| AC-24 | More than a day failing | JVM (SyncLabels, SyncViewModel) + instrumented (attention mark announced) |
| AC-25 | Removed from sync | Go acceptance `TestAC25_RemovedFromSync` + JVM (SyncViewModel, SyncDriver cancels the job) |
| AC-26 | Sync now | Go acceptance `TestAC26_SyncNow` + JVM (SyncViewModel: in progress, a second press joins) |
| AC-27 | Unpair keeps tasks | Go acceptance `TestAC27_UnpairKeepsTasks` + JVM (SyncViewModel: confirm in place, cancel changes nothing) |
| AC-28 | Local network access asked when pairing starts (amended at design) | Instrumented on an API 37 AVD (grant/deny via `pm`); Android 16 phone asks nothing: human check |
| AC-29 | Opening never waits on sync | Instrumented (StrictMode) + `@Perf` budget (`make android-perf`) paired to a hanging peer |
| AC-30 | Debug seed removed | `android/scripts/check-apk.sh` (no seed receiver) + README review |
