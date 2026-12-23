# Round 2 checks (head 001886f)

| Command | Exit | Notes |
|---|---|---|
| `make lint` | 0 | on the round-1 fixes |
| `make test` | 0 | on the round-1 fixes |
| `./gradlew testDebugUnitTest --tests 'dev.nacx.dayplan.today.*'` | 0 | JVM, incl. DetailsAcceptanceTest |
| device: DetailsTest (all), DetailsA11yTest, EditingTest | 51/54 then 30/30 | first run: ac19 and ac6 test-setup gaps (permission prompt; the monitor filter lacked CATEGORY_BROWSABLE) and EditingTest ac14 (a floating snackbar covered the page's Delete row → fixed by docking it under the page content). Rerun of every failing/affected test + the three new r1_* tests, EditingTest, ac8, ac13, ac21, ac24: 30/30 |
| Baseline at c163f38 (FX-7) | — | ReminderSyncTest fails one case per run on the base too (ac8, then ac9): pre-existing flake, out of scope (separate PR). CalendarA11yTest ac22 passed on the base and alone here: intermittent. |
