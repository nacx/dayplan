# Review context: round 1 (lean mode)

Built once per round by `factory.py review-round` and shared by every reviewer. Start here: read
`diff.patch` instead of re-running `git diff`, and explore beyond these files only as far as a
finding needs.

- Worktree: `/Users/nacx/src/git-worktrees/dayplan-android-skeleton`
- Diff range for this round: `90f57e58e38a31e15bbe624d7708be7e96ad31fe..9d1fe955a5ad4bddcfadffe9294a5ac59d7a93bb`
- Full feature range: `90f57e58e38a31e15bbe624d7708be7e96ad31fe..9d1fe955a5ad4bddcfadffe9294a5ac59d7a93bb`
- Diff: `/Users/nacx/src/dayplan/.factory/features/android-skeleton/review/round-1/diff.patch` · 380 files, +165605 −26 (excluding generated) · large
- Checks: `/Users/nacx/src/dayplan/.factory/features/android-skeleton/review/round-1/checks.md`
- Round 1 of at most 5

## Commits in range

- 9d1fe95 test(android-skeleton): README rows for the amended AC-4, AC-9 and AC-13
- 32a3048 fix(android-skeleton): show only the reason when the core fails
- 86d33bc docs(android-skeleton): ADR 0038, architecture and the Android README
- d8a6de1 test(android-skeleton): acceptance tests
- c9cf4e5 ci(android-skeleton): android job
- 779d5fe feat(android-skeleton): android-perf target
- a449ad3 feat(android-skeleton): shell screen, theme and packaging
- 63b9531 feat(android-skeleton): kotlin core: transport, holder, application
- 191e414 feat(android-skeleton): bridge sync wiring
- bf5f82b feat(android-skeleton): bridge transport and lifecycle
- 5b51299 feat(android-skeleton): toolchain: AAR and APK from make
- 1f4d28b feat(android-skeleton): contracts

## Changed files

| status | file | lines |
|---|---|---|
| M | `.github/actions/setup/action.yml` | +5 −0 |
| M | `.github/workflows/ci.yml` | +28 −2 |
| M | `.golangci.yml` | +17 −0 |
| M | `Makefile` | +65 −4 |
| A | `android/.gitignore` | +11 −0 |
| A | `android/README.md` | +81 −0 |
| A | `android/app/build.gradle.kts` | +89 −0 |
| A | `android/app/gen/build/buf/validate/AnyRules.java` | +1052 −0 |
| A | `android/app/gen/build/buf/validate/AnyRulesOrBuilder.java` | +174 −0 |
| A | `android/app/gen/build/buf/validate/BoolRules.java` | +706 −0 |
| A | `android/app/gen/build/buf/validate/BoolRulesOrBuilder.java` | +111 −0 |
| A | `android/app/gen/build/buf/validate/BytesRules.java` | +3467 −0 |
| A | `android/app/gen/build/buf/validate/BytesRulesOrBuilder.java` | +652 −0 |
| A | `android/app/gen/build/buf/validate/DoubleRules.java` | +2419 −0 |
| A | `android/app/gen/build/buf/validate/DoubleRulesOrBuilder.java` | +428 −0 |
| A | `android/app/gen/build/buf/validate/DurationRules.java` | +3339 −0 |
| A | `android/app/gen/build/buf/validate/DurationRulesOrBuilder.java` | +415 −0 |
| A | `android/app/gen/build/buf/validate/EnumRules.java` | +1865 −0 |
| A | `android/app/gen/build/buf/validate/EnumRulesOrBuilder.java` | +336 −0 |
| A | `android/app/gen/build/buf/validate/FieldMaskRules.java` | +1974 −0 |
| A | `android/app/gen/build/buf/validate/FieldMaskRulesOrBuilder.java` | +300 −0 |
| A | `android/app/gen/build/buf/validate/FieldPath.java` | +472 −0 |
| A | `android/app/gen/build/buf/validate/FieldPathElement.java` | +1533 −0 |
| A | `android/app/gen/build/buf/validate/FieldPathElementOrBuilder.java` | +251 −0 |
| A | `android/app/gen/build/buf/validate/FieldPathOrBuilder.java` | +38 −0 |
| A | `android/app/gen/build/buf/validate/FieldRules.java` | +4436 −0 |
| A | `android/app/gen/build/buf/validate/FieldRulesOrBuilder.java` | +612 −0 |
| A | `android/app/gen/build/buf/validate/Fixed32Rules.java` | +2306 −0 |
| A | `android/app/gen/build/buf/validate/Fixed32RulesOrBuilder.java` | +407 −0 |
| A | `android/app/gen/build/buf/validate/Fixed64Rules.java` | +2306 −0 |
| A | `android/app/gen/build/buf/validate/Fixed64RulesOrBuilder.java` | +407 −0 |
| A | `android/app/gen/build/buf/validate/FloatRules.java` | +2419 −0 |
| A | `android/app/gen/build/buf/validate/FloatRulesOrBuilder.java` | +428 −0 |
| A | `android/app/gen/build/buf/validate/Ignore.java` | +283 −0 |
| A | `android/app/gen/build/buf/validate/Int32Rules.java` | +2308 −0 |
| A | `android/app/gen/build/buf/validate/Int32RulesOrBuilder.java` | +407 −0 |
| A | `android/app/gen/build/buf/validate/Int64Rules.java` | +2308 −0 |
| A | `android/app/gen/build/buf/validate/Int64RulesOrBuilder.java` | +407 −0 |
| A | `android/app/gen/build/buf/validate/KnownRegex.java` | +122 −0 |
| A | `android/app/gen/build/buf/validate/MapRules.java` | +1117 −0 |
| A | `android/app/gen/build/buf/validate/MapRulesOrBuilder.java` | +180 −0 |
| A | `android/app/gen/build/buf/validate/MessageOneofRule.java` | +567 −0 |
| A | `android/app/gen/build/buf/validate/MessageOneofRuleOrBuilder.java` | +80 −0 |
| A | `android/app/gen/build/buf/validate/MessageRules.java` | +2428 −0 |
| A | `android/app/gen/build/buf/validate/MessageRulesOrBuilder.java` | +317 −0 |
| A | `android/app/gen/build/buf/validate/OneofRules.java` | +402 −0 |
| A | `android/app/gen/build/buf/validate/OneofRulesOrBuilder.java` | +61 −0 |
| A | `android/app/gen/build/buf/validate/PredefinedRules.java` | +767 −0 |
| A | `android/app/gen/build/buf/validate/PredefinedRulesOrBuilder.java` | +77 −0 |
| A | `android/app/gen/build/buf/validate/RepeatedRules.java` | +1053 −0 |
| A | `android/app/gen/build/buf/validate/RepeatedRulesOrBuilder.java` | +182 −0 |
| A | `android/app/gen/build/buf/validate/Rule.java` | +773 −0 |
| A | `android/app/gen/build/buf/validate/RuleOrBuilder.java` | +120 −0 |
| A | `android/app/gen/build/buf/validate/SFixed32Rules.java` | +2306 −0 |
| A | `android/app/gen/build/buf/validate/SFixed32RulesOrBuilder.java` | +407 −0 |
| A | `android/app/gen/build/buf/validate/SFixed64Rules.java` | +2306 −0 |
| A | `android/app/gen/build/buf/validate/SFixed64RulesOrBuilder.java` | +407 −0 |
| A | `android/app/gen/build/buf/validate/SInt32Rules.java` | +2306 −0 |
| A | `android/app/gen/build/buf/validate/SInt32RulesOrBuilder.java` | +407 −0 |
| A | `android/app/gen/build/buf/validate/SInt64Rules.java` | +2306 −0 |
| A | `android/app/gen/build/buf/validate/SInt64RulesOrBuilder.java` | +407 −0 |
| A | `android/app/gen/build/buf/validate/StringRules.java` | +8966 −0 |
| A | `android/app/gen/build/buf/validate/StringRulesOrBuilder.java` | +1828 −0 |
| A | `android/app/gen/build/buf/validate/TimestampRules.java` | +2706 −0 |
| A | `android/app/gen/build/buf/validate/TimestampRulesOrBuilder.java` | +381 −0 |
| A | `android/app/gen/build/buf/validate/UInt32Rules.java` | +2308 −0 |
| A | `android/app/gen/build/buf/validate/UInt32RulesOrBuilder.java` | +407 −0 |
| A | `android/app/gen/build/buf/validate/UInt64Rules.java` | +2308 −0 |
| A | `android/app/gen/build/buf/validate/UInt64RulesOrBuilder.java` | +407 −0 |
| A | `android/app/gen/build/buf/validate/ValidateProto.java` | +121 −0 |
| A | `android/app/gen/build/buf/validate/Violation.java` | +1484 −0 |
| A | `android/app/gen/build/buf/validate/ViolationOrBuilder.java` | +223 −0 |
| A | `android/app/gen/build/buf/validate/Violations.java` | +470 −0 |
| A | `android/app/gen/build/buf/validate/ViolationsOrBuilder.java` | +38 −0 |
| A | `android/app/gen/com/google/api/AnnotationsProto.java` | +40 −0 |
| A | `android/app/gen/com/google/api/CustomHttpPattern.java` | +452 −0 |
| A | `android/app/gen/com/google/api/CustomHttpPatternOrBuilder.java` | +52 −0 |
| A | `android/app/gen/com/google/api/Http.java` | +626 −0 |
| A | `android/app/gen/com/google/api/HttpOrBuilder.java` | +59 −0 |
| A | `android/app/gen/com/google/api/HttpProto.java` | +19 −0 |
| A | `android/app/gen/com/google/api/HttpRule.java` | +2683 −0 |
| A | `android/app/gen/com/google/api/HttpRuleOrBuilder.java` | +305 −0 |
| A | `android/app/gen/com/google/type/Date.java` | +467 −0 |
| A | `android/app/gen/com/google/type/DateOrBuilder.java` | +46 −0 |
| A | `android/app/gen/com/google/type/DateProto.java` | +19 −0 |
| A | `android/app/gen/com/google/type/DayOfWeek.java` | +219 −0 |
| A | `android/app/gen/com/google/type/DayOfWeekProto.java` | +19 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/CreatePairingCodeRequest.java` | +174 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/CreatePairingCodeRequestOrBuilder.java` | +12 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/CreatePairingCodeResponse.java` | +455 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/CreatePairingCodeResponseOrBuilder.java` | +51 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/PairRequest.java` | +462 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/PairRequestOrBuilder.java` | +54 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/PairResponse.java` | +452 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/PairResponseOrBuilder.java` | +52 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/PullRequest.java` | +340 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/PullRequestOrBuilder.java` | +33 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/PullResponse.java` | +631 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/PullResponseOrBuilder.java` | +59 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/PushRequest.java` | +466 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/PushRequestOrBuilder.java` | +38 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/PushResponse.java` | +254 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/PushResponseOrBuilder.java` | +22 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/Record.java` | +1049 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/RecordOrBuilder.java` | +131 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/Stamp.java` | +472 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/StampOrBuilder.java` | +52 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/SyncProto.java` | +19 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/SyncServiceClient.kt` | +127 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/SyncServiceClientInterface.kt` | +70 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/WatchRequest.java` | +174 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/WatchRequestOrBuilder.java` | +12 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/WatchResponse.java` | +334 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/sync/v1/WatchResponseOrBuilder.java` | +32 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/AddTaskRequest.java` | +1228 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/AddTaskRequestOrBuilder.java` | +168 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/AddTaskResponse.java` | +710 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/AddTaskResponseOrBuilder.java` | +70 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/BecomeHubRequest.java` | +174 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/BecomeHubRequestOrBuilder.java` | +12 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/BecomeHubResponse.java` | +316 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/BecomeHubResponseOrBuilder.java` | +31 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/ClearReminderRequest.java` | +452 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/ClearReminderRequestOrBuilder.java` | +52 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/ClearReminderResponse.java` | +687 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/ClearReminderResponseOrBuilder.java` | +67 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/CompleteTaskRequest.java` | +452 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/CompleteTaskRequestOrBuilder.java` | +52 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/CompleteTaskResponse.java` | +1093 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/CompleteTaskResponseOrBuilder.java` | +108 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/CreatePairingLinkRequest.java` | +174 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/CreatePairingLinkRequestOrBuilder.java` | +12 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/CreatePairingLinkResponse.java` | +799 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/CreatePairingLinkResponseOrBuilder.java` | +103 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/DeleteTaskRequest.java` | +452 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/DeleteTaskRequestOrBuilder.java` | +52 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/DeleteTaskResponse.java` | +1142 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/DeleteTaskResponseOrBuilder.java` | +121 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/DiscoveredWorker.java` | +462 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/DiscoveredWorkerOrBuilder.java` | +54 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/DueReminder.java` | +811 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/DueReminderOrBuilder.java` | +100 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/GetPendingCountRequest.java` | +174 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/GetPendingCountRequestOrBuilder.java` | +12 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/GetPendingCountResponse.java` | +254 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/GetPendingCountResponseOrBuilder.java` | +22 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/GetSnapshotRequest.java` | +683 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/GetSnapshotRequestOrBuilder.java` | +82 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/GetSnapshotResponse.java` | +1335 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/GetSnapshotResponseOrBuilder.java` | +129 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/GetSyncStatusRequest.java` | +174 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/GetSyncStatusRequestOrBuilder.java` | +12 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/GetSyncStatusResponse.java` | +316 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/GetSyncStatusResponseOrBuilder.java` | +31 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/HubStatus.java` | +1185 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/HubStatusOrBuilder.java` | +157 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/JoinWorkerRequest.java` | +323 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/JoinWorkerRequestOrBuilder.java` | +34 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/JoinWorkerResponse.java` | +316 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/JoinWorkerResponseOrBuilder.java` | +31 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/LinkCandidate.java` | +419 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/LinkCandidateOrBuilder.java` | +45 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/LinkKind.java` | +135 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/LinkRole.java` | +168 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/LinkTasksRequest.java` | +721 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/LinkTasksRequestOrBuilder.java` | +91 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/LinkTasksResponse.java` | +883 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/LinkTasksResponseOrBuilder.java` | +80 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/ListSyncDevicesRequest.java` | +393 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/ListSyncDevicesRequestOrBuilder.java` | +42 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/ListSyncDevicesResponse.java` | +605 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/ListSyncDevicesResponseOrBuilder.java` | +58 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/MoveTaskRequest.java` | +1235 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/MoveTaskRequestOrBuilder.java` | +174 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/MoveTaskResponse.java` | +1070 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/MoveTaskResponseOrBuilder.java` | +105 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/NestTaskRequest.java` | +590 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/NestTaskRequestOrBuilder.java` | +72 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/NestTaskResponse.java` | +1047 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/NestTaskResponseOrBuilder.java` | +102 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/Phase.java` | +223 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/PlannerProto.java` | +19 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/PlannerServiceClient.kt` | +650 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/PlannerServiceClientInterface.kt` | +355 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/Priority.java` | +151 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/Recurrence.java` | +2821 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/RecurrenceOrBuilder.java` | +128 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/RedoRequest.java` | +313 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/RedoRequestOrBuilder.java` | +32 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/RedoResponse.java` | +1401 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/RedoResponseOrBuilder.java` | +162 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/ResetSyncRequest.java` | +174 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/ResetSyncRequestOrBuilder.java` | +12 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/ResetSyncResponse.java` | +316 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/ResetSyncResponseOrBuilder.java` | +31 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/RevokeSyncDeviceRequest.java` | +313 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/RevokeSyncDeviceRequestOrBuilder.java` | +32 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/RevokeSyncDeviceResponse.java` | +174 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/RevokeSyncDeviceResponseOrBuilder.java` | +12 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SearchLinkCandidatesRequest.java` | +688 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SearchLinkCandidatesRequestOrBuilder.java` | +84 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SearchLinkCandidatesResponse.java` | +466 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SearchLinkCandidatesResponseOrBuilder.java` | +38 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/Series.java` | +605 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SeriesOrBuilder.java` | +72 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetCollapsedRequest.java` | +565 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetCollapsedRequestOrBuilder.java` | +73 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetCollapsedResponse.java` | +710 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetCollapsedResponseOrBuilder.java` | +70 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetHubAddressesRequest.java` | +452 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetHubAddressesRequestOrBuilder.java` | +57 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetHubAddressesResponse.java` | +316 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetHubAddressesResponseOrBuilder.java` | +31 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetHubPortRequest.java` | +254 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetHubPortRequestOrBuilder.java` | +22 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetHubPortResponse.java` | +316 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetHubPortResponseOrBuilder.java` | +31 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetPhaseRequest.java` | +771 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetPhaseRequestOrBuilder.java` | +106 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetPhaseResponse.java` | +1099 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetPhaseResponseOrBuilder.java` | +109 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetPriorityRequest.java` | +621 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetPriorityRequestOrBuilder.java` | +83 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetPriorityResponse.java` | +710 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetPriorityResponseOrBuilder.java` | +70 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetRecurrenceRequest.java` | +761 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetRecurrenceRequestOrBuilder.java` | +97 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetRecurrenceResponse.java` | +710 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetRecurrenceResponseOrBuilder.java` | +70 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetReminderRequest.java` | +604 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetReminderRequestOrBuilder.java` | +73 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetReminderResponse.java` | +687 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetReminderResponseOrBuilder.java` | +67 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetStatusNoteRequest.java` | +628 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetStatusNoteRequestOrBuilder.java` | +84 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetStatusNoteResponse.java` | +710 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetStatusNoteResponseOrBuilder.java` | +70 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StartHubRequest.java` | +174 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StartHubRequestOrBuilder.java` | +12 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StartHubResponse.java` | +316 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StartHubResponseOrBuilder.java` | +31 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StartTaskRequest.java` | +452 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StartTaskRequestOrBuilder.java` | +52 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StartTaskResponse.java` | +1070 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StartTaskResponseOrBuilder.java` | +105 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StopHubRequest.java` | +174 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StopHubRequestOrBuilder.java` | +12 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StopHubResponse.java` | +316 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StopHubResponseOrBuilder.java` | +31 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StopRecurrenceRequest.java` | +452 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StopRecurrenceRequestOrBuilder.java` | +52 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StopRecurrenceResponse.java` | +655 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StopRecurrenceResponseOrBuilder.java` | +82 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StopTaskRequest.java` | +452 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StopTaskRequestOrBuilder.java` | +52 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StopTaskResponse.java` | +1070 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StopTaskResponseOrBuilder.java` | +105 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SyncControlProto.java` | +19 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SyncControlServiceClient.kt` | +267 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SyncControlServiceClientInterface.kt` | +126 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SyncDevice.java` | +811 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SyncDeviceOrBuilder.java` | +100 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SyncRole.java` | +151 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SyncState.java` | +168 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SyncStatus.java` | +1388 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SyncStatusOrBuilder.java` | +179 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/Task.java` | +3013 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/TaskLink.java` | +445 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/TaskLinkOrBuilder.java` | +51 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/TaskOrBuilder.java` | +400 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UncompleteTaskRequest.java` | +452 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UncompleteTaskRequestOrBuilder.java` | +52 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UncompleteTaskResponse.java` | +1070 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UncompleteTaskResponseOrBuilder.java` | +105 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UndoRequest.java` | +313 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UndoRequestOrBuilder.java` | +32 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UndoResponse.java` | +1401 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UndoResponseOrBuilder.java` | +162 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UnlinkTasksRequest.java` | +590 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UnlinkTasksRequestOrBuilder.java` | +72 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UnlinkTasksResponse.java` | +860 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UnlinkTasksResponseOrBuilder.java` | +77 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UnnestTaskRequest.java` | +452 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UnnestTaskRequestOrBuilder.java` | +52 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UnnestTaskResponse.java` | +1024 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UnnestTaskResponseOrBuilder.java` | +99 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UpdateTaskRequest.java` | +742 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UpdateTaskRequestOrBuilder.java` | +92 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UpdateTaskResponse.java` | +710 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UpdateTaskResponseOrBuilder.java` | +70 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchChangesRequest.java` | +174 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchChangesRequestOrBuilder.java` | +12 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchChangesResponse.java` | +1549 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchChangesResponseOrBuilder.java` | +184 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchDiscoveredWorkersRequest.java` | +174 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchDiscoveredWorkersRequestOrBuilder.java` | +12 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchDiscoveredWorkersResponse.java` | +605 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchDiscoveredWorkersResponseOrBuilder.java` | +58 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchNextReminderRequest.java` | +174 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchNextReminderRequestOrBuilder.java` | +12 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchNextReminderResponse.java` | +316 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchNextReminderResponseOrBuilder.java` | +31 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchPendingCountRequest.java` | +174 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchPendingCountRequestOrBuilder.java` | +12 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchPendingCountResponse.java` | +254 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchPendingCountResponseOrBuilder.java` | +22 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchRemindersRequest.java` | +174 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchRemindersRequestOrBuilder.java` | +12 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchRemindersResponse.java` | +327 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchRemindersResponseOrBuilder.java` | +33 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchSyncStatusRequest.java` | +174 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchSyncStatusRequestOrBuilder.java` | +12 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchSyncStatusResponse.java` | +316 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchSyncStatusResponseOrBuilder.java` | +31 −0 |
| A | `android/app/src/androidTest/java/dev/nacx/dayplan/CorePerfTest.kt` | +127 −0 |
| A | `android/app/src/androidTest/java/dev/nacx/dayplan/GeneratedClientTest.kt` | +100 −0 |
| A | `android/app/src/androidTest/java/dev/nacx/dayplan/OneCoreTest.kt` | +87 −0 |
| A | `android/app/src/androidTest/java/dev/nacx/dayplan/Perf.kt` | +25 −0 |
| A | `android/app/src/androidTest/java/dev/nacx/dayplan/ShellTest.kt` | +136 −0 |
| A | `android/app/src/androidTest/java/dev/nacx/dayplan/TestSupport.kt` | +159 −0 |
| A | `android/app/src/androidTest/java/dev/nacx/dayplan/ThemeTest.kt` | +115 −0 |
| A | `android/app/src/main/AndroidManifest.xml` | +42 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/DayplanApp.kt` | +52 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/core/BridgeHttpClient.kt` | +162 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/core/CoreHandle.kt` | +34 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/core/CoreHolder.kt` | +102 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/core/CoreState.kt` | +35 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/core/GoCore.kt` | +36 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/core/GoTransport.kt` | +42 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/core/LogcatSink.kt` | +39 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/core/Transport.kt` | +44 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/shell/MainActivity.kt` | +53 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/shell/ShellScreen.kt` | +93 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/shell/ShellViewModel.kt` | +97 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/ui/theme/Color.kt` | +59 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/ui/theme/Theme.kt` | +29 −0 |
| A | `android/app/src/main/res/drawable/ic_launcher_background.xml` | +39 −0 |
| A | `android/app/src/main/res/drawable/ic_launcher_foreground.xml` | +42 −0 |
| A | `android/app/src/main/res/drawable/ic_launcher_monochrome.xml` | +29 −0 |
| A | `android/app/src/main/res/mipmap-anydpi-v26/ic_launcher.xml` | +22 −0 |
| A | `android/app/src/main/res/mipmap-anydpi-v26/ic_launcher_round.xml` | +22 −0 |
| A | `android/app/src/main/res/values-night/themes.xml` | +23 −0 |
| A | `android/app/src/main/res/values/strings.xml` | +26 −0 |
| A | `android/app/src/main/res/values/themes.xml` | +24 −0 |
| A | `android/app/src/main/res/xml/backup_rules.xml` | +26 −0 |
| A | `android/app/src/main/res/xml/data_extraction_rules.xml` | +34 −0 |
| A | `android/app/src/test/java/dev/nacx/dayplan/core/BridgeHttpClientTest.kt` | +122 −0 |
| A | `android/app/src/test/java/dev/nacx/dayplan/core/CoreHolderTest.kt` | +88 −0 |
| A | `android/app/src/test/java/dev/nacx/dayplan/core/Fakes.kt` | +71 −0 |
| A | `android/app/src/test/java/dev/nacx/dayplan/shell/ShellViewModelTest.kt` | +140 −0 |
| A | `android/buf.gen.yaml` | +39 −0 (generated) |
| A | `android/build.gradle.kts` | +22 −0 |
| A | `android/gradle.properties` | +2 −0 |
| A | `android/gradle/wrapper/gradle-wrapper.jar` | +- −- |
| A | `android/gradle/wrapper/gradle-wrapper.properties` | +10 −0 |
| A | `android/gradlew` | +248 −0 |
| A | `android/gradlew.bat` | +112 −0 |
| A | `android/scripts/check-apk.sh` | +69 −0 |
| A | `android/settings.gradle.kts` | +32 −0 |
| M | `docs/adr/0012-go-tool-modules.md` | +3 −1 |
| M | `docs/adr/0028-android-shell.md` | +4 −1 |
| M | `docs/adr/0036-hub-mode-and-sync-control.md` | +3 −1 |
| A | `docs/adr/0038-android-composition-and-build.md` | +123 −0 |
| M | `docs/architecture.md` | +8 −5 |
| M | `go.mod` | +7 −3 |
| M | `go.sum` | +12 −10 (generated) |
| A | `mobile/bridge/bridge.go` | +277 −0 |
| A | `mobile/bridge/bridge_test.go` | +294 −0 |
| A | `mobile/bridge/log.go` | +76 −0 |
| A | `mobile/bridge/tools.go` | +22 −0 |
| A | `mobile/bridge/transport.go` | +197 −0 |
| A | `mobile/bridge/wiring.go` | +67 −0 |
| A | `mobile/bridge/wiring_test.go` | +120 −0 |
| A | `test/acceptance/android-skeleton/README.md` | +52 −0 |
| A | `test/acceptance/android-skeleton/bridge_test.go` | +399 −0 |
| A | `test/acceptance/android-skeleton/doc.go` | +20 −0 |
| A | `test/acceptance/android-skeleton/helpers_test.go` | +548 −0 |
| A | `test/acceptance/android-skeleton/sync_test.go` | +252 −0 |
| M | `tools/go.mod` | +12 −9 |
| M | `tools/go.sum` | +20 −0 (generated) |

## Related code (references a changed file's name; not in the diff)

- `docs/tenets.md` (mentions `action`)
- `main.go` (mentions `action`)
- `test/acceptance/blocker-reason/README.md` (mentions `action`)
- `test/acceptance/blocker-reason/errors_test.go` (mentions `action`)
- `test/acceptance/priority/README.md` (mentions `action`)
- `test/acceptance/priority/undo_test.go` (mentions `action`)
- `test/acceptance/recurring-tasks/README.md` (mentions `action`)
- `test/acceptance/recurring-tasks/undo_test.go` (mentions `action`)
- `.gitignore` (mentions `build`)
- `CONTRIBUTING.md` (mentions `build`)
- `README.md` (mentions `build`)
- `ui/src/gen/buf/validate/validate_pb.ts` (mentions `AnyRules`)
- `ui/src/gen/google/api/http_pb.ts` (mentions `FieldPath`)
- `internal/adapter/syncclient/command.go` (mentions `Violations`)
- `ui/src/gen/google/api/annotations_pb.ts` (mentions `HttpRule`)
- `api/dayplan/v1/planner.proto` (mentions `DayOfWeek`)
- `api/gen/openapi/dayplan.v1.openapi.yaml` (mentions `DayOfWeek`)
- `internal/adapter/connectapi/convert.go` (mentions `DayOfWeek`)
- `test/acceptance/harness/helpers.go` (mentions `DayOfWeek`)
- `ui/src/gen/dayplan/v1/planner_pb.ts` (mentions `DayOfWeek`)
- `ui/src/gen/google/type/dayofweek_pb.ts` (mentions `DayOfWeek`)
- `ui/src/lib/components/RepeatPopover.svelte` (mentions `DayOfWeek`)
- `ui/src/lib/components/RepeatPopover.test.ts` (mentions `DayOfWeek`)
- `ui/src/lib/recurrence.test.ts` (mentions `DayOfWeek`)
- `api/dayplan/sync/v1/sync.proto` (mentions `CreatePairingCodeRequest`)
- `api/gen/dayplan/sync/v1/syncv1connect/sync.connect.go` (mentions `CreatePairingCodeRequest`)
- `api/gen/openapi/dayplan.sync.v1.openapi.yaml` (mentions `CreatePairingCodeRequest`)
- `internal/adapter/syncclient/pairing.go` (mentions `CreatePairingCodeRequest`)
- `internal/syncworker/handler.go` (mentions `CreatePairingCodeRequest`)
- `test/acceptance/harness/sync.go` (mentions `CreatePairingCodeRequest`)
- `test/acceptance/sync-service/helpers_test.go` (mentions `CreatePairingCodeRequest`)
- `internal/adapter/syncctl/fakes_test.go` (mentions `PairRequest`)
- `internal/adapter/syncctl/pairing.go` (mentions `PairRequest`)
- `internal/adapter/syncclient/fakes_test.go` (mentions `PullRequest`)
- `internal/adapter/syncclient/pull.go` (mentions `PullRequest`)
- `internal/adapter/syncclient/transport_test.go` (mentions `PullRequest`)
- `internal/adapter/syncclient/attempt_test.go` (mentions `PushRequest`)
- `internal/adapter/syncclient/failure_test.go` (mentions `PushRequest`)
- `internal/adapter/syncclient/push.go` (mentions `PushRequest`)
- `docs/adr/0034-sync-worker.md` (mentions `Record`)

## Brain

- `/Users/nacx/src/dayplan/.factory/project.md`
- `/Users/nacx/src/dayplan/.factory/architecture.md`
- `/Users/nacx/src/dayplan/.factory/conventions.md`
- `/Users/nacx/src/dayplan/.factory/abstractions.md`
- `/Users/nacx/src/dayplan/.factory/learnings.md`
- `/Users/nacx/src/dayplan/.factory/decisions/`

## Learnings that apply to review

## Fakes model the real environment; each OS adapter meets the real thing once 
- An acceptance or e2e fake must model what every real machine has (a Bonjour host name, a real responder's timing), and each OS-facing adapter gets at least one test against the real dependency, called exactly as its real caller calls it (same deadline, same options). Links and QR codes carry the issuer's port for any address without one, never leaving it to the reader's default.
- Why: mac-hub-pairing r1 blocking PRAC-1 — the fake mDNS bus hid that `Discover` returned nothing under the sync client's 3 s deadline (the darwin test called it with `context.Background()`); the e2e network had no host name and exposed an addressless link failing INVALID_ARGUMENT; r1 blocking PRAC-2 — a port-less manual address reached joiners as 7443.
- Applies to: design, build, review
- Source: features/mac-hub-pairing (2026-12-19)
## Clamp ACs reach the clamp; mutation notes name each guard 
- An AC that tests a page-size clamp names a page sequence that actually reaches it (with 1200 records, page 500 then 5000 never hits the 1000 clamp: pull 5000 from 0). A mutation check recorded in `checks.md` or the notes names each guard removed separately ("fails without cap A; fails without cap B"), so a redundant guard isn't recorded as tested.
- Why: sync-service AC-6 was amended at build after the test writer found the clamp unreachable; round 2 TEST-1 found the Pair wire cap untested on its own although the notes said "fails without either cap".
- Applies to: spec, build, review
- Source: features/sync-service (2026-12-19)
## Vitest fake cores: catch up before a later event; order races with deferreds 
- The fake cores in `ui/src/lib/stores/tasks.test.ts` never stream this client's own commands, while the store's revision advances only on stream events: a test that pushes a later event (sync or another client) first pushes a catch-up event (the core's state at its revision), or the revision jump discards confirmed answers. To test a race between an answer and an event, compute the answer before the event and deliver it after (deferreds in the handler), use `setCollapsed` (never in the undo mirror, same serial queue) as a marker that the queue drained, and check the test fails with the fix disabled.
- Why: device-undo's first AC-12 tests passed for the wrong reason (discarded answers), and the in-flight redo test passed without its fix until the ordering and marker were added; it then also showed the design's guard couldn't work.
- Applies to: build, review
- Source: features/device-undo (2026-12-19)
## Observability lines are traced like ACs; contracts checked in a scratch worktree 
- Every log line a spec's Observability section lists (start/stop, first error, **recovery**, **stopped**) is traced to a logger call in build and review, like an AC: no acceptance test exercises them. When build slices land while the test writer works, "compile and fail against the contracts" is checked in a scratch `git worktree add --detach <contracts-sha>` with the test folder copied in, and the branch-head run shows which ACs are already green.
- Why: sync-client r1 SPEC-2 (major): "sync recovered" and "sync stopped" were missing; the test writer's run overlapped slices 1–5a.
- Applies to: spec, build, review
- Source: features/sync-client (2026-12-19)
## Replicated merge rules are deterministic, closed, and never defeat a command's own write 
- A clamp or bound in a replicated merge is a pure function of the write (every replica decides alike) or applies only to the local clock; clamping a stored stamp to the receiver's own `now` diverges replicas. One validity predicate covers received **and** issued values, with a round-trip test (the value issued above the highest accepted one passes the peers' check, or the write is refused). Then list every path that writes registers the user didn't target (override flushes, generation, follow-up writes): a refusal or a normalization reaches each of them. Normalization overrides must never make a command's accepted write ineffective (a greedy-by-stamp rule judges the newest write last).
- Why: apply-remote's spec found sync-store's `HLC.Receive` clamp diverging replicas; design critique ARCH-1 found an override out-ranking the user's own nesting; review took 3 rounds on the stamp bound (r1 int64 wrap, r2 the bound itself, r3 the flush reaching a frozen register).
- Applies to: spec, design, review
- Source: features/apply-remote (2026-12-19)
## A revive lists every check that treats brought-back rows specially 
- When a design brings a soft-deleted row back under the same ID, list every invariant check that treats "brought back" rows specially (`checkCycles` re-checks a revived task's stored links, `checkTree`, reminders kept for deleted tasks) and decide for each whether the revive may fail the command or resurrect hidden state. Links and reminders kept for undo come back with the row.
- Why: occurrence-ids revived a deleted successor; review r1 PRAC-1 found its stored Blocks links (added by another client) can close a cycle and fail the completion, which the spec said always succeeds. Deferred to feature 3.
- Applies to: design, review
- Source: features/occurrence-ids (2026-12-19)
## "Nothing recorded" asserts first prove the fixture was recorded; store rollback via a trigger 
- An assertion that something stays empty (a no-op write records nothing, a rejected write leaves no trace) first asserts the fixture's own changes *were* recorded; otherwise it passes against a stub that records nothing. To prove a store transaction rolls back everything it wrote, fail its **last** statement with a test-only SQLite `BEFORE UPDATE … RAISE(ABORT)` trigger (check the statement is a real UPDATE: `INSERT OR REPLACE` doesn't fire UPDATE triggers), then assert rows and in-memory state are unchanged.
- Why: sync-store's AC-4 and AC-18 acceptance tests passed against the slice-0 stub until the test writer added the guard; review r1 TEST-1 found the store failure test only failed before anything was recorded.
- Applies to: build, review
- Source: features/sync-store (2026-12-19)
## A build deviation from a mechanism an ADR states updates the ADR in the same slice 
- When a slice deviates from the design in a way that changes what a committed ADR (or the design text it came from) says happens, the same slice rewrites those ADR sentences, not only `docs/architecture.md` and `implementation-notes.md`.
- Why: sync-store slice 3 replaced the in-memory mutation fold with before/after reads; architecture.md and the notes were updated, ADR 0032 wasn't, and review r1 raised it (ARCH-1).
- Applies to: build, review
- Source: features/sync-store (2026-12-19)
## Test an OS-call adapter under its caller's deadline; untrusted discovery is capped and stops on a match 
- An adapter wrapping a synchronous OS call (an mDNS browse, a resolve) is tested under the deadline its real caller passes, not `context.Background()`: a browse that always waits its full timeout and then checks `ctx.Err()` returns nothing when the caller's deadline equals that timeout. Budget the deadline (browse for part, resolve with the rest).
- Discovery keyed on a public value (a fingerprint in an mDNS TXT record) is untrusted input: cap and time-box the candidates it adds to a connection try list as a whole, keep the pin/auth check on every candidate, and an early stop waits for the first *matching* answer, not any answer (one unrelated or spoofed advert otherwise cuts the search short).
- Why: dayplan mac-hub-pairing review r1 blocking PRAC-1 (the client's rediscovery found nothing in the real app; a fake bus hid it) and SEC-1; r2 SEC-1/PRAC-1 (early stop on a non-matching batch, deferred).
- Stacks: go, any
- Applies to: design, build, review
- Source: dayplan/features/mac-hub-pairing (2026-12-19)
## A client mirror allowed to diverge must say what the user sees next
- When a spec lets an optimistic client mirror drop (or keep) more than the authority, it states what the user sees on the next action: a mirror that dropped more doesn't predict "nothing", it predicts the next older step, so the user sees a wrong-step flash and the stacks stay misaligned until a new step clears redo. Decide it at spec time (accept, send the authority's dropped refs, or resync on a mismatched answer).
- Why: dayplan device-undo review r1 PRAC-1 (deferred): sync events list every visibly changed task, the core drops by stored entity kind, so the UI mirror over-drops on reminder/link changes.
- Stacks: any
- Applies to: spec, design, review
- Source: dayplan/features/device-undo (2026-12-19)
## Cap unauthenticated Connect procedures on the decoded size, not only the wire 
- An `http.MaxBytesReader` in front of a Connect/gRPC handler bounds only the compressed body: connect-go accepts gzip by default and limits the decoded size only by `WithReadMaxBytes`, so a 4 KiB gzip body inflates to MiB before it is refused. Serve the unauthenticated procedure from a second handler (same implementation) built with its own `WithReadMaxBytes`, routed by its exact path in the auth wrapper; keep the wire cap too (connect streams an over-limit gzip body to the end to report its size, so the wire cap bounds CPU); list RESOURCE_EXHAUSTED in its documented errors; test plain and gzip bodies on both sides of the cap, each test failing with its own cap removed.
- Why: dayplan sync-service review r1 TEST-1/SEC-1/API-1 (Pair, the only unauthenticated RPC); fixed and confirmed in r2.
- Stacks: go, protobuf
- Applies to: design, build, review
- Source: dayplan/features/sync-service (2026-12-19)
## Validate untrusted logical-clock stamps at the boundary, and refuse issuing at the limit
- Check a received hybrid-logical-clock stamp's wall time and counter, not only its replica: a "+1 above the stored stamp" carry into a wider field overflows at that field's limit, and a MaxInt sentinel can tie a planted value. No finite bound is closed under +1, so share one validity rule between received and issued stamps and refuse a local write whose stamp would break it, rather than issue one peers reject (which silently splits the register).
- Why: dayplan apply-remote review r1 (int64 wrap from a planted `MaxInt64` stamp), r2 (a stamp exactly at the new bound), r3 (bulk writes reaching the frozen register).
- Stacks: any
- Applies to: design, review
- Source: dayplan/features/apply-remote (2026-12-19)
## Azure custom roles: no condition on a built-in role, and one role name per scope 
- An ABAC delegation condition narrows only the roleAssignments actions; every other action of a built-in role stays unconditioned (Role Based Access Control Administrator also carries `*/read` and `Microsoft.Support/*`). Grant a custom role holding exactly the conditioned actions. Custom role display names are unique per Entra tenant, so a fixed-name role assignable at one subscription breaks the customer's second subscription: name custom roles per scope (or manage AssignableScopes tenant-wide) and say which in the design.
- Why: patch-service azure-aks-discovery r1 SEC-1 (install tier was Reader-wide), r2 PRAC-1 (second subscription's setup collided).
- Stacks: azure, terraform, any
- Applies to: design, review
- Source: patch-service/features/azure-aks-discovery (2026-12-15)
## Hand-written adapters to third-party APIs: every documented status, faithful fakes 
- Handle every documented success code (an upsert of an existing object may answer 204 with no body, whatever `Prefer` asks) and model "already exists" in the fake, not only "created". A probe that turns "no useful answer" into "not found" must whitelist the statuses that mean absence (404, a challenge naming nothing); throttling and outages are ours, or they become INVALID_ARGUMENT that clients never retry.
- Why: patch-service azure-aks-discovery r1 PRAC-1 (Graph upsert 204 would fail every second connect), API-1 (ARM 429/5xx reported as "subscription not found").
- Stacks: any
- Applies to: design, build, review
- Source: patch-service/features/azure-aks-discovery (2026-12-15)
## Review customer-run setup against every multi-account case; copied constructs inherit defects 
- Scripts and Terraform the customer runs are never exercised by fakes: walk them through each multi-account case the spec lists (second account, same tenant/org, reconnect), not only the first connect. A fix that adds a second instance of an existing construct copies its latent defects, so re-check the original's assumptions in the same pass.
- Why: patch-service azure-aks-discovery r2 PRAC-1 (the discovery role's fixed name had been wrong since round 1; the new install role copied it).
- Stacks: any
- Applies to: design, review
- Source: patch-service/features/azure-aks-discovery (2026-12-15)
## A UI list that gates other controls needs its own error state 
- When a fetched list decides what is enabled (available providers, permissions), a failed read must show as a failure with a retry, never as "none offered"; label items unavailable only once the answer has arrived.
- Why: patch-service azure-aks-discovery r1 UX-1/UI-1 (a 5xx rendered every cloud "Not available").
- Stacks: typescript, any
- Applies to: design, build, review
- Source: patch-service/features/azure-aks-discovery (2026-12-15)

## Risk triggers

- infra: infrastructure or CI files: .github/workflows/ci.yml
- security: dependency changes: android/app/build.gradle.kts, android/build.gradle.kts, go.mod, tools/go.mod; added code uses bearer, chmod, crypto, filepath.join
- ux: added code prints output, defines flags or returns user-facing errors
- infra_opus: IAM, policies, network rules or secrets changed
