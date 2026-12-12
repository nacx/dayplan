## Reviewer: security
## Scope checked
I read the whole ca09ddf..HEAD diff, looking at the security-relevant parts. That covered:
- `/Users/nacx/src/git-worktrees/dayplan-reminders/main.go`: the notification service wrapper, the notification response handler, the ShellBridge events and the `open` exec.
- `/Users/nacx/src/git-worktrees/dayplan-reminders/internal/adapter/notify/notify.go`
- `/Users/nacx/src/git-worktrees/dayplan-reminders/internal/core/reminders.go` and `/Users/nacx/src/git-worktrees/dayplan-reminders/internal/domain/reminder.go`
- The store's reminder SQL and migration 0004
- The connectapi handlers and the proto constraints on `SetReminderRequest`
- `/Users/nacx/src/git-worktrees/dayplan-reminders/ui/src/lib/shell.ts` and the UI's reveal path
- The plist changes, the e2e server additions and whether any dependencies were added

I also read the spec's security section and settled.md. I used only read-only commands (git diff, grep, sed). I ran nothing.

## Findings
None.

These are the trust boundaries I checked and found sound:
- **Task ID from the OS notification.** The spec treats it as untrusted. It reaches `notify.Respond`, which calls `core.SetReminder`. That path runs `canonicalUUID` and then a store lookup, and `ErrNotFound` / `ErrPrecondition` are logged at Debug and dropped. In the UI, `revealOf` type-checks the id and day. The id is then used only through `getElementById` and a store lookup, never as a selector or as HTML. The `action` identifier is checked against a fixed map, so an unknown action does nothing.
- **API input.** `SetReminder` / `ClearReminder` go through the existing `validate.NewInterceptor()`. The proto requires `task_id` to be a UUID, `remind_at` to be present, and `remind_at` to be no later than 9999-12-31, so `UnixMilli` can't overflow. The core rejects times that are not after the current minute. The store's SQL is fully parameterized. The API is still mounted only on the Wails asset server (no TCP listener in production code), so the only API caller is the app's own webview. `WatchReminders` consuming reminders is documented in the proto.
- **Data in notifications.** A notification carries only the title, a "Was due …" body, the task id and the day. Notes are never included, which matches the spec. Logs record only the task id, the action and errors, never titles.
- **Wails bindings.** `optionalNotifications` exports only the service lifecycle methods. The webview therefore gets no bindings that could send notifications or change permissions. UI-to-Go events (`shell:ready`, `notifications:check`, `notifications:settings`) take no payload, so they can't be used to inject anything.
- **Command execution.** `exec.Command("/usr/bin/open", url)` passes an argument vector, not a shell string. The URL is a fixed scheme plus the app's own bundle ID (`mac.GetBundleID()`), with nothing from the user. The `gosec` suppression is justified.
- **Supply chain.** No changes to `go.mod` or `package.json`. The Wails notifications service is already part of the pinned Wails v3 dependency.
- **Test-only endpoints.** `/__e2e/notifications` and `/__e2e/respond` are only in the e2e test server (`test/e2e/server`). The lint config added in this diff blocks production code from importing `testutil`.

## Learnings candidates
- none
