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

# Hide the keyboard shortcuts behind a ? help icon: acceptance criteria

Every acceptance criterion of the shortcut-help feature (the footer of key hints goes away; a `?`
button in the window's corner, or the `?` key, opens a non-modal panel listing the current view's
shortcuts, grouped by purpose and aligned) and where it is tested. It is a UI-only change, so every
criterion is tested end to end in `test/e2e/shortcut-help.spec.ts`, driving the real UI against the
real core (each test with a `// AC-n:` comment). The e2e clock is fixed at Tuesday 2026-12-01.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Hidden by default | Given the app just launched, When the day list, week or month view is shown, Then no key hints are visible and a `?` help icon is visible without scrolling. | e2e: `test/e2e/shortcut-help.spec.ts` (list, week, month) |
| AC-2 | Click reveals the current view's shortcuts | Given the day list, When the user clicks the `?` icon, Then a panel shows every shortcut the day list supports (each key combination with its label, same set as the former footer) plus `?` "shortcuts", under group headings, with every key cell aligned in one column. | e2e: `test/e2e/shortcut-help.spec.ts` |
| AC-3 | Week and month content | Given the week view, When the panel is opened, Then it lists the week's shortcuts and "← → week"; Given the month view, Then it lists "⇧ ↑ ↓ week" and "← → month". | e2e: `test/e2e/shortcut-help.spec.ts` |
| AC-4 | `?` key toggles | Given no text field has focus and the panel is closed, When the user presses `?`, Then the panel opens; When they press `?` again, Then it closes. | e2e: `test/e2e/shortcut-help.spec.ts` |
| AC-5 | `?` in a text field types | Given focus is in the command bar (or a title/notes/new-task field), When the user presses `?`, Then a `?` is typed and the panel does not open. | e2e: `test/e2e/shortcut-help.spec.ts` (command bar, title edit, notes, a week cell's new-task line) |
| AC-6 | Dismissal | Given the panel is open, When the user presses Esc, Then it closes and nothing else happens (an active filter, selection or priority filter is unchanged); When instead they click the icon or click outside the panel, Then it closes. | e2e: `test/e2e/shortcut-help.spec.ts` |
| AC-7 | Not modal | Given the panel is open and a row is selected, When the user presses ↓ (or another shortcut), Then the action happens on the view and the panel stays open. | e2e: `test/e2e/shortcut-help.spec.ts` |
| AC-8 | View switch closes it | Given the panel is open in the day list, When the user switches to week or month, Then the panel is closed in the new view. | e2e: `test/e2e/shortcut-help.spec.ts` (list → week by key, week → month by tab) |
| AC-9 | Accessible toggle | Given any view, Then the `?` icon is a button named "Keyboard shortcuts" whose expanded state is false while closed and true while open. | e2e: `test/e2e/shortcut-help.spec.ts` (list, week, month) |
