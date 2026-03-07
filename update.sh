#!/usr/bin/env bash
set -euo pipefail

REPO="dogether-tech/vstate"
BINARY="vstate"

detect_platform() {
  local os arch
  os="$(uname -s | tr '[:upper:]' '[:lower:]')"
  arch="$(uname -m)"

  case "$os" in
    linux)  os="linux" ;;
    darwin) os="darwin" ;;
    *)      echo "Unsupported OS: $os" >&2; exit 1 ;;
  esac

  case "$arch" in
    x86_64|amd64)  arch="amd64" ;;
    aarch64|arm64) arch="arm64" ;;
    *)             echo "Unsupported architecture: $arch" >&2; exit 1 ;;
  esac

  echo "${os}_${arch}"
}

latest_version() {
  curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" \
    | grep '"tag_name"' \
    | head -1 \
    | sed 's/.*"tag_name": *"v\([^"]*\)".*/\1/'
}

current_version() {
  if command -v "$BINARY" >/dev/null 2>&1; then
    "$BINARY" version 2>/dev/null | sed 's/[^0-9.]//g' || echo ""
  else
    echo ""
  fi
}

find_binary() {
  command -v "$BINARY" 2>/dev/null || echo ""
}

main() {
  echo "Updating vstate..."

  local platform latest current bin_path asset_name url tmp

  platform="$(detect_platform)"
  latest="$(latest_version)"

  if [ -z "$latest" ]; then
    echo "Could not determine the latest version. Check https://github.com/${REPO}/releases" >&2
    exit 1
  fi

  current="$(current_version)"
  bin_path="$(find_binary)"

  if [ -z "$bin_path" ]; then
    echo "vstate is not installed. Use the install script instead:" >&2
    echo '  /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/dogether-tech/vstate/main/install.sh)"' >&2
    exit 1
  fi

  bin_path="$(readlink -f "$bin_path" 2>/dev/null || realpath "$bin_path" 2>/dev/null || echo "$bin_path")"

  echo "  Installed: v${current:-unknown} (${bin_path})"
  echo "  Latest:    v${latest}"

  if [ "$current" = "$latest" ]; then
    echo ""
    echo "Already up to date."
    exit 0
  fi

  echo ""
  echo "Update available: ${current:-unknown} -> ${latest}"
  read -r -p "Do you want to continue? [y/N] " confirm
  if [[ ! "$confirm" =~ ^[yY] ]]; then
    echo "Update cancelled."
    exit 0
  fi

  asset_name="vstate_${latest}_${platform}"
  url="https://github.com/${REPO}/releases/download/v${latest}/${asset_name}"

  echo "  Downloading ${url}..."

  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT

  curl -fSL --progress-bar -o "${tmp}/${BINARY}" "$url"
  chmod +x "${tmp}/${BINARY}"

  if [ -w "$(dirname "$bin_path")" ]; then
    mv "${tmp}/${BINARY}" "$bin_path"
  else
    echo "  Need sudo to replace ${bin_path}"
    sudo mv "${tmp}/${BINARY}" "$bin_path"
  fi

  echo ""
  echo "vstate updated to v${latest} (${bin_path})"
}

main
