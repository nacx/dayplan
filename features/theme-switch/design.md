# Design: Choose the light or dark theme from the app
Spec: ./spec.md · Exemplars: `2a69f65`/`a65ed2d` (UI-only feature with a pref-backed `.svelte.ts` state owned by App: `ViewState`, `PriorityFilter`), `9d0241c` (the corner `?` + `Popover`, ADR 0026), `5d6fa8e` (a UI → Go shell event through `ShellBridge`, ADR 0024) · Visual option: **A, corner menu** (settled; prototype `./design-options.html`)

## Overview
This is a UI-only feature. It has no API, core, store or data-model change. A new pref-backed `ThemeState`
(`ui/src/lib/theme.svelte.ts`, over the pure `ui/src/lib/theme.ts`) holds the choice
(`system | light | dark`, pref `dayplan.theme`, default `system`). It resolves the **effective** theme from
the choice and the **system appearance**. In the app, Go pushes the system appearance as a shell fact,
`theme:system`: `app.Env.IsDarkMode()` after `shell:ready` and on every `events.Common.ThemeChanged`. That
source is authoritative, because once the window's appearance is forced, WebKit's `prefers-color-scheme`
reports the forced value (design critique ARCH-1). An injected `matchMedia("(prefers-color-scheme: dark)")`
gives the initial value and is the only source in the browser and e2e. Once the shell has spoken, its value
wins. `ThemeState` writes the effective theme to `<html data-theme="light|dark">` **synchronously**: in its
constructor, in `choose`, and in each system-appearance callback. `tokens.css` keys the dark palette on `:root[data-theme="dark"]`
instead of the media query, so a forced choice overrides macOS and System still follows it, with one
palette block. `color-scheme` follows the attribute, so native web controls follow too (AC-12).
The native window follows through a new **shell fact** event, `theme:set` (UI → Go, ADR 0024's
`ShellBridge`). `main.go` hands it to a small darwin+cgo file that sets `NSWindow.appearance` (nil, Aqua or
DarkAqua) on the main thread, through Wails' exported `NativeWindow()`, because Wails 3.1 has no public
setter. The control is `ThemeMenu.svelte`: a round 24px corner button left of the `?` that shows the
current choice's glyph. It opens the shared `Popover` with `role="menu"` and three `menuitemradio` items.
Choosing System *as a change* raises the existing `Notice` with "Theme: System".
No flash at startup: App constructs `ThemeState` in its top-level script, so the attribute is set and
`theme:set` is emitted before mount. The window stays hidden until the UI's own `Window.Show()`.

## Diagrams

Placement. Legend: **solid accent = new**, **dashed = changed**, grey = existing.
```mermaid
flowchart LR
  subgraph UI["ui/ (Svelte)"]
    App["App.svelte"]:::changed
    TS["theme.svelte.ts<br/>ThemeState"]:::new
    TT["theme.ts<br/>Theme, THEMES, effectiveTheme"]:::new
    TM["ThemeMenu.svelte"]:::new
    POP["Popover.svelte"]:::existing
    NOT["Notice.svelte"]:::existing
    STORE["TaskStore.notify()"]:::changed
    PREFS["prefs.ts<br/>loadPrefChoice / savePrefChoice"]:::existing
    SHELL["shell.ts<br/>ShellBridge.setTheme"]:::changed
    TOK["tokens.css<br/>:root[data-theme=dark]"]:::changed
  end
  subgraph MAIN["package main (composition, Wails)"]
    MG["main.go<br/>theme:set handler,<br/>theme:system push"]:::changed
    AP["appearance_darwin.go<br/>setAppearance (cgo)"]:::new
    AO["appearance_other.go<br/>no-op"]:::new
  end
  MQ[["WebKit matchMedia<br/>prefers-color-scheme"]]:::existing
  NS[["NSWindow.appearance<br/>(via NativeWindow())"]]:::existing
  ENV[["Wails Env.IsDarkMode()<br/>Common.ThemeChanged"]]:::existing
  App --> TS
  TS --> TT
  SHELL --> TT
  MG --> ENV
  MG -- "theme:system" --> SHELL
  App --> TM
  TM --> POP
  App --> NOT
  App --> STORE
  TS --> PREFS
  TS --> SHELL
  TS --> MQ
  TS -- "data-theme" --> TOK
  SHELL -- "theme:set" --> MG
  MG --> AP
  AP --> NS
  classDef new fill:#f2541b,color:#fff,stroke:#f2541b
  classDef changed fill:#fff,stroke:#f2541b,stroke-dasharray:4 3,color:#18181b
  classDef existing fill:#e4e4e7,stroke:#a1a1aa,color:#18181b
```

Interfaces and implementations.
```mermaid
classDiagram
  class ShellBridge {
    <<interface>>
    +onReveal(cb) () => void
    +notificationsAllowed(cb) () => void
    +checkNotifications() void
    +openNotificationSettings() void
    +ready() void
    +setTheme(theme: Theme) void
    +onSystemTheme(cb) () => void
  }
  class SystemScheme {
    <<interface>>
    +matches: boolean
    +addEventListener("change", cb) void
    +removeEventListener("change", cb) void
  }
  class ThemeState {
    +choice: Theme
    +system: Effective
    +effective: Effective
    +choose(t: Theme) boolean
    +destroy() void
  }
  class wailsShell
  class fakeShell
  wailsShell ..|> ShellBridge
  fakeShell ..|> ShellBridge
  ThemeState --> ShellBridge : setTheme, onSystemTheme (authoritative)
  ThemeState --> SystemScheme : initial value, fallback when the shell is silent
  App --> ThemeState : owns, choose()
  App --> ThemeMenu : choice, system, onchoose
```

Interaction: picking a theme (AC-2, AC-6, AC-11), and the storage-failure path.
```mermaid
sequenceDiagram
  actor U as User
  participant M as ThemeMenu
  participant A as App
  participant T as ThemeState
  participant P as prefs.ts
  participant S as ShellBridge (wailsShell)
  participant G as main.go (theme:set)
  participant N as setAppearance (cgo)
  U->>M: click corner button, choose "Dark"
  M->>A: onchoose("dark")
  A->>T: choose("dark")
  T->>T: choice = "dark" → effective "dark"
  T->>T: documentElement.dataset.theme = "dark"
  T->>P: savePrefChoice("dayplan.theme", "dark")
  alt storage throws
    P-->>T: swallowed (theme still applied this session)
  end
  T->>S: setTheme("dark")
  S->>G: Events.Emit("theme:set", "dark")
  alt outside the app (browser, e2e)
    G-->>S: emit rejects → errors.warn, UI carries on
  else in the app
    G->>N: InvokeSync(setAppearance(window.NativeWindow(), dark))
    N-->>G: NSWindow.appearance = DarkAqua (backdrop, title bar, traffic lights repaint)
  end
  T-->>A: true (changed)
  A->>A: t == "system"? store.notify("Theme: System") : nothing
  M->>M: Popover closes, focus back to the corner button
```

Interaction: startup with no flash (AC-8, AC-9, AC-10) and System following macOS live (AC-5).
```mermaid
sequenceDiagram
  participant W as Go (window Hidden)
  participant A as App (top-level script)
  participant T as ThemeState
  participant Q as matchMedia
  participant S as ShellBridge
  A->>T: new ThemeState({ root, scheme: matchMedia(...), shell })
  T->>T: choice = loadPrefChoice("dayplan.theme", "system", THEMES)
  T->>Q: matches? and addEventListener("change")
  T->>T: data-theme = effective
  T->>S: setTheme(choice)
  S->>W: theme:set → NSWindow.appearance
  A->>A: mount, onMount: shell.ready(), store.start()
  S->>W: shell:ready
  W-->>S: theme:system {dark: Env.IsDarkMode()}
  S-->>T: onSystemTheme(dark) → shell is now authoritative
  A->>W: Window.Show() (after the first load and paint)
  Note over W,T: later, macOS flips (any choice)
  W-->>S: Common.ThemeChanged → theme:system {dark: true}
  S-->>T: system = "dark"
  T->>T: choice == system? data-theme = "dark" : unchanged (AC-4)
  Note over Q,T: browser / e2e: no shell answer, so Q's change events drive system
  Q-->>T: change → system (ignored once the shell has spoken)
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|-----------|--------------|-------------|----------------|
| `ui/src/lib/theme.ts` (`Theme`, `Effective`, `THEMES`, `THEME_NAMES`, `effectiveTheme`) | UI lib (pure) | new | Plain types and the pure rule, imported by both `shell.ts` and `theme.svelte.ts` (no seam → state import, ARCH-4) |
| `ui/src/lib/theme.svelte.ts` (`THEME_PREF`, `THEME_SYSTEM_NOTICE`, `SystemScheme`, `ThemeState`) | UI lib | new | Holds the choice (pref-backed), tracks the system appearance (shell first, `matchMedia` fallback), writes `data-theme` synchronously, tells the shell |
| `ui/src/lib/theme.test.ts`, `theme.svelte.test.ts` | UI test | new | `effectiveTheme` table; default, choose, persist, fallback, storage failure, live system follow from the scheme and from the shell, shell wins over the scheme, shell calls, `choose` return |
| `ui/src/lib/components/ThemeMenu.svelte` (+ `.test.ts`) | UI component | new | The corner button (current glyph, `aria-label="Appearance: <Name>"`, `aria-haspopup="menu"`, `aria-expanded`) and the `Popover role="menu"`: a title line "Appearance" and three `menuitemradio` (glyph, name, ✓). ↑/↓/Home/End move, Enter/Space choose, every key but Esc stops at the menu, focus goes back to the button. System's row shows a quiet "Light now" / "Dark now" hint |
| `ui/src/App.svelte` | UI | changed | Constructs `ThemeState` at top level (before `shell` is used by anything that shows the window). Owns the `appearance` open state next to `help`: opening either closes the other, and both close on a view switch. Mounts `ThemeMenu` beside `ShortcutHelp`. On a change to System calls `store.notify(THEME_SYSTEM_NOTICE)`. `theme.destroy()` on unmount |
| `ui/src/lib/stores/tasks.svelte.ts` | UI store | changed | A public `notify(text: string)` that sets `notice = { text, id: ++#noticeId }`, so the one `Notice` serves both producers. `ROLLBACK_NOTICE` call sites use it |
| `ui/src/lib/shell.ts` | UI seam | changed | `ShellBridge.setTheme(theme)` and `onSystemTheme(cb)`; `THEME_SET = "theme:set"`, `THEME_SYSTEM = "theme:system"`; `wailsShell` emits with data and parses `{dark: boolean}` (anything else is ignored); `fakeShell` records `theme` (last value) and drives `systemTheme(dark)` by hand |
| `ui/src/styles/tokens.css` | UI tokens | changed | The dark block moves from `@media (prefers-color-scheme: dark) { :root }` to `:root[data-theme="dark"] { …; color-scheme: dark }`, plus `:root[data-theme="light"] { color-scheme: light }`. No colour value changes |
| `main.go` | composition | changed | `eventThemeSet = "theme:set"` and `eventThemeSystem = "theme:system"` in the event list. `app.Event.On(eventThemeSet, …)` → `appearanceOf(e.Data)` → `setAppearance(window, a)`. `uiShell.ready()` also pushes `systemThemeEvent{Dark: app.Env.IsDarkMode()}`, and `OnApplicationEvent(events.Common.ThemeChanged, …)` pushes it again (only after ready) |
| `appearance.go` (package main) | composition | new | `type appearance int` (`appearanceSystem`, `appearanceLight`, `appearanceDark`) and `appearanceOf(data any) (appearance, bool)`: accepts exactly `"system" | "light" | "dark"` |
| `appearance_darwin.go` (`//go:build darwin && cgo`) | composition, platform | new | cgo preamble (`-x objective-c`, `-framework Cocoa`): `setWindowAppearance(void*, int)` → `[win setAppearance: nil / Aqua / DarkAqua]`; Go `setAppearance(w *application.WebviewWindow, a appearance)` runs it in `application.InvokeSync` and ignores a nil `NativeWindow()` |
| `appearance_other.go` (`//go:build !darwin || !cgo`) | composition, platform | new | No-op `setAppearance`, so CI's Linux purego lint/test never compile cgo |
| `appearance_test.go` (package main) | test | new | Table test of `appearanceOf` (the repo's first root `_test.go`; `make test-unit` already runs `.`) |
| `test/e2e/theme-switch.spec.ts` | e2e | new | The UI ACs (below), in the list, week and month views |
| `test/acceptance/theme-switch/README.md` | docs/tests | new | The AC list and where each is tested (no API tests: UI-only, like `shortcut-help`) |
| `docs/adr/0027-theme-choice.md` | docs | new | See Proposed ADRs |
| `docs/design.md`, `docs/architecture.md` | docs | changed | design.md: the Color line ("light and dark via `prefers-color-scheme`" → choice + data-theme), the corner strip now holding two buttons, the Appearance menu. architecture.md: `theme:set` in the shell-facts event list; the darwin appearance file |

## Interfaces & contracts
```ts
// ui/src/lib/theme.ts (pure)
export type Theme = "system" | "light" | "dark";
export type Effective = "light" | "dark";
export const THEMES: readonly Theme[] = ["system", "light", "dark"];
export const THEME_NAMES: Record<Theme, string> = { system: "System", light: "Light", dark: "Dark" };
/** The theme the window shows: the choice, or the system's for "system". */
export function effectiveTheme(choice: Theme, system: Effective): Effective;

// ui/src/lib/theme.svelte.ts
export const THEME_PREF = "dayplan.theme";
export const THEME_SYSTEM_NOTICE = "Theme: System";
/** The webview's system appearance query (window.matchMedia("(prefers-color-scheme: dark)")); a fake in tests. */
export type SystemScheme = Pick<MediaQueryList, "matches" | "addEventListener" | "removeEventListener">;

export class ThemeState {
  /**
   * Loads the pref (unknown/missing/unreadable → "system"), takes the initial system appearance from
   * scheme.matches, writes data-theme, tells the shell the choice and subscribes to both sources.
   */
  constructor(opts: {
    root: HTMLElement;
    scheme: SystemScheme;
    shell: Pick<ShellBridge, "setTheme" | "onSystemTheme">;
  });
  readonly choice: Theme;          // $state
  readonly system: Effective;      // $state: the shell's value once it has sent one, else the scheme's
  readonly effective: Effective;   // $derived(effectiveTheme(choice, system))
  /** Sets, applies, saves and tells the shell; false (and nothing happens) when t is already the choice. */
  choose(t: Theme): boolean;
  /** Removes the scheme listener and the shell subscription. */
  destroy(): void;
}
```
`ThemeState` writes `root.dataset.theme = effectiveTheme(choice, system)` with explicit, **synchronous**
calls in the constructor, in `choose`, in the scheme `change` listener and in the `onSystemTheme`
callback. It doesn't use an effect (ARCH-2), so the attribute is set before mount and before an e2e poll
reads. After the first `onSystemTheme` call the scheme listener is ignored: in the app, WebKit's media
query mirrors the forced window appearance. `shell.setTheme(choice)` is sent in the constructor and on
every `choose` that changes the value, never on a system change (Go then keeps nil, which follows macOS).

```ts
// ui/src/lib/shell.ts (additions; imports Theme from ./theme)
export interface ShellBridge {
  /* … */
  /** Sets the native window's appearance (nil for "system"). */
  setTheme(theme: Theme): void;
  /** Calls cb with each macOS appearance the shell pushes (dark or not); returns the unsubscribe. */
  onSystemTheme(cb: (dark: boolean) => void): () => void;
}
const THEME_SET = "theme:set";
const THEME_SYSTEM = "theme:system";
// wailsShell: setTheme: (t) => emit(THEME_SET, t)  (emit gains an optional data argument);
//   onSystemTheme: events.On(THEME_SYSTEM, (e) => typeof e.data?.dark === "boolean" && cb(e.data.dark))
// fakeShell: setTheme records `theme: Theme | undefined`; `systemTheme(dark)` calls the subscribers
```

```svelte
<!-- ui/src/lib/components/ThemeMenu.svelte props -->
{ choice: Theme; system: Effective; open: boolean;
  ontoggle: () => void; onclose: () => void; onchoose: (t: Theme) => void }   // all required
```

```ts
// ui/src/lib/stores/tasks.svelte.ts (addition)
/** Shows a quiet notice (a distinct value each time, so a repeat restarts its timer). */
notify(text: string): void;
```

```go
// appearance.go (package main)
type appearance int
const (
	appearanceSystem appearance = iota // nil: follow macOS
	appearanceLight                    // NSAppearanceNameAqua
	appearanceDark                     // NSAppearanceNameDarkAqua
)
// appearanceOf reads a theme:set payload: exactly "system", "light" or "dark".
func appearanceOf(data any) (appearance, bool)

// appearance_darwin.go / appearance_other.go
func setAppearance(w *application.WebviewWindow, a appearance)

// main.go
eventThemeSet    = "theme:set"    // UI → Go: "system" | "light" | "dark"
eventThemeSystem = "theme:system" // Go → UI: systemThemeEvent

// systemThemeEvent tells the UI the macOS appearance (not the window's, which a theme may force).
type systemThemeEvent struct {
	Dark bool `json:"dark"`
}

app.Event.On(eventThemeSet, func(e *application.CustomEvent) {
	if a, ok := appearanceOf(e.Data); ok { setAppearance(window, a) } else { logger.Warn("theme:set", "data", e.Data) }
})
// uiShell.ready(): after flushing the pending reveal, u.systemTheme()
// app.Event.OnApplicationEvent(events.Common.ThemeChanged, func(*application.ApplicationEvent) { bridge.systemTheme() })
// (*uiShell).systemTheme(): if ready, Emit(eventThemeSystem, systemThemeEvent{Dark: u.app.Env.IsDarkMode()})
```
`Env.IsDarkMode()` reads `NSUserDefaults AppleInterfaceStyle` (Wails `application_darwin.go:73-85`), and
`Common.ThemeChanged` comes from `AppleInterfaceThemeChangedNotification` (`application_darwin.go:58`,
`events_common_darwin.go:9`). Neither depends on the window's appearance.

CSS contract (`tokens.css`): the light palette stays on bare `:root` (`color-scheme: light dark` there
becomes the no-JS fallback). `:root[data-theme="light"] { color-scheme: light }` and
`:root[data-theme="dark"] { <the same 25 dark declarations>; color-scheme: dark }`. No component rule changes.

## Data model & migrations
None. The pref `dayplan.theme` lives in WebKit localStorage through `prefs.ts`, like `dayplan.view`.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|------------|--------|------------------------|---------------|
| Persist a 3-way choice | reuse | `loadPrefChoice`/`savePrefChoice` (`ui/src/lib/prefs.ts`) | Allowlisted enum with try/catch: AC-10 and storage failure come for free |
| Pref-backed state owned by App | reuse (pattern) | `ViewState` (`view.svelte.ts:155-190`), `PriorityFilter` | Same shape: a `.svelte.ts` class built at App's top level |
| Corner button + anchored overlay | reuse | `Popover.svelte` (`role="menu"`, `align="end"`, `inside`), the `.help` button styles (`ShortcutHelp.svelte:99-127`) | The corner button copies `.help`'s look; offset by `24px + var(--space-2)` |
| Radio menu items | reuse (pattern) | `StatusMenu.svelte` (`menuitemradio`, roving highlight, ✓ mark, stops every key but Esc) | The same look and key contract. Not reused as a component: it is task-status specific (note line, numbers) |
| Transient notice | extend | `TaskStore.notify(text)` + the one `Notice` mount (`App.svelte:198`) | `#noticeId` is private. A public `notify` keeps notices distinct values (conventions "Notices") and avoids a second, overlapping `Notice` |
| UI → shell event | extend | `ShellBridge` (`shell.ts`) + `uiShell` events in `main.go` | ADR 0024: shell facts go through the bridge. A theme is a shell fact (window appearance), not planner data |
| Native window appearance | new | `appearance_darwin.go` / `appearance_other.go` | Wails 3.1 exports no setter (only `NativeWindow()` and `InvokeSync`). Platform split mirrors `bundle_darwin.go`/`bundle_other.go` |
| System appearance tracking | new + extend | `ShellBridge.onSystemTheme` (authoritative, Go `Env.IsDarkMode()` + `Common.ThemeChanged`), `SystemScheme` seam (fallback) | The webview's media query mirrors a forced window, so the shell is the source of truth in the app. Nothing in `ui/src` listens to `matchMedia` today; it is injected for tests |
| Twin mechanism in the other language | checked | n/a | The Go side has no theme state: it only maps the payload. Nothing to extract |
| Pending extraction duties in the area | checked | conventions "Row-anchored popover hosts" | That duty covers row-anchored popovers in TaskList/CalendarGrid. ThemeMenu is App-level like ShortcutHelp, so the duty doesn't apply here |

## Architecture compliance
| Rule | How this design honors it |
|------|---------------------------|
| UI reaches the core only through the Connect client; Wails events carry shell facts only (ADR 0024) | `theme:set` carries a window appearance and `theme:system` the macOS appearance: no planner data. No API change |
| `@wailsio/runtime` values only in `App.svelte`; lib seams take types (ADR 0023) | `theme.svelte.ts` imports no runtime and takes the `ShellBridge`. `matchMedia` and `document.documentElement` are injected by App |
| Only `prefs.ts` touches localStorage | `ThemeState` uses `loadPrefChoice`/`savePrefChoice`. No inline `<head>` script reading storage |
| Wails imported only by package main | The appearance files are package main. No new adapter, so no depguard block |
| CI lint/test on Linux with `-tags=purego` | The cgo file is `darwin && cgo`; `appearance_other.go` covers everything else |
| Tenets: in place, no modal, never wait | The menu is a `Popover`. The change is immediate and synchronous in the UI. The Go call is fire-and-forget |
| Tokens for colours; glyphs 14×14 `currentColor` | No new colours. The three glyphs are inline SVG `viewBox="0 0 16 16"` stroked with `currentColor` at the `.help`/ViewTabs sizes (as in the prototype) |
| Popover keys convention | Focus sits on the menu (not a text field), so every key except Esc stops at the menu |
| Every feature updates `docs/design.md` + `docs/architecture.md` and writes an ADR | Listed in the components table and ADR 0027 |

## AC → component map
| AC | Components | Test level |
|----|------------|-----------|
| AC-1 default System | `ThemeState` ctor, tokens | unit (`theme.test.ts`), e2e (emulate light/dark, read `--bg` and the button's name) |
| AC-2 Dark while macOS light | ThemeMenu → App → `ThemeState.choose` → `data-theme` | unit, e2e (in the list, week and month views) |
| AC-3 Light while macOS dark | same | unit, e2e |
| AC-4 forced ignores macOS | `ThemeState` system callbacks | unit (fake scheme change and `fakeShell.systemTheme`), e2e (`emulateMedia` flip), installed app (flip macOS while Dark is chosen) |
| AC-5 System follows live | `ThemeState` system callbacks; Go `ThemeChanged` → `theme:system` | unit (both sources; the shell wins once it has spoken), e2e (`emulateMedia` flip, no reload), installed app (flip macOS while System is chosen, and after coming back from a forced theme) |
| AC-6 back to System + notice | App → `store.notify` → `Notice` | unit (App wiring via `choose` return + `notify`), e2e (`getByRole("status")` text, `page.clock.fastForward(5000)` → empty, focus stays on the button) |
| AC-7 no label for Light/Dark | App | e2e |
| AC-8 survives restart | `prefs.ts` via `ThemeState` | unit, e2e (`page.reload()`) |
| AC-9 no flash | `ThemeState` built at App top level, before mount and `Window.Show()` | e2e (`addInitScript` seeds `dayplan.theme`; assert `data-theme` and `--bg` at `DOMContentLoaded`, via an init script that records them) + installed-app check (launch with Dark saved while macOS is light; screencapture the first frame) |
| AC-10 invalid → System | `loadPrefChoice` allowlist | unit, e2e (seed `"sepia"`) |
| AC-11 native window | `shell.setTheme` → `theme:set` → `appearanceOf` → `setAppearance` | unit (`fakeShell.theme`, `shell.test.ts` emits `theme:set` with data), Go table test (`appearanceOf`), **installed app** (screencapture the title bar in each case; per memory "verify the real app launch") |
| AC-12 native controls | `color-scheme` on `[data-theme]` | e2e (computed `color-scheme` on `:root` is `dark` with Dark while emulating light, and the reverse) |
| AC-13 control in every view, accessible | ThemeMenu in App (outside the views) | component test (roles, names, `aria-checked`), e2e (`getByRole("button", { name: /Appearance/ })` in list, week, month; open, `menuitemradio` checked state) |
| AC-14 existing views unaffected | tokens + ThemeState System path | existing e2e: `link-click`, `markdown-notes` AC-19, `priority-marker` (they `emulateMedia`; the listener flips `data-theme`) |

Tests that change on purpose: none expected. The three colour specs `emulateMedia` and then read tokens.
With System, the listener sets `data-theme` synchronously on the `change` event, before their poll
reads. `shell.test.ts` gains `theme:set` in its emitted-names list. `Notice`/rollback tests keep passing
through `notify`.

## Security considerations
None of note. The `theme:set` payload is matched against three literals in Go (`appearanceOf`), and
anything else is logged and ignored. No user data is involved. The cgo function takes only an enum int and
the window pointer from Wails.

## Alternatives considered
### Drive everything from the native window appearance (CSS keeps the media query) — rejected
Setting `NSWindow.appearance` probably flips WKWebView's `prefers-color-scheme`, so the CSS would need no
change. But the browser and e2e have no native window, so AC-2 to AC-8 couldn't be tested, and it relies
on unverified WebKit behaviour.
### Duplicate the dark block (media query guarded `:not([data-theme=light])` + `[data-theme=dark]`) — rejected
It works without JS for System, but 26 tokens would be kept twice in sync. The app always runs the JS
before showing the window, so the JS-resolved attribute is enough.
### `light-dark()` tokens with `color-scheme` forcing — rejected
It would be the cleanest CSS, but it needs Safari 17.5. The app supports macOS 13 (`LSMinimumSystemVersion
13.0.0`, Vite `safari16` target).
### Inline `<head>` script to set the attribute — rejected
It breaks "only `prefs.ts` touches localStorage". It isn't needed in the app, whose window is hidden until
`Window.Show()`.
### Header segment (B) / shortcuts-panel row (C) — rejected by the user at the prototype
See `design-options.html`.

## Risks & open points
- **The system appearance in the app comes from Go, not WebKit** (critique ARCH-1, resolved). While the
  window is forced, WebKit's `matchMedia` reports the forced appearance, so `ThemeState` stops trusting it
  as soon as the shell sends `theme:system`. Before that first push (between App's top-level script and
  the reply to `shell:ready`), it uses `matchMedia`, which is correct at launch because the window's
  appearance is still nil then. A theme saved as forced is applied by `theme:set` in the same top-level
  script, but `system` was already read. Checked on the installed app: the System row's hint and coming
  back to System with macOS flipped while forced.
- `ThemeChanged` fires for the macOS Light/Dark switch and for Auto at sunset (both post
  `AppleInterfaceThemeChangedNotification`). Checked on the installed app.
- **Emit vs Show ordering at launch:** `theme:set` is emitted in App's top-level script and `Window.Show()`
  after the first store load, so in practice the appearance is set long before the window shows. Nothing
  in Wails guarantees the order of separate runtime calls. Verified on the installed app (AC-9).
- **cgo in package main** is new to the repo. It is limited to one file and built only on darwin with
  cgo. `make build` already uses `CGO_ENABLED=1` (Makefile:46,53).
- The corner strip now holds two buttons. The `--corner-strip` padding is unchanged (same height).

## Proposed ADRs
**0027. Theme choice and native appearance** (next free number: main and every branch end at 0026, and no
in-flight design claims 0027). Amends [0024](0024-reminders-and-notifications.md) (two new shell-fact
events: `theme:set` UI → Go, and `theme:system` Go → UI) and [0026](0026-shortcut-help-popover.md) (the window corner holds the Appearance
button beside the `?`).
Decision:
- The theme is a local UI pref (`system | light | dark`, default system).
- The UI resolves the effective theme and sets `data-theme` on `<html>`. The dark palette keys on it, not
  on the media query.
- The native window follows through `theme:set` and a darwin+cgo `NSWindow.setAppearance` via
  `NativeWindow()`, because Wails has no public API for it.
- The macOS appearance comes from the shell (`theme:system`), because a forced window makes WebKit's
  `prefers-color-scheme` report the forced value. `matchMedia` is only the startup value and the
  browser/e2e fallback.
- This is the first cgo in the repo, confined to package main behind build tags.
