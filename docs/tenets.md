# dayplan design tenets

dayplan is a minimalist day planner built around one list. These tenets decide every product
and engineering trade-off. A change that breaks one needs an explicit decision (an ADR).

## Experience

1. **In place, always.** Clicking a row edits it right there. Expanding a row reveals notes,
   subtasks and links directly below it. No modals, no separate pages, no full editor: the
   user never loses sight of the surrounding list or calendar.
2. **One screen.** List, week and month are views of the same tasks on one screen, switched
   with a key or tab. The only overlays allowed are small popovers anchored to the thing they
   edit (a date, a link), or to the control that shows them (the shortcuts), closed with Esc.
3. **Minimum clicks, keyboard parity.** Every action is at most one click or one key away from
   where the user is looking. Clicking the empty line below the list adds a task; Enter adds
   a sibling; Tab / Shift+Tab nest and un-nest; single keys cycle priority and phase; `x` or a
   click on the check glyph completes. Every action has a key binding.
4. **Direct manipulation.** Reorder, nest and move-to-another-day are drag and drop, with the
   same behaviour in every view and a keyboard equivalent for each.
5. **No confirmations, everything undoable.** Delete, complete, move and postpone happen
   immediately; Cmd+Z undoes them, across views.
6. **Done gets out of the way.** A completed task stays visible for a short grace period
   (~600 ms, so a mis-click is easy to undo), then hides. One "show completed" toggle (a key,
   plus a quiet header control) brings completed tasks back, dimmed and in place, in every view.
7. **Minimal chrome.** Text first. Metadata (priority, phase, blocked, carried over) shows as
   small glyphs; details appear only on demand.
8. **Day-granular.** Tasks belong to days, not times. Order within a day is set by the user and
   stays stable.
9. **Never make the user wait.** No spinners, no loading states, no lag. Budgets:
   - interactive within 300 ms of a cold start;
   - visual feedback within one frame (< 16 ms) of a key or click;
   - drag at 60 fps; view switches < 50 ms;
   - updates are optimistic: persistence never blocks the UI.

   A regression against a budget is a bug.
10. **Find anything instantly.** `/` filters the current view in place as you type; a jump-to
    action reaches any task or day without leaving the screen.
11. **Minimal but beautiful.** Polish is a requirement, not a nice-to-have: system font, generous
    spacing, a restrained palette in light and dark, fast and subtle motion (120–160 ms, FLIP
    for reorders and moves) that respects reduced motion. See [design.md](design.md).

## Engineering

12. **Local.** Data never leaves the machine. Storage sits behind an interface, so sync can come
    later without touching the rest.
13. **Headless core, contract-first API.** All behaviour (domain rules, commands, undo, change
    notifications) lives in a Go core that knows nothing about any UI. Consumers reach it only
    through a formal, versioned Protobuf API. The desktop UI is one consumer; a phone or web UI,
    or a CLI, must be addable later without reworking the core (not a goal now).
14. **Decoupled layers, few abstractions.** Each layer talks to the next only through an
    explicit interface with its own plain types: no Wails, SQLite or wire types cross a
    boundary. Add an interface only at a seam where a different implementation is plausible
    (transport, storage, clock, change notifications), never for its own sake. Import rules are
    enforced in CI. See [architecture.md](architecture.md).
