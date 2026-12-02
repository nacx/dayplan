<p align="center">
  <img src="build/appicon.png" alt="dayplan" width="128" height="128">
</p>

<h1 align="center">dayplan</h1>

<p align="center">
  A minimalist day planner for macOS. One list, everything edited in place, nothing to wait for.
</p>

<p align="center">
  <a href="https://github.com/nacx/dayplan/actions/workflows/ci.yml"><img src="https://github.com/nacx/dayplan/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-812878?labelColor=26235B&logo=apache&logoColor=white" alt="License: Apache 2.0"></a>
  <img src="https://img.shields.io/badge/macOS-13%2B-000000?logo=apple&logoColor=white" alt="macOS 13+">
</p>

dayplan keeps your day in a single list. Click a task to edit it right there, check it off and it
gets out of the way, and undo anything with Cmd+Z. There are no dialogs, no confirmations and
nothing to wait for: the app opens instantly and every change is saved right away.

Everything stays on your Mac, in `~/Library/Application Support/dayplan/`.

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

To update, pull the latest changes and run `make install` again. To remove the app, run
`make uninstall`. Your tasks are kept.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) to build, test and work on the code.

## License

Apache License 2.0. See [LICENSE](LICENSE).
