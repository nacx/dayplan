## Reviewer: infra
## Scope checked
I reviewed the infrastructure and CI parts of 90f57e58..9d1fe95: `.github/workflows/ci.yml` (the new `android` job and its `ci-checks` wiring), `.github/actions/setup/action.yml` (the buf cache), the Android and gen targets plus the clean/license changes in `Makefile`, the Gradle build files (`android/settings.gradle.kts`, `android/build.gradle.kts`, `android/app/build.gradle.kts`, `gradle.properties`, the wrapper properties and the committed wrapper jar), `android/buf.gen.yaml`, `android/.gitignore`, `android/scripts/check-apk.sh`, the manifest and the backup/data-extraction rules, and the `go.mod`/`tools/go.mod` changes. I left the generated `android/app/gen/**` to `make check`, as `checks.md` says.

Tools run:
- `trivy config` on `.github`: it ran, but trivy has no scanner for GitHub workflows, so it scanned nothing.
- `tflint`, `checkov`, `actionlint` and `zizmor` aren't installed.
- There is no Terraform, Helm or Kubernetes in the diff, so `terraform fmt`/`validate` and `helm lint` don't apply.
- I didn't run plan, apply, or anything that needs cloud or network access.

What I checked and found sound:
- **Workflow permissions:** `permissions: contents: read` stays workflow-wide. The new job adds no secrets and puts no untrusted `${{ }}` input in `run:` lines.
- **Required check:** `android` is in `ci-checks.needs`, and the job fails CI when it is cancelled.
- **Version pins:** the NDK, platform and build-tools versions are pinned and match `android/README.md`. The Gradle wrapper pins `distributionSha256Sum`. Gradle plugin and library versions are exact, and the buf remote plugins are pinned by version and revision.
- **Data handling:** the manifest sets `allowBackup="false"`, and both rule files exclude every domain. `check-apk.sh` enforces this in CI. The bridge transport runs in-process, with no localhost socket that other apps could reach.
- **Stateful resources:** none are touched, so no replacement or migration risk.

## Findings
### INFRA-1 [minor] Nothing in CI checks the committed Gradle wrapper jar
- Where: `android/gradle/wrapper/gradle-wrapper.jar`, `.github/workflows/ci.yml` (android job, around lines 99-118)
- Rule: checklist 1, CI supply chain. A committed binary that CI runs should be checked.
- Evidence: `make android-test` runs `cd android && ./gradlew …`, which runs the committed `gradle-wrapper.jar` (sha256 `621008afc4f5d59357fcf06ffa644dd5aade5e091bdc363742710445f73cdaf8`). `distributionSha256Sum` in `gradle-wrapper.properties` only checks the downloaded distribution, not the jar itself. If a PR swapped the jar, CI would run the new code and no check would fail. The impact is limited because the job is read-only and has no secrets.
- Fix: add a wrapper-validation step to the `android` job before `make android-test`, e.g. `gradle/actions/wrapper-validation`. It is a third-party action, so pin it to a commit SHA. The alternative is a short `run:` step that compares the jar's sha256 with the official `https://services.gradle.org/distributions/gradle-9.9.4-wrapper.jar.sha256`.

## Learnings candidates
- `conventions.md` has no CI and supply-chain rule. Its matches for CI terms are only e2e notes; it says nothing about how actions are pinned. The workflows use major tags for GitHub-owned `actions/*`, and that convention is unwritten. A one-line rule would stop reviewers raising SHA-pinning each round. It could say: first-party `actions/*` by major tag, third-party actions by commit SHA, and wrapper/binary tools that CI runs get checked.
