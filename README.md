# FlClash Router

ImmortalWrt/OpenWrt router adaptation using the native [Mihomo](https://github.com/MetaCubeX/mihomo) engine, with a Go control daemon, embedded Web dashboard, and procd integration.

**Status: native Mihomo migration proof of concept.** The `mihomo-native-poc` branch replaces the FlClash Core IPC host with a direct Mihomo process manager. It does not yet implement transparent proxy firewall rules, TUN orchestration, LAN authentication, or LuCI pages.

## Architecture
- Engine: native Mihomo, pinned to `v1.19.35`.
- Control plane: `routerd` manages the Mihomo process and validates YAML using Mihomo's `-t` mode.
- Management: HTTP API and embedded Web dashboard; default bind is `127.0.0.1:9099`.
- Mihomo REST controller: default `127.0.0.1:9090`, configured in `config.yaml`.
- Init: OpenWrt/ImmortalWrt procd.
- Package: development IPK. Target firmware ABI and APK-format packaging still require validation.

## Current API
- `GET /api/v1/status`
- `POST /api/v1/core/{start,stop,restart}`
- `GET|PUT /api/v1/config`
- `POST /api/v1/config/validate`
- `GET /api/v1/traffic` and `GET /api/v1/logs` currently return 501: WebSocket adaptation is not implemented.

## Build
GitHub Actions builds `routerd` and native Mihomo for x86_64, ARM64, ARMv7, MIPS and MIPSel candidates. These are candidate targets, not a claim of universal device compatibility. Each package must be installed and tested against its exact ImmortalWrt target and package manager.

## Safety
The default management listener is localhost-only. Do not expose it to an untrusted network. The current milestone does not install nftables rules or enable transparent proxying. No LAN traffic is intercepted by this scaffold.

## Research
- [Competitor architecture research and technical roadmap](docs/REFERENCE-ANALYSIS.md)
- [Native Mihomo migration notes](docs/MIHOMO-INTEGRATION.md)
- [Historical FlClash Core IPC notes](docs/CORE-INTEGRATION.md)

## License
This is an independent router adaptation. Preserve upstream notices and comply with Mihomo's license when redistributing binaries.
