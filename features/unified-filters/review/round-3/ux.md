## Reviewer: UX
## Scope checked
I read the round-3 diff (`diff.patch`) and `settled.md`. That covers the mac header filter toggle in `ui/src/App.svelte`, the always-present Clear button in `ui/src/lib/components/FilterStrip.svelte`, the Android `FilterButton` and in-progress accent, and the user docs. I did not run the app or the e2e suite; this review is from reading the code.

I did not re-raise anything in `settled.md`. That covers the strip hidden by default, the icon-only toggle with a count, Clear always present but disabled, "in progress" shown even at 0, and the Android count as a circle beside the funnel.

Everything else I checked is consistent with the rest of the product:
- **Mac toggle:** It sits next to the "N done" toggle. It uses `aria-pressed`, and its accessible name is "Filters" or "Filters: N on". The `title` reads Show or Hide filters.
- **Digit keys and Esc:** Both still work with the strip hidden, and the icon shows when a filter is on.
- **Android button:** It is at least 48dp. It has a single merged content description that includes the count. The badge text is centred and sized in sp.
- **Android accent:** The "in progress" accent is guarded by `at >= 0`, so a translation that changes the wording degrades to plain text.
- **Docs:** The mac and Android docs match the new behaviour.

## Findings
### UX-1 [minor] Clear can lose keyboard focus when it disables itself
- Where: `ui/src/lib/components/FilterStrip.svelte:53-62`
- Rule: Web UI accessibility, focus management (reviewer brief). Unconfirmed; I did not run it.
- Evidence: Clear is now always rendered and gets `disabled` the moment it is clicked, because the click empties the filters. Before, the button was removed. A focused button that becomes disabled can drop keyboard focus in some browsers, such as WebKit. If it does, a keyboard user who tabbed to Clear and pressed Enter would land on `body`, and the strip's keys (Esc and the digits) would then act from there.
- Fix: To confirm, in the Wails WebKit webview press Tab to Clear, press Enter, then check `document.activeElement`. If focus is lost, move focus to the header filter toggle in `onclear` when the strip's Clear held focus. Alternatively use `aria-disabled` and ignore the click while nothing is chosen.

## Learnings candidates
- A control that disables itself on its own activation (for example Clear after clearing) needs an explicit focus rule. Add this to the UI checklist if UX-1 is confirmed.
