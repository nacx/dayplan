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

# 26. The shortcuts behind a ? popover

**Status:** accepted (2026-12-12), amends tenet 2 (`docs/tenets.md`); amended by
[0027](0027-theme-choice.md): the corner also holds the Appearance button, left of the `?`

**Context.** Every view ended in a footer of about 18 key hints (#57). It was always on screen,
wrapped into several lines in the list, and was noise once the keys were learned (tenet 7). The
keys still need to be discoverable from the app (tenet 3). Tenet 2 allowed only "small popovers
anchored to the thing they edit", and every popover so far took the focus and kept the keys to
itself while open (`StatusMenu`, `LinkPopover`, the reminder and repeat popovers).

**Decision.**
- **A ? in the window's corner shows the shortcuts.** A small round `?` button is fixed to the
  window's bottom-right corner, in the strip `main`'s bottom padding keeps free in every view, so
  it never covers content. A click or the `?` key (outside a text field) opens the shared
  `Popover` above it, listing the shown view's keys grouped as Move, Edit, Status and View, keys
  right-aligned in one column and labels in the next. Its data is `shortcutsFor(mode)`
  (`ui/src/lib/shortcuts.ts`): a new key updates it together with `docs/design.md`'s Keys.
- **It informs, so it is not modal.** It takes no focus, holds no controls and stops no keys:
  every key and click keeps acting on the view while it is open. It is the one exception to the
  rule that a popover keeps the keys while it has the focus; a click inside it focuses its root,
  and keys still pass through.
- **App owns it.** The open state lives in `App.svelte`, since a view's header remounts on a
  switch between the list and a grid. App's window `keydown` toggles it on `?` and closes it on
  Esc, and only closes it: Esc does nothing else then. This relies on App's window listener being
  added before the views' (they mount after the store is ready) and on the views skipping a key
  whose default was prevented. A row popover's Esc still closes that popover first. A press
  outside closes it (and still acts on what it hits), as does a switch of view. It always starts
  closed.

**Consequences.** Tenet 2 now reads "small popovers anchored to the thing they edit, or to the
control that shows them (the shortcuts)". The views' content runs down to the bottom padding
where the footer was. In WebKit a native drag fires no `dragover` in the last ~40 px above the
window's bottom, so a column's drag auto-scroll works in the upper part of its edge zone only.
Tests that read the footer read the panel instead.
