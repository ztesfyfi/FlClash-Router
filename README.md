# FlClash Router

ImmortalWrt/OpenWrt router adaptation based on the FlClash Go Core and its Mihomo submodule.

**Status: Phase 1 development scaffold.** The project contains a headless host adapter for FlClash's length-prefixed Unix-socket IPC, a local management API, a minimal dashboard, procd integration, and multi-architecture CI packaging. Transparent proxy/firewall rules are intentionally not enabled in this milestone.

## Research and roadmap
- [Competitor architecture research and technical roadmap](docs/REFERENCE-ANALYSIS.md)

## Architecture
- Upstream Core: [concord-net/FlClash](https://github.com/concord-net/FlClash), pinned to commit `3a209900f81149df978c3daa5052bc05b38975d1`, with `core/Clash.Meta` submodule.
- Host adapter: `routerd` launches `flclash-core` and implements the Core's Unix socket IPC protocol.
- Management: HTTP API and embedded Web dashboard.
- Init: OpenWrt/ImmortalWrt procd.
- Packaging: architecture-specific development IPK; APK-format packaging for newer firmware is a later task.

## Phase 1 features
- Start/stop/restart Core process.
- Initialize Core, load config, start configured inbound listeners.
- Query current traffic and process status.
- Read, save, and validate YAML config.
- Serve a local Web dashboard.
- Build host and upstream Core for target Linux architectures.

## API
`GET /api/v1/status`, `POST /api/v1/core/{start,stop,restart}`, `GET /api/v1/traffic`, `GET /api/v1/logs`, `GET|PUT /api/v1/config`, `POST /api/v1/config/validate`.

Default management bind: `127.0.0.1:9099`. Do not expose this development API to an untrusted network. Authentication, LAN access controls, firewall integration, TUN FD handoff, event streaming, and LuCI menu integration are subsequent milestones.

## Build
GitHub Actions checks out the pinned upstream source and nested Mihomo submodule, then builds the Core and router host for x86_64, ARM64, ARMv7, MIPS and MIPSel candidates. These are candidate targets; each package still needs validation against the exact ImmortalWrt target ABI and package manager before being considered supported.

## License
This is an independent router adaptation. Preserve upstream notices and comply with FlClash and Mihomo licenses when redistributing binaries.
