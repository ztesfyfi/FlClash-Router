# Historical FlClash Core integration notes

This document records the first implementation path, retained for reference only.

The initial `main` branch used the non-Android FlClash Core executable and a length-prefixed JSON Unix-socket IPC host. The `mihomo-native-poc` branch no longer builds or launches that executable. Its supervisor directly starts native Mihomo with `-d <home>` and `-f <config>`.

The old IPC package remains in the source tree temporarily but is not part of the native Mihomo process path. It can be removed after the native branch is validated and selected as the primary implementation.

Historical upstream reference: https://github.com/concord-net/FlClash/tree/3a209900f81149df978c3daa5052bc05b38975d1/core
