# catnet-tui

[![Release](https://img.shields.io/github/v/release/catnet-io/tui)](https://github.com/catnet-io/tui/releases)
[![CI](https://github.com/catnet-io/tui/actions/workflows/ci.yml/badge.svg?branch=develop)](https://github.com/catnet-io/tui/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Scan a network and browse the results without leaving the terminal: hosts, open ports, and a map of the
network, all from the keyboard. Runs on Linux, macOS, and Windows.

**[Website](https://catnet-io.github.io/)** · **[Install](https://catnet-io.github.io/install/)** · **[Documentation](https://catnet-io.github.io/docs/tui/)**

![Scanning a small network, browsing the hosts, and opening the map](demo/demo.gif)

> [!NOTE]
> catnet-tui is in alpha. The main workflow works, but the interface can still change. It receives only
> maintenance while development focuses on the [command line](https://github.com/catnet-io/catnet).

> [!IMPORTANT]
> Scan only the hosts and networks you are explicitly authorized to test.

## Install

This README describes the latest release, 0.2.0.

**Homebrew**

```bash
brew install catnet-io/tap/catnet-tui
```

**Scoop (Windows)**

```powershell
scoop bucket add catnet https://github.com/catnet-io/scoop-bucket
scoop install catnet-tui
```

**Go 1.26 or later**

```bash
go install github.com/catnet-io/tui/cmd/catnet-tui@latest
```

**Download:** get the file for your system from [GitHub Releases](https://github.com/catnet-io/tui/releases/latest)
and compare it with `checksums.txt`. The programs are not signed yet, so macOS and Windows may block
them: see [how to allow them](https://catnet-io.github.io/docs/install/).

On Linux and macOS, version 0.2.0 needs the system's `ping` command.

## Usage

1. Run `catnet-tui`.
2. Type a target, such as `192.168.1.0/24` or `192.168.1.1-50`. Leave it empty to scan the networks you
   are connected to.
3. Press <kbd>Enter</kbd>.

| Key | Action |
|---|---|
| <kbd>↑</kbd> <kbd>↓</kbd> or <kbd>k</kbd> <kbd>j</kbd> | Move between hosts |
| <kbd>t</kbd> | Switch between the table, the map, and both |
| <kbd>e</kbd> | Export to `catnet_export.json` in the current folder, replacing the file if it exists |
| <kbd>q</kbd> | Stop the scan, or go back to start a new one |
| <kbd>Esc</kbd> | Stop the scan, or leave the program |
| <kbd>Ctrl</kbd>+<kbd>C</kbd> | Leave the program |

Hosts that ignore pings are not listed in this version. See the
[known limitations](https://catnet-io.github.io/docs/limitations/).

### In development

The next release has a new interface, already in `develop`:

- Hosts appear while the scan runs, with their names, vendors, and open services. Details stay beside the
  list, or open with <kbd>Enter</kbd> in a narrow terminal.
- `!` marks sensitive services, such as Telnet, remote desktop, file sharing, and databases, with the
  reason. It does not mean that a service is vulnerable.
- <kbd>Tab</kbd> groups the results by service. The network map is gone.
- You choose the ports: Quick (6), Common (37), or your own list.
- <kbd>/</kbd> filters by name, address, vendor, or service. <kbd>s</kbd> sorts.
- <kbd>e</kbd> exports to a new JSON or CSV file, in the format of the command line.
- Stopping a scan keeps the results. <kbd>q</kbd> leaves the program, and <kbd>n</kbd> starts a new scan.
- `catnet-tui -p 22,80 192.168.1.0/24` starts a scan at once.

Press <kbd>?</kbd> to see all keys. See the [changelog](CHANGELOG.md).

## Development

With Go 1.26.4 or later:

```bash
go run ./cmd/catnet-tui
go test ./...
```

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea). This repository holds only the
interface. Scanning lives in [`engine`](https://github.com/catnet-io/engine).

## CatNet projects

| Repository | What it is |
|---|---|
| [catnet](https://github.com/catnet-io/catnet) | Command line, for people and scripts |
| [tui](https://github.com/catnet-io/tui) | Interactive terminal UI |
| [app](https://github.com/catnet-io/app) | Desktop app |
| [engine](https://github.com/catnet-io/engine) | Go library that does the scanning for all three |

## Contributing and security

- Read the [contributing guide](CONTRIBUTING.md). Pull requests go to `develop`.
- Report vulnerabilities privately, as described in the [security policy](SECURITY.md).

## License

[MIT](LICENSE)
