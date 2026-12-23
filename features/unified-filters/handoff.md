# Handoff: unified-filters

**Mode:** lean (requested with `--lean`)

## Source (user's words, verbatim)

> in the mobile app I can't filter tasks by priority. I can only filter by "done". I would like to also be able to filter by priority, as I can do in the mac app, and also filter by state (blocked, needs follow-up, etc). Filter by state is not available in the mac app either, si it should be added there too.
> I want you to develop this filter feature, and unify filtering a bit, for the mac and phone app. In the mac app I like the current filters for priority where all are presented on screen and I jsut have to do one click. I'll want to see different design proposals for the mac app to include the state filter.
> For the android app, I probably want to consolidate all fitlers together, if you agree this is a good thing (probably consider this for the mac app as well, but in mac app I want "speed", not too many clicks). I'll need several design proposals in the design phase for each.
> implement this feature using the factory in lean mode

## Scope and preferences gathered so far

- Android: add a priority filter (today only a "done" filter exists) and a state filter (blocked, needs follow-up, etc.).
- mac: keep the current one-click, all-on-screen priority filter (the user likes it); add a state filter.
- Unify filtering semantics across both apps.
- Android: likely consolidate all filters (done, priority, state) in one place — give an opinion on whether that is a good idea.
- mac: consider consolidation too, but speed / minimal clicks wins over consolidation.
- Design phase: several visual design options for EACH platform (mac and Android), in an interactive HTML prototype, user picks before the design gate (see memory: visual design options).
- Related prior features in the brain: priority-filter, task-statuses, blocker-reason, android-ui-tweaks, mobile-search.

## First step

Run the spec phase.
