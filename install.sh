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

pick_install_dir() {
  local candidates=(
    "/usr/local/bin"
    "$HOME/.local/bin"
    "$HOME/bin"
  )

  for dir in "${candidates[@]}"; do
    if echo ":$PATH:" | grep -q ":${dir}:"; then
      echo "$dir"
      return
    fi
  done

  echo "$HOME/.local/bin"
}

ensure_in_path() {
  local dir="$1"

  if echo ":$PATH:" | grep -q ":${dir}:"; then
    return
  fi

  local shell_name rc_file line
  shell_name="$(basename "${SHELL:-/bin/bash}")"
  line="export PATH=\"${dir}:\$PATH\""

  case "$shell_name" in
    zsh)  rc_file="$HOME/.zshrc" ;;
    bash)
      if [ -f "$HOME/.bash_profile" ]; then
        rc_file="$HOME/.bash_profile"
      else
        rc_file="$HOME/.bashrc"
      fi
      ;;
    fish)
      rc_file="$HOME/.config/fish/config.fish"
      line="fish_add_path ${dir}"
      ;;
    *)    rc_file="$HOME/.profile" ;;
  esac

  if [ -f "$rc_file" ] && grep -qF "$dir" "$rc_file" 2>/dev/null; then
    return
  fi

  echo "" >> "$rc_file"
  echo "# Added by vstate installer" >> "$rc_file"
  echo "$line" >> "$rc_file"

  echo ""
  echo "  Added ${dir} to PATH in ${rc_file}"
  echo "  Run 'source ${rc_file}' or open a new terminal for it to take effect."
}

main() {
  echo "Installing vstate..."

  local platform version asset_name url tmp install_dir

  platform="$(detect_platform)"
  version="$(latest_version)"

  if [ -z "$version" ]; then
    echo "Could not determine the latest version. Check https://github.com/${REPO}/releases" >&2
    exit 1
  fi

  install_dir="$(pick_install_dir)"
  asset_name="vstate_${version}_${platform}"
  url="https://github.com/${REPO}/releases/download/v${version}/${asset_name}"

  echo "  Version:  v${version}"
  echo "  Platform: ${platform}"
  echo "  Target:   ${install_dir}"

  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT

  curl -fSL --progress-bar -o "${tmp}/${BINARY}" "$url"
  chmod +x "${tmp}/${BINARY}"

  mkdir -p "$install_dir"

  if [ -w "$install_dir" ]; then
    mv "${tmp}/${BINARY}" "${install_dir}/${BINARY}"
  else
    echo "  Need sudo to install to ${install_dir}"
    sudo mv "${tmp}/${BINARY}" "${install_dir}/${BINARY}"
  fi

  ensure_in_path "$install_dir"

  echo ""
  echo "vstate v${version} installed to ${install_dir}/${BINARY}"
  echo ""
  echo "Run 'vstate doctor install' to set up core dependencies."
  echo "Run 'vstate doctor install --agent' to also install local LLM (Ollama)."
  echo ""
  echo "Run 'vstate help' to get started."
}

main
