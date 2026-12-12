## Reviewer: security
## Scope checked
I reviewed the diff ca09ddf..HEAD in /Users/nacx/src/git-worktrees/dayplan-task-statuses. That covers the new `SetPhase` RPC and its validation rules in /Users/nacx/src/git-worktrees/dayplan-task-statuses/api/dayplan/v1/planner.proto, the proto-to-domain conversion and handler in internal/adapter/connectapi/{convert,server}.go, core validation in internal/core/planner.go, the `Phase` range check in internal/domain/task.go, the range check when the SQLite store reads a row back in internal/store/sqlite/store.go:276, and the UI store, actions and new Svelte components. I also read the spec, settled.md, architecture.md and the Security sections of the go, typescript and protobuf stack files. I ran only git diff and grep; I executed nothing.

Trust boundaries checked:
- **Who can call the API:** the Connect API is mounted in-process on the Wails asset server through `apphttp.Route`, and the app has a single local user. No new network listener was added.
- **Phase values from callers:** the request is validated twice. protovalidate checks `defined_only` and `not_in: [0]`, and the validator interceptor is set server-wide at server.go:47. Then `phaseFromProto` rejects unmapped values and `Phase.Valid()` checks again in the core, so an out-of-range enum cannot reach storage. `task_id` must be a UUID and `client_id` is limited to 1 to 64 characters.
- **Phase values read from the database:** the read-back check is done on the wide `int` before converting to the narrow type, so a bad value cannot wrap around. Corrupt or newer rows are rejected, and a test covers this.
- **SQL:** no new queries were added, and the existing ones are parameterized.
- **UI:** there are no `{@html}`, `innerHTML`, `eval` or URL sinks in the changed UI code. Status names and tags are fixed constants, and task text is rendered through normal Svelte escaping.
- **Errors:** error messages expose only the rejected enum number.
- **Secrets and dependencies:** no secrets, file permissions or crypto are involved. No dependencies were added; go.mod, package.json and the lockfiles are unchanged.

## Findings
No findings.

## Learnings candidates
- The feature spec has no "Security considerations" section, although the reviewer brief expects one. For a change like this one, which only adds enum values, a short line such as "no new trust boundary" would make this explicit.
