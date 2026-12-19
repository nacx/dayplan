## Reviewer: UX
## Scope checked
I read the round-2 diff (`diff.patch`) and the context pack. The change adds no CLI, UI or API endpoint. The only user-facing surface is the `ErrInvalid` text that `ApplyRemote` returns for a malformed batch. I compared the new messages with the existing `checkWrite` messages and ran nothing.
## Findings
No findings. The new error texts match the existing ones in shape. They name the failed write by index, entity, ID and group, and they state the limit that was exceeded ("stamp wall time must be in 1..N ms", "entity and group names must have 1..64 bytes"). The `%.64s` and `%.256s` truncation keeps an oversized foreign name from flooding the error text. The batch is still rejected whole with the same error class.
## Learnings candidates
- none
