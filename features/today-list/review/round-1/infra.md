## Reviewer: infra
## Scope checked
I reviewed the infra part of `a2971237..HEAD`: `.github/workflows/ci.yml`, `Makefile`, `.gitignore`, and the `test/e2e` tooling (`package.json`, `.npmrc`, `playwright.config.ts`, `server/main.go`, and the route list in `server/server.go`). Only the diffs and a read-through were done. I ran no `terraform`, `tflint`, `trivy`, `checkov` or `helm` checks, because there is no Terraform, k8s or Helm content in this change. I ran no `plan`, `apply` or cloud commands.

## Findings
### INFRA-1 [minor] The e2e control endpoints accept requests from any web page open in the user's browser
- Where: /Users/nacx/src/git-worktrees/dayplan-today-list/test/e2e/server/server.go:62-65
- Rule: Security checklist, untrusted exposure. The server is bound to 127.0.0.1 and enforced by `loopbackOnly` (`main.go`), which is good, but nothing restricts who on that machine can call it.
- Evidence: `POST /__e2e/reset`, `/__e2e/clock`, `/__e2e/delay` and `/__e2e/fail` have no Origin or Host check. While `make test-e2e` runs, any website open in the user's browser could POST to `127.0.0.1:4791` and reset the temp test database or make writes fail. The impact is limited to the throwaway test database (it is created by `os.MkdirTemp`), so I could not confirm anything beyond a flaky test run.
- Fix: Optionally reject requests whose `Origin` header is present and differs from the server's own origin. Alternatively require a custom header on `/__e2e/*`, which forces a CORS preflight that the server never answers.

### INFRA-2 [minor] The CI e2e step downloads the WebKit browser on every run
- Where: /Users/nacx/src/git-worktrees/dayplan-today-list/.github/workflows/ci.yml:46-53 and /Users/nacx/src/git-worktrees/dayplan-today-list/Makefile:120
- Rule: CI best practice, a reproducible and fast pipeline.
- Evidence: `make test-e2e` runs `npx playwright install webkit` on each run, and `~/Library/Caches/ms-playwright` is not cached. This only costs time and has no correctness impact. The existing `actions/*@v4` and `@v5` tag pins predate this diff and are not raised here.
- Fix: Optionally add an `actions/cache` step for `~/Library/Caches/ms-playwright`, keyed on the `test/e2e/package-lock.json` hash.

### INFRA-3 [minor] `reuseExistingServer` can run the tests against a stale server
- Where: /Users/nacx/src/git-worktrees/dayplan-today-list/test/e2e/playwright.config.ts:46-48
- Rule: Change safety, a reproducible local run.
- Evidence: Outside CI, `reuseExistingServer: true` makes Playwright use whatever is already listening on port 4791. That can be an old build that serves an old `ui/dist`, even though `make test-e2e` has just run `ui-build`. Each run still resets the database. I could not confirm a failing case, so this is only a possible local confusion.
- Fix: Either keep it as a deliberate dev convenience and note it in `test/e2e/README.md`, or set it to `false`.

## Learnings candidates
- The brain's conventions have no rule for test-only servers that expose control endpoints. Suggested rule: bind loopback only, which `loopbackOnly` already does, and consider an Origin check.
