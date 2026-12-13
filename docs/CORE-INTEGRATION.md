# FlClash Core headless host

The upstream non-Android Core executable accepts a Unix socket path, connects to the host, and exchanges 4-byte little-endian length-prefixed JSON frames. Requests use `MethodCall` envelopes; replies use `MethodResponse`. The host is responsible for the IPC connection.

This repository implements that host side in `internal/core` and process lifecycle management in `internal/app/supervisor.go`.

Initial startup sequence:
1. Listen on a private Unix socket.
2. Launch `flclash-core <socket-path>`.
3. Send `core.init` with persistent home directory.
4. Send `config.setup` to parse and apply `config.yaml`.
5. Send `listener.start` to start configured inbound listeners.

Closing IPC causes the upstream Core to run its exit cleanup. This first version ignores asynchronous event batches, does not yet pass a TUN file descriptor, and does not install nftables rules. Transparent proxy mode must not be considered supported until the dedicated routing and rollback milestone is complete.

Upstream reference: https://github.com/concord-net/FlClash/tree/3a209900f81149df978c3daa5052bc05b38975d1/core
