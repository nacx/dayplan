## Reviewer: UX
## Scope checked
I read spec.md, settled.md and the diff for ui/src/App.svelte, ThemeMenu.svelte, theme.svelte.ts, theme.ts and tokens.css. I also grepped the UI for leftover `prefers-color-scheme` uses and checked Popover's focus handling. I did not run the app, because this is a desktop UI with no CLI surface to try.

## Findings
### UX-1 [minor] Tab inside the open appearance menu isn't handled explicitly
- Where: ui/src/lib/components/ThemeMenu.svelte:keydown (about line 78)
- Rule: spec "operable ... accessible to assistive tech"; roving-focus menu convention.
- Evidence: `keydown` calls `stopPropagation()` for every key except Esc, but it doesn't `preventDefault` on Tab. Tab therefore moves the focus out of the menu while Popover stays open, until the focus leaves and a press outside closes it. Popover's focusout handling only tracks whether the focus is inside. I did not confirm how the existing shortcuts popover handles Tab. This is unconfirmed and low impact.
- Fix: close the menu on Tab (`onclose()`), as native menus do. Or confirm ShortcutHelp behaves the same and leave it.

## What I checked and found fine
- **Pattern:** The control mirrors the existing `?` button and Popover (corner button, shared popover, focus returns to the button). Terminology "Appearance" and "Theme: System" matches the spec.
- **Accessibility:** The button has an accessible name ("Appearance: <choice>"), `aria-haspopup` and `aria-expanded`. Items are `menuitemradio` with `aria-checked`. Keyboard handling covers arrows, Home/End and Enter/Space, with a focus ring.
- **Notice:** The "Theme: System" notice fires only on an actual change to System (`choose` returns false when the choice is already that one).
- **Menus:** Opening one menu closes the other, and a view switch closes both.
- **Dark tokens:** Dark tokens now key off `data-theme`, written synchronously before mount. No stray `prefers-color-scheme` CSS remains in ui/src.

## Learnings candidates
- none
