# Round 2 checks (head f051fc1)

| Command | Exit | Notes |
|---|---|---|
| make check | 0 | clean tree |
| make android-test | 0 | JVM unit incl. EntryTextTest, EditingAcceptanceTest; check-apk ok |
| make android-perf (dayplan-spike AVD) | 0 | 7/7 |
| make lint / make test / make test-e2e | 0 (round 1) | no Go/UI/proto change since round 1 |
| make android-test-device | 0 (round 1, 79/79) | not re-run: the round-2 diff is VM wiring, an SDK guard and input cleaning, covered by JVM tests and android-perf |

In-app timing with FX-1 wired (benchmark AVD): tap → composed 7.5, 8.1, 6.6, 6.7, 33.0 ms, median 7.5 ms.
