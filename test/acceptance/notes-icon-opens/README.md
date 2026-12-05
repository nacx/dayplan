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

# Open notes by clicking the notes icon: acceptance criteria

Every acceptance criterion of the notes-icon-opens feature (a click on a row's notes glyph opens
the notes, like the disclosure) and where it is tested. Every criterion is observed in the UI, so
the tests drive the real UI against the real core in `test/e2e/notes-glyph.spec.ts`. The glyph's
markup and its click are also covered by UI unit tests in
`ui/src/lib/components/TaskRow.test.ts`. Each test carries a `// AC-n:` comment.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Click the glyph to open the notes | Given a day list with a task that has notes, and the row collapsed, When the user clicks the row's notes glyph, Then the row is selected and expanded, the task's notes show (rendered, with the focus on them, when not blank; the editing field with the caret in it when blank, as markdown-notes settles for every way to expand). | e2e: `test/e2e/notes-glyph.spec.ts`; unit (a click calls `onexpand`; it opens rendered notes focused, or the field when blank): `ui/src/lib/components/TaskRow.test.ts` |
| AC-2 | Click the glyph again to close the notes | Given a task whose row was expanded by clicking its notes glyph, and the user typed more text in the notes, When the user clicks the notes glyph again, Then the row collapses, and the edited notes are saved (they survive a reload). | e2e (reload): `test/e2e/notes-glyph.spec.ts` |
| AC-3 | Only one row stays expanded | Given two tasks with notes, the first row expanded, When the user clicks the second row's notes glyph, Then the second row is selected and expanded with the focus in its notes (rendered when not blank), and the first row is collapsed. | e2e: `test/e2e/notes-glyph.spec.ts` |
| AC-4 | The click doesn't edit the task | Given a task with notes, When the user clicks its notes glyph, Then the title is not put in edit mode, and the task's title, status, priority and day are unchanged. | e2e: `test/e2e/notes-glyph.spec.ts`; unit (neither `onselect` nor `onedit` is called): `ui/src/lib/components/TaskRow.test.ts` |
| AC-5 | The glyph says what it does | Given a task with notes, Then its notes glyph is exposed as a button with an accessible name different from the disclosure's, reporting expanded = false when collapsed and expanded = true after it is clicked. | e2e: `test/e2e/notes-glyph.spec.ts`; unit: `ui/src/lib/components/TaskRow.test.ts` |
| AC-6 | Same behaviour in the week and month views | Given the week view with a task that has notes in the focused (wide) day column, and the month view with a selected task that has notes, When the user clicks that row's notes glyph, Then the row expands with the focus in its notes (rendered when not blank), and a second click collapses it, as in AC-1 and AC-2. | e2e: `test/e2e/notes-glyph.spec.ts` |
| AC-7 | Existing ways in still work | Given a task with notes, When the user uses the disclosure chevron, or Shift+Enter on the selected row, and Esc in the notes, Then they expand and collapse the row as before. | e2e: `test/e2e/notes-glyph.spec.ts` |
