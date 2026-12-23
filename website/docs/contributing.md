---
title: Contributing
description: Where to start with Dayplan's code, and how this documentation is built.
---

Dayplan is open source, and contributions are welcome. The code lives on
[GitHub](https://github.com/nacx/dayplan).

## Working on the app

[CONTRIBUTING.md](https://github.com/nacx/dayplan/blob/HEAD/CONTRIBUTING.md) explains how to build,
run and test the app. The design documents explain how it is put together and why:

- [Tenets](https://github.com/nacx/dayplan/blob/HEAD/docs/tenets.md): the principles every change
  is judged against.
- [Architecture](https://github.com/nacx/dayplan/blob/HEAD/docs/architecture.md): a headless Go
  core behind an API, with the Mac and Android apps as its clients.
- [Design](https://github.com/nacx/dayplan/blob/HEAD/docs/design.md): how the interface looks and
  behaves.
- [Sync](https://github.com/nacx/dayplan/blob/HEAD/docs/sync.md): how devices stay in step.
- [Decision records](https://github.com/nacx/dayplan/tree/HEAD/docs/adr): one page per decision,
  with the options weighed.

## Working on this documentation

This site is built with [Docusaurus](https://docusaurus.io/) from the `website` folder of the
repository. Each page is a Markdown file in `website/docs`.

```bash
make docs-serve   # preview with live reload at http://localhost:3000/dayplan/
make docs-build   # build the static site into website/build
```

Pages can use a few components without importing them:

| Component | Shows |
|---|---|
| `<Shot name="week" alt="…" />` | A Mac screenshot, light or dark to match the site |
| `<Phone name="today" alt="…" />` | An Android screenshot in a phone frame |
| `<Phones>…</Phones>` | Several phones side by side |
| `<Kbd>⌘</Kbd>` | A key |

### Screenshots

The screenshots are taken from the real apps, with made-up engineering tasks, by scripts in
`website/screenshots`:

```bash
make docs-screenshots-mac       # the Mac app, every scene in light and dark
make docs-screenshots-android   # the Android app, on a running emulator
```

- `seed` writes the made-up tasks into a fresh database, through the same API the apps use, around
  today's date.
- `mac.sh` builds the app and runs a copy of it under its own bundle id, with that database, so it
  never touches your own Dayplan, its data or its settings. It drives the app through the
  accessibility tree and posts keys to its process only, then captures the window with its
  shadow (on a Retina display when one is connected). The terminal running it needs the
  Accessibility permission.
- `android.sh` installs the debug app on the emulator, swaps in the seeded database, cleans up the
  status bar and drives the app with `uiautomator`. Start a read-only emulator so your virtual
  device isn't changed:

  ```bash
  emulator -avd <name> -read-only -no-snapshot -no-window
  ```

  It also redraws the framed phone in the README (`readme-phone.mjs`), since GitHub can't apply the
  site's styles there.

Pass scene names to take only some, for example `website/screenshots/mac.sh week month`. The
scenes are listed at the end of each script.

### Publishing

The site is published to GitHub Pages by the **Docs** workflow when changes to `website/` reach the
main branch.
