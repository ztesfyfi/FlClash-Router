# Native Mihomo integration

## Decision

The router engine is native Mihomo, not the FlClash Core wrapper. FlClash Core is a Go host/IPC integration around a Mihomo-derived core; that client-oriented IPC layer is unnecessary for a router daemon that can supervise the Mihomo executable directly.

## Pinned engine

- Repository: https://github.com/MetaCubeX/mihomo
- Tag: `v1.19.35`
- Build entrypoint: repository root (`go build .`)
- Runtime: `mihomo -d /etc/flclash-router -f /etc/flclash-router/config.yaml`
- Config validation: `mihomo -t -d /etc/flclash-router -f <candidate.yaml>`

The tag is pinned in GitHub Actions for reproducible source selection. Update it deliberately, review upstream changes, and run the full architecture matrix before changing the pin.

## Process lifecycle

`routerd` owns the Mihomo process lifecycle:
1. Ensure the persistent home and config directories exist.
2. Start Mihomo with an explicit home and config path.
3. Track process exit and expose PID/start time/error in status.
4. Stop with SIGTERM so Mihomo can execute its own shutdown cleanup; use SIGKILL only after a bounded timeout.
5. Validate candidate YAML by invoking Mihomo's own parser before activating it.

## Controller and streaming

The default Mihomo controller is `127.0.0.1:9090`. It must remain loopback-only until the router UI has authentication, CSRF protection, and explicit ACLs.

Mihomo exposes traffic and log streams using WebSocket endpoints. The current router API deliberately reports these adapters as not implemented rather than pretending they are ordinary JSON endpoints. A later milestone should proxy the authenticated local WebSocket streams or consume them in the dashboard directly.

## Not implemented yet

- TUN orchestration and interface lifecycle.
- nftables/fw4 integration, TPROXY, policy routing, DNS interception, IPv6 policy.
- WebSocket traffic/log adapters.
- Authentication, CSRF, LAN ACL, UCI and LuCI integration.
- Firmware-specific APK package generation and on-device validation.

Transparent proxy must remain disabled until the network plane has transactional apply, rollback, and stop/crash cleanup tests.
