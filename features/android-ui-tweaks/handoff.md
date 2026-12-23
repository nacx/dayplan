# Handoff: android-ui-tweaks

Mode: **lean** (user asked for lean). Target: `mobile`, cut from the latest origin/mobile (c26c484), as the user asked.

## Source (user's words, verbatim)

> I want you to use the factory feature skill in lean mode to address the following things I don't like from the android app. My phone is a OnePlus Nord4, so you can take into account screen dimensions:
> * when opening a task details the "medium" priority overflows to another line. I want priorities to natively fit
> * I don't like the day/week switcher. Give me a few design options with other, new glyphs and an option where there is just the letter D/W instead of icons
> * I don't like the drag & drop in the phone, and don't like how the subtask drag&drop looks like either. I want you to present to me again the options from earlier scratchpad sessions on this drag&drop so I can choose again.
> * I don't like the "Today" "button" in the week view. It would look nicer as a more rounded, smaller, pill

## Notes for spec/design

- Device: OnePlus Nord4 (6.74", 1240x2772 px, ~450 dpi → about 393 dp wide). Size layouts for that width, including the larger font/display scale settings.
- Visual feature: per project quality bar, the design phase gives options in one interactive HTML prototype (design-options.html, published as a private Artifact) and the user picks before the design gate.
  - Day/Week switcher: several options with **new glyphs**, plus one option that uses just the letters **D / W**.
  - Drag & drop (phone list + subtasks in task detail): **re-present the earlier options** rather than inventing new ones. Where they are:
    - .factory/features/android-polish/design-options.html (+ design.md/settled.md for what was chosen), original in /private/tmp/claude-501/-Users-nacx-src-git-worktrees-dayplan-android-polish/69529380-4377-4b04-8a8a-20feeb3daf98/scratchpad/design-options.orig.html
    - .factory/features/android-gestures/design-options.html, .factory/features/android-details/design-options.html (subtasks), .factory/features/android-calendar/design-options.html (drag to another day)
    - scratchpads may be gone (tmp); the feature-folder copies are the durable ones.
  - Today in week view: smaller, more rounded pill (one look, may show 2-3 sizes).
  - Priority selector in task detail: all priorities fit one line natively ("Medium" must not wrap), at Nord4 width and with larger font scale.

First step: Run the spec phase.
