<p align="center">
  <img src="build/appicon.png" alt="Dayplan" width="128" height="128">
</p>

<h1 align="center">Dayplan</h1>

<p align="center">
  A minimalist day planner for macOS. One list, everything edited in place, nothing to wait for.
</p>

<p align="center">
  <a href="https://github.com/nacx/dayplan/actions/workflows/ci.yml"><img src="https://github.com/nacx/dayplan/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-812878?labelColor=26235B&logo=apache&logoColor=white" alt="License: Apache 2.0"></a>
  <img src="https://img.shields.io/badge/macOS-13%2B-000000?logo=apple&logoColor=white" alt="macOS 13+">
</p>

**Dayplan** is a personal productivity app for macOS for planning your day and keeping track of what needs to get done.
It is designed to stay out of your way, so you can spend your time on the work rather than on the tool.
Everything is stored locally on your Mac.

**[Read the documentation](https://nacx.github.io/dayplan/)** for a guide to every feature, the
keyboard shortcuts, the Android app and sync.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/list-notes-dark.png">
    <img src="docs/screenshots/list-notes-light.png" width="49%" alt="A task expanded in place, showing its Markdown notes and reminder">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/status-dark.png">
    <img src="docs/screenshots/status-light.png" width="49%" alt="The status picker open on a task waiting for review">
  </picture>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/week-dark.png">
    <img src="docs/screenshots/week-light.png" alt="The week view: the past days' completed tasks and today's plan">
  </picture>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/month-dark.png">
    <img src="docs/screenshots/month-light.png" alt="The month view: tasks for each day of December, with today's tasks highlighted">
  </picture>
</p>

## Prerequisites

- macOS 13 (Ventura) or later
- Xcode command line tools: `xcode-select --install`
- [Go](https://go.dev/dl/) 1.27 or later
- [Node.js](https://nodejs.org/) 24 or later

## Install

```sh
git clone https://github.com/nacx/dayplan.git
cd dayplan
make install
```

This builds dayplan and installs it into `~/Applications`. To install it for all users, run
`make install INSTALL_DIR=/Applications` instead.

On first launch, macOS asks whether Dayplan may send notifications. Allow them to see the
number of pending tasks on the Dock icon (macOS shows an app's Dock badge only when its
notifications are allowed) and to get task reminders. You can change this later in System
Settings → Notifications → Dayplan.

To update, pull the latest changes and run `make install` again. To remove the app, run
`make uninstall`. Your tasks are kept.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) to build, test and work on the code.

## License

Apache License 2.0. See [LICENSE](LICENSE).
