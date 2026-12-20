# Round 2 checks (HEAD 4f82b07)

| Command | Exit | Notes |
|---|---|---|
| `make lint` (no JAVA_HOME) | 0 | |
| `make check` (no Android env) | 0 | "make check: clean" |
| `make android-test` | 0 | AAR, APK, `go test -race ./mobile/...`, 15 JVM tests (incl. the new cancel-with-pending probe), `check-apk: ok` |
| JVM unit tests ×5 (`--rerun-tasks`) | 0 | no flake after the ShellViewModelTest teardown fix |
| `make android-test-device` (dayplan-spike AVD) | 0 | 10 instrumented tests pass (AC-16 with the retry line) |
| wrapper check, run locally (`shasum` vs services.gradle.org 9.9.4) | 0 | `gradle-wrapper.jar: OK` |

`make test` (Go) unchanged since round 1 (no Go change in this range): exit 0 at 9d1fe95.
