# 6. Fractional ranks for ordering

**Status:** accepted (2026-12-01)

**Context.** Users reorder tasks constantly by drag and drop (tenets 4 and 8); a move must be
cheap and must not rewrite whole lists.

**Decision.** Order tasks within `(day, parent)` by a string rank over a base-62 alphabet that
never ends in the zero digit (`domain.RankBetween`). A move computes a rank between the new
neighbours and rewrites only the moved task.

**Consequences.** Ranks can grow longer under repeated inserts at the same spot; a rebalance
can be added if it ever matters.
