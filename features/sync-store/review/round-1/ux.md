## Reviewer: UX
## Scope checked
Read spec.md and settled.md. Ran `git diff --stat` over the range. The feature has no CLI, UI or API surface: the spec says "Any proto, API, UI or user-visible change" is a non-goal. The diff touches no proto, handler or frontend files. The only user-facing moment is the in-place migration on first launch, and the spec requires it to be silent and atomic (AC-20, AC-21). I did not launch the app or run any commands against it.

## Findings
No findings. Nothing here has a UX surface to check against existing behaviour. The migration needs no new copy or prompt, and a silent upgrade matches the spec.

## Learnings candidates
- none
