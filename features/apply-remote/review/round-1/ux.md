## Reviewer: UX
## Scope checked
Read the context pack and grepped diff.patch for new user-facing output, flags and errors. ApplyRemote is an internal core/store API with no caller yet (no CLI, UI or RPC). I did not run any commands.
## Findings
No findings. The feature adds no CLI, flag, screen or RPC. Its errors wrap the existing `ErrInvalid` (the core's existing sentinel, mapped to a Connect code by the adapter), so API consistency is unchanged. The error messages name the failing write by index, entity, ID and group. The only user-visible change is that local commands now act on the effective state. Whether the adapter's existing error mapping still holds for the new `ErrInvalid`/`ErrConflict` paths is API/ARCH territory, not UX.
## Learnings candidates
- none
