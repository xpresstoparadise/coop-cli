#!/bin/sh
# Set the version of the agent plugin manifests to a release:
#   sh scripts/set-version.sh vX.Y.Z
# release.yml runs it (GNU sed) and commits the result with the Homebrew formula.
set -eu
v=${1#v}
root=$(cd "$(dirname "$0")/.." && pwd)
for f in .claude-plugin/plugin.json .codex-plugin/plugin.json .cursor-plugin/plugin.json gemini-extension.json; do
  # The first "version" key is the manifest's own.
  sed -i.bak "0,/\"version\": \"[^\"]*\"/s//\"version\": \"$v\"/" "$root/$f" && rm "$root/$f.bak"
done
