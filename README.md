# catnet-tui

[![Webpage](https://img.shields.io/badge/website-catnet--io.github.io%2Ftui-blue)](https://catnet-io.github.io/tui/)
[![Release](https://img.shields.io/github/v/release/catnet-io/tui)](https://github.com/catnet-io/tui/releases)
[![CI](https://github.com/catnet-io/tui/actions/workflows/ci.yml/badge.svg)](https://github.com/catnet-io/tui/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

**Official Webpage & Documentation:** [https://catnet-io.github.io/tui/](https://catnet-io.github.io/tui/)

catnet-tui is the terminal user interface for the CatNet ecosystem.

It focuses on keyboard-first workflows, live execution visibility, result navigation, filtering, and export operations, powered by [`catnet-io/engine`](https://github.com/catnet-io/engine).

## Example

![catnet-tui demo](demo/demo.gif)

## Goals
- Deliver a rich terminal workflow for operators.
- Make scan runs observable and easy to navigate.
- Keep interface logic separate from scan domain logic.
- Reuse engine contracts without reimplementing them.

## Available now
- Target input with automatic network detection, CIDR notation, and IP ranges
- Live scan progress, with cancellation
- Hosts table with text filter
- Network topology map
- JSON export

## Planned
- Host details view
- Scan history

## Status
Alpha. The main scan workflow works, but the interface may still change between releases.

## Development & Security (DevSecOps)
- **Branching Policy**: `develop` is the main collaboration branch; `main` only accepts signed, automated PRs from `develop` created by `github-actions[bot]`.
- **CI/CD**: Workflows validate builds, dependencies, and SAST on both `main` and `develop` branches.

## Part of the CatNet ecosystem

| | Repository | Role |
|---|---|---|
| ⚙️ | [catnet-io/engine](https://github.com/catnet-io/engine) | Shared Go scanning engine |
| 💻 | [catnet-io/catnet](https://github.com/catnet-io/catnet) | CLI |
| 🖥️ | [catnet-io/app](https://github.com/catnet-io/app) | Desktop app |
| 📟 | [catnet-io/tui](https://github.com/catnet-io/tui) | Terminal UI |

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.