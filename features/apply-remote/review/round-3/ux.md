## Reviewer: UX
## Scope checked
Read the round-3 context and grepped diff.patch for user-facing output and errors. The change is store and domain code with no CLI, flags, UI or API surface. I ran no commands, because there is nothing to run.
## Findings
No findings. The only new user-facing text is the store error in `internal/store/sqlite/sync.go`: "`%w: %s %s %s was written by another device with a time past year 9999; it can't be changed`". It names the object and the cause, and it wraps a sentinel error, so callers can match it. It could say how to recover, but this is a corrupt-peer edge case with no recovery path in scope.
## Learnings candidates
- none
