# Round 1 checks (HEAD c330d07, run 2026-12-20)

| Command | Exit | Notes |
|---|---|---|
| make lint | 0 | |
| make test | 0 | Go -race unit + acceptance (incl. test/acceptance/android-today, 10 tests) + vitest |
| make check | 0 | clean tree |
| make breaking BREAKING_BASE=origin/mobile | 0 | additive WatchDay |
| make android-test | 0 | bridge Go tests (incl. mobile/bridge/zonetest), JVM unit tests (Today rows/labels/VM, JVM acceptance TodayAcceptanceTest 5/5), check-apk ok |
| make android-test-device (dayplan-spike AVD) | 0 | 29/29 after `pm clear` (an earlier run failed OneCoreTest only because of leftover manual probe data: >500 tasks today pushed its task to snapshot page 2) |
| make android-perf (benchmark build, AVD) | 0 | 5/5: core open+load median 51 ms; first rows after header 0 ms; remote change median 31 ms; full scroll janky median 0.0 % |
| make test-e2e | 2 | 412/413: list-inline-add.spec.ts AC-4 (toBeFocused on the inline line). Pre-existing flake: the spec file fails 1 of 2 runs on the base origin/mobile 79ee9b3 too, and 1 of 2 on this branch; AC-4 alone passes 2/2 here. No ui/ change in this feature besides regenerated ui/src/gen. |
