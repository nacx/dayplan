# Round 2 checks (HEAD 6d926bd)

| Command | Exit | Notes |
|---|---|---|
| make lint | 0 | |
| make android-test | 0 | bridge Go tests, JVM unit tests (incl. new TodayViewModelTest.aRestartedStreamKeepsTheLastView, which fails with the old onStart { emit(null) }), check-apk |
| make check | 0 | clean |
| connectedDebugAndroidTest, package dev.nacx.dayplan.today (not @Perf), AVD | 0 | 21/21 incl. TodayA11yTest asserting on the row's own description |
| uiautomator dump of the seeded screen | - | row content-desc: "Write the sync design review, In progress, High priority, 1 of 3 subtasks done, Reminder 13:54"; "Reply to Marta about the Q1 budget, Needs follow-up, waiting for the final numbers, Medium priority, Carried over, Linked" |
| make test / breaking / e2e | - | no Go, proto or ui change since round 1 (round-1 results stand) |
