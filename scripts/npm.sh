#!/bin/sh
# Assemble the npm packages for DeepSeek Harness from release builds:
#   sh scripts/npm.sh vX.Y.Z build out
# build/ holds coop_<v>_<os>_<arch>/coop[.exe] (see release.yml). out/ gets
# one folder per package: coop-<os>-<arch> (@x2paradise/coop-<os>-<arch>,
# the binary) and dsh-coop (the plugin, which depends on them optionally).
set -eu

tag=$1 build=$2 out=$3
v=${tag#v}
root=$(cd "$(dirname "$0")/.." && pwd)
mkdir -p "$out"
out=$(cd "$out" && pwd)
build=$(cd "$build" && pwd)

for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  os=${target%/*} arch=${target#*/}
  exe=coop; [ "$os" = windows ] && exe=coop.exe
  nos=$os; [ "$os" = windows ] && nos=win32
  narch=$arch; [ "$arch" = amd64 ] && narch=x64
  pkg=$out/coop-$nos-$narch
  mkdir -p "$pkg"
  cp "$build/coop_${v}_${os}_${arch}/$exe" "$pkg/$exe"
  chmod 0755 "$pkg/$exe"
  cp "$root/LICENSE" "$pkg/"
  cat > "$pkg/package.json" <<EOF
{
  "name": "@x2paradise/coop-$nos-$narch",
  "version": "$v",
  "description": "The coop binary for $nos/$narch, used by the dsh-coop plugin",
  "homepage": "https://github.com/xpresstoparadise/coop-cli",
  "repository": { "type": "git", "url": "git+https://github.com/xpresstoparadise/coop-cli.git" },
  "license": "MIT",
  "os": ["$nos"],
  "cpu": ["$narch"],
  "files": ["$exe", "LICENSE"],
  "preferUnplugged": true
}
EOF
done

# The plugin, with the skills coop setup writes for DeepSeek Harness.
plugin=$out/dsh-coop
rm -rf "$plugin"
mkdir -p "$plugin"
for f in index.js cordis.patch.yml README.md README.zh.md; do cp "$root/npm/dsh-coop/$f" "$plugin/"; done
cp "$root/LICENSE" "$plugin/"
sed "s/VERSION/$v/g" "$root/npm/dsh-coop/package.json" > "$plugin/package.json"
host=$(uname -s | tr '[:upper:]' '[:lower:]')_$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
(cd "$tmp" && "$build/coop_${v}_${host}/coop" setup dsh >/dev/null)
cp -R "$tmp/.agents/skills" "$plugin/skills"
echo "npm packages for $tag in $out"
