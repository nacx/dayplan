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
| AC-1 | Header sync entry, unpaired | JVM `SyncViewModelTest.ac1_unpairedShowsTheChoices`; instrumented `SyncEntryTest.ac1_theEntryOpensTheUnpairedPage`, `SyncScreenTest.ac1_unpairedChoices` |
| AC-2 | Pair by pasting a pairing link | Instrumented `PairingTest.ac2_pairByPastingALink` (`make android-peer`); JVM `SyncViewModelTest.ac2_pairingAPastedLink` |
| AC-3 | Pairing pushes the phone's existing data | Go acceptance `TestAC3_PairingPushesThePhonesData` |
| AC-4 | Pair by scanning | Instrumented `ScanTest.ac4_scanningPairs` (fake camera, `make android-peer`); JVM `QrDecodeTest`, `SyncViewModelTest.ac4_ac5_scannedCodes`; human: scanning the Mac's QR with a phone's camera |
| AC-5 | Scanning a non-dayplan QR | Instrumented `ScanTest.ac5_anotherQrKeepsScanning`; JVM `SyncViewModelTest.ac4_ac5_scannedCodes`, `QrDecodeTest.readsAnyQr` |
| AC-6 | Camera permission denied | Instrumented `CameraDeniedTest` (both denied states); manual (adb, AVD API 37): Scan → system camera dialog → "Don't allow" → "The camera isn't available…" with Paste link. Revoking a granted permission kills the instrumented process, so the real denial isn't automated |
| AC-7 | Camera only while scanning | Instrumented `ScanTest.ac7_cameraOnlyWhileScanning`, `ScanTest.ac4_scanningPairs` (released after a read; no collection before Scan) |
| AC-8 | Pair by tapping a dayplan:// link | Go `TestAC8_ParseLinkShowsTheLinksAddresses`; instrumented `PairingTest.ac8_anOpenedLinkWaitsForPair`; JVM `SyncViewModelTest.ac8_ac9_openedLinks` |
| AC-9 | A link while already paired | Instrumented `PairingTest.ac9_aLinkWhilePaired`; JVM `SyncViewModelTest.ac8_ac9_openedLinks` |
| AC-10 | Setup link makes the phone the first device | Go acceptance `TestAC10_SetupLinkMakesThePhoneTheFirstDevice` |
| AC-11 | Join failures are explained in place | Go `TestAC11_JoinFailuresCarryTheirCodes` (codes); JVM `SyncLabelsTest.joinErrors`, `SyncViewModelTest.ac11_joinFailuresInPlace` (wording, text kept, no join for non-links) |
| AC-12 | Discovery finds a moved hub over NSD | Go `TestAC12_DiscoveryFindsAMovedHub`; JVM `NsdBrowserTest`; human: a phone finds the Mac hub over NSD after its address changed |
| AC-13 | Discovery ignores other workers | Go `TestAC13_DiscoveryIgnoresOtherWorkers`; JVM `NsdBrowserTest.matchesTheFingerprintOnly`, `answersTheMatchingService` |
| AC-14 | Discovery is bounded and only on demand | Go `TestAC14_DiscoveryIsBoundedAndOnDemand`; JVM `NsdBrowserTest` (timeout passed through, no browse without access) |
| AC-15 | Address order | Go acceptance `TestAC15_AddressOrder` |
| AC-16 | Foreground sync | Instrumented `TriggersTest.ac16_foregroundSync` (`make android-peer`); JVM `SyncDriverTest.theLoopFollowsTheForeground` |
| AC-17 | Local writes sync from the foreground | Instrumented `TriggersTest.ac17_localWritesSync` (`make android-peer`) |
| AC-18 | Leaving the foreground stops the live connection | Go `TestAC18_StopSyncEndsTheLiveConnection`; JVM `SyncDriverTest.theLoopFollowsTheForeground` (stop + stream ended in the background) |
| AC-19 | Background periodic sync | Instrumented `BackgroundTest.ac19_aBackgroundRunSyncs` (`TestListenableWorkerBuilder` runs the worker; the real job's WorkInfo: 15 min, CONNECTED); JVM `SyncWorkerTest` |
| AC-20 | Background job lifecycle | Instrumented `BackgroundTest.ac20_theJobFollowsThePairing`; JVM `SyncDriverTest.unpairOrRemovalStops`, `SyncWorkerTest.onlyARemovedDeviceCancelsTheJob`. "Survives a process restart" is WorkManager's persistence (not re-tested) |
| AC-21 | Background run bounded and offline-quiet | Go `TestAC21_SyncNowIsBoundedWhenOffline`; instrumented `BackgroundTest.ac21_aRunIsBoundedWhenTheHubHangs` (peer `/hang`) |
| AC-22 | Unpaired means no network | Go `TestAC22_UnpairedMeansNoNetwork`; JVM `SyncDriverTest.unpairedNeverStarts`, `NsdBrowserTest.withoutAccessItNeverBrowses` |
| AC-23 | Status on the sync screen and header | JVM `SyncLabelsTest.statusLines`, `SyncViewModelTest.ac23_theStatusFollowsTheCore`; instrumented `SyncScreenTest.ac23_*` |
| AC-24 | More than a day failing | JVM `SyncLabelsTest`, `SyncViewModelTest.ac24_aDayOfFailuresNeedsAttention`; instrumented `SyncScreenTest.ac24_attentionMark` (mark + TalkBack "needs attention") |
| AC-25 | Removed from sync | Go `TestAC25_RemovedFromSync`; JVM `SyncViewModelTest.ac25_removedPairsAgain`, `SyncDriverTest.unpairOrRemovalStops`; instrumented `SyncScreenTest.ac25_removed` |
| AC-26 | Sync now | Go `TestAC26_SyncNow`; JVM `SyncViewModelTest.ac26_syncNowRunsOnePass`; instrumented `SyncScreenTest.ac26_syncNowInPlace` |
| AC-27 | Unpair keeps tasks | Go `TestAC27_UnpairKeepsTasks`; JVM `SyncViewModelTest.ac27_unpairConfirmsInPlace`; instrumented `SyncScreenTest.ac27_unpairConfirmsInPlace` |
| AC-28 | Local network access asked when pairing starts (amended at design) | JVM `NsdBrowserTest.askedOnlyOnAndroid17WithoutTheGrant`; manual (adb, AVD API 37): Paste link → system prompt; "Don't allow" → pairing to 10.0.2.2 fails with "…Local network access is off for dayplan." and Allow; Allow → prompt → paired. Android 16 phone asks nothing: human check |
| AC-29 | Opening never waits on sync | Debug StrictMode (penaltyDeath) across every instrumented test; `make android-perf` (TodayPerfTest) paired to a hanging peer at review |
| AC-30 | Debug seed removed | `android/scripts/check-apk.sh` (no seed receiver in the manifest, no Google Play services); manual: the old adb broadcast finds no receiver |
