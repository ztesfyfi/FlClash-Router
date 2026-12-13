#!/bin/sh
set -eu
ARCH="${1:?usage: package.sh <arch> <routerd> <core> <outdir>}"
ROUTERD="${2:?}"; CORE="${3:?}"; OUT="${4:?}"
ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
WORK="$ROOT/.pkg-work"; rm -rf "$WORK"
mkdir -p "$OUT"
OUT="$(CDPATH= cd -- "$OUT" && pwd)"
mkdir -p "$WORK/data/usr/bin" "$WORK/data/etc/init.d" "$WORK/control"
install -m 0755 "$ROUTERD" "$WORK/data/usr/bin/flclash-routerd"
install -m 0755 "$CORE" "$WORK/data/usr/bin/flclash-core"
install -m 0755 "$ROOT/openwrt/files/etc/init.d/flclash-router" "$WORK/data/etc/init.d/flclash-router"
sed "s/^Architecture: .*/Architecture: $ARCH/" "$ROOT/openwrt/control/control" > "$WORK/control/control"
install -m 0755 "$ROOT/openwrt/control/postinst" "$WORK/control/postinst"
printf '2.0\n' > "$WORK/debian-binary"
( cd "$WORK" && tar -czf control.tar.gz -C control . && tar -czf data.tar.gz -C data . && ar r "$OUT/flclash-router-$ARCH.ipk" debian-binary control.tar.gz data.tar.gz )
