#!/bin/sh
# Builds the MCP bundle (.mcpb) for Claude Desktop and the MCP Registry
# from the release binaries, and writes server.json for the registry.
#   sh scripts/mcpb.sh v0.4.2 build dist
set -eu
tag=$1 build=$2 dist=$3
v=${tag#v}
out="coop-mcp_$v.mcpb"
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
mkdir -p "$stage/server"
sed "s/\"VERSION\"/\"$v\"/" mcpb/manifest.json > "$stage/manifest.json"
cp assets/logo.png "$stage/icon.png"
cp LICENSE "$stage/"
cp mcpb/coop-launch.sh "$stage/server/"
for t in darwin-amd64 darwin-arm64 linux-amd64 linux-arm64 windows-amd64; do
	exe=coop; [ "${t%-*}" = windows ] && exe=coop.exe
	mkdir -p "$stage/server/$t"
	cp "$build/coop_${v}_${t%-*}_${t#*-}/$exe" "$stage/server/$t/"
	chmod 0755 "$stage/server/$t/$exe"
done
chmod 0755 "$stage/server/coop-launch.sh"
mkdir -p "$dist"
dist=$(cd "$dist" && pwd)
rm -f "$dist/$out"
(cd "$stage" && zip -qrX "$dist/$out" .)
sha=$(sha256sum "$dist/$out" | cut -d' ' -f1)
sed -e "s/\"VERSION\"/\"$v\"/" -e "s/TAG/$tag/" -e "s/MCPB_FILE/$out/" -e "s/SHA256/$sha/" \
	mcpb/server.json > "$dist/server.json"
echo "$dist/$out $sha"
