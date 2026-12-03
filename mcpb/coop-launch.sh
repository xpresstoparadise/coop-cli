#!/bin/sh
# Starts the coop binary for this machine's OS and CPU (macOS and Linux).
d=$(dirname "$0")
case $(uname -s) in
Darwin) os=darwin ;;
Linux) os=linux ;;
*) echo "coop: unsupported OS $(uname -s)" >&2; exit 1 ;;
esac
case $(uname -m) in
x86_64 | amd64) arch=amd64 ;;
arm64 | aarch64) arch=arm64 ;;
*) echo "coop: unsupported CPU $(uname -m)" >&2; exit 1 ;;
esac
bin="$d/$os-$arch/coop"
[ -x "$bin" ] || chmod +x "$bin" 2>/dev/null
exec "$bin" "$@"
