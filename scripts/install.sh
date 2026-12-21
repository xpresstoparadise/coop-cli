#!/bin/sh
# Install the latest coop release into ~/.local/bin (or $COOP_INSTALL_DIR).
#   curl -fsSL https://raw.githubusercontent.com/xpresstoparadise/coop-cli/main/scripts/install.sh | sh
set -eu

REPO=xpresstoparadise/coop-cli
DIR=${COOP_INSTALL_DIR:-$HOME/.local/bin}

os=$(uname -s | tr '[:upper:]' '[:lower:]')
case $(uname -m) in
  x86_64|amd64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) echo "unsupported architecture: $(uname -m)" >&2; exit 1 ;;
esac
case $os in linux|darwin) ;; *) echo "unsupported OS: $os" >&2; exit 1 ;; esac

tag=${COOP_VERSION:-$(curl -fsSL -o /dev/null -w '%{url_effective}' "https://github.com/$REPO/releases/latest" | sed 's#.*/tag/##')}
name=coop_${tag#v}_${os}_${arch}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "downloading coop $tag for $os/$arch"
curl -fsSL -o "$tmp/$name.tar.gz" "https://github.com/$REPO/releases/download/$tag/$name.tar.gz"
curl -fsSL -o "$tmp/checksums.txt" "https://github.com/$REPO/releases/download/$tag/checksums.txt"
(cd "$tmp" && grep " $name.tar.gz\$" checksums.txt | { sha256sum -c - 2>/dev/null || shasum -a 256 -c -; } >/dev/null) \
  || { echo "checksum mismatch" >&2; exit 1; }
tar -C "$tmp" -xzf "$tmp/$name.tar.gz"
mkdir -p "$DIR"
install -m 0755 "$tmp/$name/coop" "$DIR/coop"
echo "installed $DIR/coop ($("$DIR/coop" version))"

# Put DIR on the PATH of new terminals, once (COOP_NO_MODIFY_PATH=1 skips it).
case ":$PATH:" in *":$DIR:"*) exit 0 ;; esac
line="export PATH=\"$DIR:\$PATH\""
case $(basename "${SHELL:-sh}") in
  zsh) rc=${ZDOTDIR:-$HOME}/.zshrc ;;
  bash) if [ "$os" = darwin ]; then rc=$HOME/.bash_profile; else rc=$HOME/.bashrc; fi ;;
  fish) rc=${XDG_CONFIG_HOME:-$HOME/.config}/fish/conf.d/coop.fish; line="fish_add_path \"$DIR\"" ;;
  *) rc=$HOME/.profile ;;
esac
if [ -n "${COOP_NO_MODIFY_PATH:-}" ]; then
  echo "add $DIR to your PATH: $line"
elif [ -f "$rc" ] && grep -qF "$line" "$rc"; then
  echo "open a new terminal to use coop ($rc already adds $DIR to PATH)"
else
  mkdir -p "$(dirname "$rc")"
  printf '\n# coop\n%s\n' "$line" >> "$rc"
  echo "added $DIR to PATH in $rc; open a new terminal (or run: . $rc)"
fi
