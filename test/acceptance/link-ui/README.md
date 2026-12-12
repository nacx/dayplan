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

# Link tasks by click and color the link glyphs: acceptance criteria

Every acceptance criterion of the link-ui feature (the row's link glyph is a colored button that
opens the link popover, in the day list and in the week and month views) and where it is tested.
Every criterion is observed in the UI, so the tests drive the real UI against the real core in
`test/e2e/link-click.spec.ts`. AC-11 (the keyboard flow) is the existing behavior, tested by
`test/e2e/links.spec.ts`. Each test carries a `// AC-n:` comment.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Blocked glyph is colored | Given task B blocks task A and B is unfinished, When the day list shows A, Then A's row shows the Blocked glyph in the blocked token's color, distinct from the high-priority dot's color, in light and in dark theme. | e2e: `test/e2e/link-click.spec.ts` |
| AC-2 | Linked glyph is colored | Given A depends on B (or A blocks B, or B's blocker is finished), When A's row is shown, Then it shows the Linked glyph in the linked token's color, which is neither the blocked, priority nor accent color, in light and in dark theme. | e2e: `test/e2e/link-click.spec.ts` |
| AC-3 | Blocked wins | Given A is blocked by unfinished B and also depends on C, When A's row is shown, Then exactly one link glyph shows, and it is Blocked. | e2e: `test/e2e/link-click.spec.ts` |
| AC-4 | Not color alone | Given a Blocked and a Linked row, Then their glyphs have different shapes and different accessible names ("Blocked…" / "Linked…"), and the blocked tooltip states the number of unfinished blockers. | e2e: `test/e2e/link-click.spec.ts` |
| AC-5 | Done rows dim the glyph | Given a done task that has a link, When its row is shown, Then its link glyph is dimmed like that row's priority dot. | e2e: `test/e2e/link-click.spec.ts` |
| AC-6 | Click the glyph to open the popover | Given A has a link and no row is selected, When the user clicks A's link glyph, Then A becomes the selected row and the link popover opens anchored to A, with the same contents as pressing `l`. | e2e: `test/e2e/link-click.spec.ts` |
| AC-7 | Hidden glyph on unlinked rows | Given task A has no links, When A's row is neither hovered nor selected, Then no link glyph is visible; When the row is hovered or selected, Then a faint link glyph is visible, and clicking it opens the link popover on A. | e2e: `test/e2e/link-click.spec.ts` |
| AC-8 | Link by mouse end to end | Given A has no links, When the user clicks A's link glyph, picks "Blocked by", and clicks unfinished task B in the candidates, Then A is blocked by B and A's row shows the Blocked glyph without a reload, and one undo removes the link. | e2e: `test/e2e/link-click.spec.ts` |
| AC-9 | Click again closes | Given the link popover is open on A, When the user clicks A's link glyph, Then the popover is closed and stays closed; When the user then clicks B's glyph, Then the popover opens on B (B selected). | e2e: `test/e2e/link-click.spec.ts` |
| AC-10 | Glyph click has no side effects | Given A is collapsed and not being edited, When the user clicks A's link glyph, Then A doesn't expand, doesn't enter title editing, and its status, priority and title are unchanged. | e2e: `test/e2e/link-click.spec.ts` |
| AC-11 | Keyboard flow unchanged | Given A is selected in the day list, When the user presses `l`, links a task and presses Esc, Then the popover behaves as before and focus and selection return to A. | e2e: `test/e2e/links.spec.ts` |
| AC-12 | `l` in the calendar | Given the week view (and, separately, the month view) with task A selected, When the user presses `l`, Then the link popover opens anchored to A; choosing B links them and A's glyph updates in place. | e2e: `test/e2e/link-click.spec.ts` |
| AC-13 | Glyph click in the calendar | Given the week view with linked task A in a cell, When the user clicks A's link glyph, Then A is selected and the link popover opens on A. | e2e: `test/e2e/link-click.spec.ts` |
| AC-14 | Compact rows stay clean | Given the month view with linked, unselected task A in a compact cell row, When the row is hovered or not, Then no link glyph is shown; When A is selected, Then its glyph shows and can be clicked. | e2e: `test/e2e/link-click.spec.ts` |
| AC-15 | Calendar popover closes with its row | Given the link popover is open on A in a calendar view, When its task goes away (deleted by another client) or the period changes, Then the popover closes. | e2e: `test/e2e/link-click.spec.ts` |
| AC-16 | Calendar hints | Given the week or month view, Then the keyboard shortcuts (the shortcuts panel since shortcut-help) include `l` → link. | e2e: `test/e2e/link-click.spec.ts` |
| AC-17 | Tokens in both themes | Given light and dark themes, Then the blocked and linked glyph colors come from named tokens defined for both themes, and each has at least 3:1 contrast against the row, selected-row and hover backgrounds. | e2e: `test/e2e/link-click.spec.ts` |
