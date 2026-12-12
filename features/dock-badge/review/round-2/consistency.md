## Reviewer: consistency & duplication
## Scope checked
Round-2 diff 91b0077..HEAD (golangci depguard rule, proto comments and generated files, core WithDayCheck, WatchPendingCount, the new tests, the dockbadge comment, the acceptance README). I grepped core options and notifyPending, and compared the new dockbadge depguard block against the neighbouring rules in .golangci.yml.
## Findings
No findings.
- WatchPendingCount now reuses notifyPending for later registrations instead of adding a second recount-and-broadcast path.
- The new test reuses the existing settableClock, watch, nextCount and assertNoCount helpers.
- The dockbadge depguard block follows the structure of the neighbouring rules.
- WithDayCheck is the only Option, so the new non-positive guard has no sibling to be inconsistent with.
- The generated files carry only the proto comment changes, which is consistent.
- The settled r1 deferrals (the shared test clock and the acceptance helpers) are not re-raised.
## Learnings candidates
- none
