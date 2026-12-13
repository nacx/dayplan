# Choose the light or dark theme from the app
Source: free-text idea, "add a way to change the theme light/dark from the app" · Size: small · Format: lean

## Problem
The app always follows the macOS appearance. A user who wants dayplan in light while macOS is dark, or
the other way round, has no way to choose that from inside the app.

## Goals
- Let the user pick the app's theme: **System** (follow macOS, today's behavior), **Light** or **Dark**.
- The whole window changes together and immediately: the web content and the native window
  (translucent backdrop, title-bar area, traffic lights), with no restart and no reload.
- Remember the choice across launches, with no flash of the wrong theme at startup.

## Non-goals
- No keyboard shortcut and no macOS menu item for the theme (settled at spec).
- No custom colors, accent choice, or more themes beyond light and dark.
- No per-view or per-window themes. There is one window and one theme.
- No change to the colors of either theme.
- No sync of the choice across machines and no server-side storage. It isn't part of the Connect API.

## Behavior
- A **theme control** is visible in the main window in every view (list, week, month). It shows the
  current choice and offers the three options. It is operable with the pointer and accessible to
  assistive tech: it has an accessible name, and the current choice is exposed as selected or checked.
  Where it sits and how it looks are decided by the design options at the design gate. It follows the
  tenets: it changes the theme in place and opens no modal.
- Picking an option applies it at once to the web content and the native window, and saves it.
- **System** follows the macOS appearance, live: if macOS switches between light and dark while
  System is chosen, the app switches with it. **Light** or **Dark** ignores the macOS appearance.
- Picking **System** shows a brief transient label "Theme: System" in the app's existing notice style.
  It disappears by itself, needs no action and doesn't take the focus. Picking Light or Dark shows no
  label: the change is its own feedback.
- On launch the saved choice is in effect before the window first appears. The first painted frame is
  already in the saved theme. With nothing saved, the default is System.
- The choice is stored with the other local UI preferences (like the current view and "show
  completed"). If the stored value is missing, unreadable or not one of the three options, the app uses
  System. If saving fails, the theme still changes for the current session.
- Native controls rendered by the web view (scrollbars, text fields, date and time pickers) follow the
  effective theme.

## Acceptance criteria
- **AC-1** Default is System
  Given no saved theme choice, When the app starts, Then the theme control shows System and the app
  renders in the macOS appearance (light when macOS is light, dark when macOS is dark).
- **AC-2** Choose Dark while macOS is light
  Given macOS is light and the choice is System, When the user picks Dark in the theme control, Then the
  app renders the dark theme at once, without a reload, and the control shows Dark as selected.
- **AC-3** Choose Light while macOS is dark
  Given macOS is dark and the choice is System, When the user picks Light, Then the app renders the light
  theme at once and the control shows Light as selected.
- **AC-4** Forced theme ignores macOS changes
  Given the choice is Light (or Dark), When the macOS appearance changes, Then the app keeps rendering
  the chosen theme.
- **AC-5** System follows macOS live
  Given the choice is System, When the macOS appearance changes from light to dark (and back), Then the
  app switches theme to match each time, without a reload.
- **AC-6** Back to System
  Given the choice is Dark and macOS is light, When the user picks System, Then the app renders the
  light theme, the control shows System, and a transient "Theme: System" label appears and then goes
  away by itself without taking the focus.
- **AC-7** No label for Light or Dark
  Given any choice, When the user picks Light or Dark, Then no "Theme:" label appears.
- **AC-8** Choice survives a restart
  Given the user picked Dark (or Light, or System), When the app is reloaded or relaunched, Then the
  same choice is in effect and shown by the control.
- **AC-9** No flash of the wrong theme at startup
  Given a saved choice that differs from the macOS appearance, When the app launches, Then the first
  frame the user sees is already in the saved theme.
- **AC-10** Invalid or missing saved value falls back to System
  Given the saved theme value is missing, unreadable or not one of system, light or dark, When the app
  starts, Then the choice is System and the app renders in the macOS appearance.
- **AC-11** Native window follows the choice
  Given macOS is light, When the user picks Dark, Then the native window's translucent backdrop,
  title-bar area and traffic lights render in their dark appearance with no restart. The reverse holds
  for Light while macOS is dark, and picking System returns them to the macOS appearance. This is
  verified on the installed app.
- **AC-12** Native controls follow the effective theme
  Given the choice is Dark while macOS is light, When a native web control is shown (a scrollbar, a
  text field, the reminder time picker), Then it renders in its dark appearance. The same holds for
  Light while macOS is dark.
- **AC-13** Control is available and accessible in every view
  Given the list, week or month view, When the user looks for the theme control, Then it is present,
  has an accessible name, exposes the current choice as selected or checked, and can be operated with
  the pointer.
- **AC-14** Existing views are unaffected
  Given the choice is System, When the existing light and dark checks run (rendered notes, priority
  dots, link colors), Then they pass unchanged.

## Edge cases & errors
- Saving fails (storage unavailable): the theme still changes for this session (Behavior). Next launch
  falls back to System (AC-10).
- Corrupt or unknown stored value: AC-10.
- macOS appearance changes while the app is hidden or in the background: covered by AC-4/AC-5. The
  next frame shown is correct.
- Picking the option that is already selected: no change. No "Theme: System" label is shown when System
  was already the choice (AC-6 only covers a change *to* System).
- A popover (the shortcuts panel, the status or reminder pickers) is open when the theme changes, for
  example while System is chosen and macOS flips: it stays open and repaints in the new theme (AC-5).
- Several builds share the same local preference storage (they share the bundle id), so a dev build and
  the installed app share the saved theme. This is accepted, like the other UI prefs.

## Open questions
- None. The control's placement and visual form are deliberately left to the design phase's 3 options.
