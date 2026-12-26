# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Results appear while the scan runs and can be browsed, filtered, and exported at once.
- Details of the selected host: name, MAC, vendor, and open ports. They stay beside the list, or open with `enter` in narrow terminals.
- Sensitive services, such as Telnet, remote desktop, file sharing, and databases, are marked with `!` and explained.
- Services view (`tab`), which lists each open port and the hosts that have it.
- Choice of ports: Quick, Common, or a custom list with ranges.
- Filter (`/`) by name, address, MAC, vendor, service, exact port (`port:445`), or sensitive services (`!`) (#25).
- Sorting (`s`), copying the address (`y`), scanning again (`r`), and a help screen (`?`) (#26).
- The start screen shows which networks an empty target scans, and accepts several targets.
- Command line: `catnet-tui [-p ports] [target ...]` starts a scan at once, and `-version` prints the version.
- Light and dark colors, chosen from the terminal background.
- Release candidates can be installed with Homebrew and Scoop, as the separate package `catnet-tui-beta`. It moves to the final version when that comes out. `catnet-tui` still receives only final versions.
- Added VHS-recorded demonstration GIF (`demo/demo.gif`) and script (`demo/demo.tape`) showcasing target entry, scan execution, and the results.
- Added Rule 11 to `AGENTS.md` prohibiting downgrades of dependencies and GitHub Actions across repositories.

### Changed

- **BREAKING CHANGE**: `q` quits, after asking if there are results that were not exported. `n` starts a new scan.
- **BREAKING CHANGE**: `e` asks for JSON or CSV and always writes a new file, `catnet-<date>-<time>`, instead of replacing `catnet_export.json`. The content now has the format of `catnet scan --format json`.
- Redesigned the interface. It uses the whole terminal and leaves the previous content in place when it closes.
- Stopping a scan keeps the hosts found so far, and `esc` no longer closes the program from the results.
- Hosts that ignore pings are found too, with `engine` 0.8.0-rc.2.
- Updated Bubble Tea, Bubbles, and Lip Gloss to version 2.
- CI: jobs run with the minimum token permissions, tools are pinned to exact versions, and unformatted code or a drop below the minimum test coverage fails the build.
- Releases: a tag is refused when it is not SemVer, is not on `main`, or has no changelog section. Release candidates are marked as pre-releases.
- CI: CodeQL analyzes the code.
- CI: tests also run on Windows and macOS, including one that uses the program in a real terminal (#42).

### Removed

- The network map (`t`). It repeated the list of hosts with roles guessed from addresses and ports.
- The GitHub Pages site in `docs/`. The website and user documentation moved to [catnet-io.github.io](https://catnet-io.github.io/).
- CI: the weekly job that deleted branches by name, including those of open pull requests.

### Fixed

- An invalid target keeps the start screen open with an explanation, instead of being scanned (#41).
- Long lists scroll. They used to run past the end of the screen.

### Security

- Control characters in host names, which come from the network, no longer reach the terminal.
- Hardened `pr-rules-enforcer.yml` workflow by assigning GitHub Actions event context values to environment variables before shell evaluation to prevent template injection vulnerabilities (#28).
- Replaced unsafe `innerHTML` assignments with `textContent` in `docs/assets/js/main.js` to resolve Codacy XSS analysis warnings.

## [0.2.0] - 2026-07-27

### Added

- Added terminal resize awareness (`tea.WindowSizeMsg`) storing dimensions and dynamically resizing UI components and viewports.
- Added ASCII/Lipgloss Network Topology Map in `internal/ui/topology.go` delegating graph construction to `catnet-io/engine/pkg/topology` (`BuildGraph`), featuring viewport scrolling, device role icons, edge classification, unit tests, and `[t]` view mode toggle key.
- Added official webpage and documentation link (https://catnet-io.github.io/tui/) to README.md and repository homepage URL.
- Added GitHub Pages documentation site under `docs/` matching catnet documentation layout.
- Added support for `TAP_GITHUB_TOKEN` secret in release workflow for Homebrew and Scoop publishing.

### Changed

- Refactored TUI key navigation so `q` and `esc` abort active scans back to target input instead of exiting the application.

### Removed

- Removed redundant static `docs/index.html` in favor of Jekyll-rendered `docs/index.md`.

### Fixed

- Fixed target range resolution in TUI scanner by utilizing `targets.ParseRange` from `catnet-io/engine` so `'auto'`, CIDR notation, and IP range strings expand into target IP slices before `ScanStream` execution.
- Filtered host discovery notifications so only active hosts (`Host.Alive == true`) are displayed in scan results.
- Explicitly configured `token` in `.goreleaser.yaml` for Homebrew tap and Scoop bucket repositories to use release workflow token secrets.
- Resolved data race in scan initialization goroutine (`startScan`) when accessing engine and target parameters.
- Fixed viewport scrolling state and message delegation in `internal/ui/model.go` so Bubble Tea viewport updates scroll position cleanly.
- Fixed device selection highlight synchronization between Table and Topology Map views by matching device IP address instead of sorted node index.
- Fixed scan engine error swallowing by capturing `ScanStream` errors and propagating them to `scanDoneMsg` and UI error banner.

## [0.1.0] - 2026-07-25

### Added

- Target auto-detection (`'auto'`) support in interactive TUI scanner model input.
- Modular UI architecture in `internal/ui` (`model.go`, `scan.go`, `styles.go`).
- Main binary entrypoint at `cmd/catnet-tui/main.go`.
- Real-time engine event consumption via `ScanStream` channel (`listenForEvents`).
- Race-detector unit tests for UI model state transitions, event stream processing, and goroutine scan cancellation in `internal/ui/model_test.go`.
- MIT License file (`LICENSE`).

### Changed

- Upgraded `github.com/catnet-io/engine` dependency to `v0.6.0`.
- Refactored single-file root `main.go` into standard `cmd/catnet-tui` and `internal/ui` package structure.

### Fixed

- Resolved `gosec` file permission error (G306) in `internal/ui/model.go`.
- Resolved `staticcheck` empty branch warning (SA9003) in `internal/ui/scan.go`.
- Restored `TimeoutMs` setting and improved error handling in scan stream execution.
- Updated commit signature validation rules in PR Rules Enforcer workflow for automated PRs.


