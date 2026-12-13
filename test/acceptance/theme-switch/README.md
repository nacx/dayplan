<!--
  Copyright 2026 Ignasi Barrera

  Licensed under the Apache License, Version 2.0 (the "License");
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
-->

# Choose the light or dark theme from the app: acceptance criteria

Every acceptance criterion of the theme-switch feature (a System / Light / Dark choice in an
Appearance menu at the window's corner, applied at once to the web content and the native window,
remembered across launches) and where it is tested. It is a UI-only change with no API surface, so
the web criteria are tested end to end in `test/e2e/theme-switch.spec.ts`, driving the real UI
against the real core (each test with a `// AC-n:` comment; the macOS appearance is emulated with
`page.emulateMedia`). The native window (AC-11) has no browser equivalent: it is covered by unit
tests of the shell bridge and `appearanceOf`, and checked on the installed app.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Default is System | Given no saved theme choice, When the app starts, Then the theme control shows System and the app renders in the macOS appearance. | e2e: `test/e2e/theme-switch.spec.ts`; unit: `ui/src/lib/theme.svelte.test.ts` |
| AC-2 | Choose Dark while macOS is light | Given macOS is light and the choice is System, When the user picks Dark, Then the app renders dark at once, without a reload, and the control shows Dark as selected. | e2e (list, week, month) |
| AC-3 | Choose Light while macOS is dark | Given macOS is dark and the choice is System, When the user picks Light, Then the app renders light at once and the control shows Light as selected. | e2e |
| AC-4 | Forced theme ignores macOS changes | Given the choice is Light (or Dark), When the macOS appearance changes, Then the app keeps rendering the chosen theme. | e2e; unit; installed app |
| AC-5 | System follows macOS live | Given the choice is System, When the macOS appearance changes (and back), Then the app switches to match each time, without a reload. | e2e; unit; installed app |
| AC-6 | Back to System | Given the choice is Dark and macOS is light, When the user picks System, Then the app renders light, the control shows System, and a transient "Theme: System" label appears and goes away by itself without taking the focus. | e2e; installed app |
| AC-7 | No label for Light or Dark | Given any choice, When the user picks Light or Dark, Then no "Theme:" label appears. | e2e |
| AC-8 | Choice survives a restart | Given the user picked a theme, When the app is reloaded or relaunched, Then the same choice is in effect and shown. | e2e; unit |
| AC-9 | No flash of the wrong theme at startup | Given a saved choice that differs from the macOS appearance, When the app launches, Then the first frame is already in the saved theme. | e2e; installed app |
| AC-10 | Invalid or missing saved value falls back to System | Given the saved value is missing, unreadable or not system, light or dark, When the app starts, Then the choice is System. | e2e; unit |
| AC-11 | Native window follows the choice | Given macOS is light, When the user picks Dark, Then the native window's backdrop, title-bar area and traffic lights render dark with no restart (the reverse for Light; System returns them to macOS). | unit: `ui/src/lib/shell.test.ts`, `appearance_test.go`; installed app |
| AC-12 | Native controls follow the effective theme | Given Dark while macOS is light (or the reverse), When a native web control is shown, Then it renders in that theme. | e2e (`color-scheme`); installed app |
| AC-13 | Control is available and accessible in every view | Given the list, week or month view, Then the theme control is present, has an accessible name, exposes the current choice as checked, and works with the pointer. | e2e (list, week, month); unit: `ThemeMenu.test.ts` |
| AC-14 | Existing views are unaffected | Given the choice is System, When the existing light and dark checks run, Then they pass unchanged. | e2e: `link-click`, `markdown-notes`, `priority-marker` specs |
