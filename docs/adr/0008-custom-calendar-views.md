# 8. Custom week and month views

**Status:** accepted (2026-12-01), implemented with calendar-views (2026-12-02, see
[0020](0020-calendar-views.md)): rows gain a `compact` layout for cells

**Context.** dayplan is day-granular (tenet 8) and edits everything in place (tenet 1).

**Decision.** Build the week and month views as CSS grids of day cells that render the same
`TaskRow` component as the list. No calendar library.

**Consequences.** Calendar libraries assume clock times and bring heavy UI; ours stays small and
editing in place works identically in every view.
