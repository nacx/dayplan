# Round 2 checks (at 175b2e4)

| Command | Exit | Notes |
|---|---|---|
| `make lint` | 0 | |
| `make test` | 0 | |
| `make breaking BREAKING_BASE=origin/mobile` | 0 | |
| `make check` | 0 | clean |
| JVM `:app:testDebugUnitTest` | 230/230 | incl. new MonthTargetsTest |
| device: CalendarViewsTest, CalendarA11yTest, CalendarHeaderTest, CalendarReviewTest, GesturesTest (Medium_Phone_API_37.0) | 47/47 | CalendarReviewTest = round-1 regression tests (delete+Undo and TalkBack moves on a non-shown Week section) |
