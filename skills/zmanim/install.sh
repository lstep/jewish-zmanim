#!/bin/sh
# Install the zmanim binary from the latest GitHub release.
# Works on macOS, Linux, and Git Bash / MSYS2 on Windows.
set -eu

REPO="lstep/jewish-zmanim"
BINARY="zmanim"
PROJECT=${REPO##*/}

os=$(uname -s | tr '[:upper:]' '[:lower:]')
arch=$(uname -m)
case "$arch" in
  x86_64|amd64) arch="amd64" ;;
  aarch64|arm64) arch="arm64" ;;
  armv7*) arch="armv7" ;;
  *) echo "unsupported architecture: $arch" >&2; exit 1 ;;
esac
case "$os" in
  darwin) os="darwin" ;;
  linux)  os="linux" ;;
  msys*|cygwin*|mingw*) os="windows" ;;
  *) echo "unsupported OS: $os" >&2; exit 1 ;;
esac

# Git Bash maps windows assets to .zip
if [ "$os" = "windows" ]; then ext="zip"; else ext="tar.gz"; fi

latest=$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" \
  | grep -o '"tag_name": *"[^"]*"' | head -1 | cut -d'"' -f4)
[ -n "$latest" ] || { echo "could not resolve latest release" >&2; exit 1; }
echo "installing zmanim ${latest} (${os}/${arch})"
version=${latest#v}
asset="${PROJECT}_${version}_${os}_${arch}.${ext}"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
base="https://github.com/${REPO}/releases/download/${latest}"

curl -fsSL "${base}/${asset}" -o "$tmp/pkg.${ext}"
if [ "$ext" = "zip" ]; then
  unzip -o -q "$tmp/pkg.zip" -d "$tmp"
else
  tar -xzf "$tmp/pkg.tar.gz" -C "$tmp"
fi

# Find the extracted binary (archives may wrap it in a dir).
bin=$(find "$tmp" -type f -name "$BINARY" | head -1)
[ -n "$bin" ] || { echo "binary not found in archive" >&2; exit 1; }
chmod +x "$bin"

dest_dir="${ZMANIM_INSTALL_DIR:-$HOME/.local/bin}"
mkdir -p "$dest_dir"
mv "$bin" "$dest_dir/$BINARY"

echo "installed to $dest_dir/$BINARY"
case ":$PATH:" in
  *":$dest_dir:"*) ;;
  *) echo "note: add $dest_dir to PATH if not already" ;;
esac
"$dest_dir/$BINARY" --version || true
