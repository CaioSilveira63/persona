#!/bin/sh
# Installs or updates Persona on macOS and Linux, for your user only.
#   curl -fsSL https://30doradus.dev/persona/install.sh | sh
# PERSONA_VERSION=v1.2.3 chooses a release; PERSONA_BIN chooses the folder.
set -eu

fail() {
  echo "persona: $1" >&2
  exit 1
}

checksum() {
  if command -v sha256sum >/dev/null; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d ' ' -f 1
}

# In a function, so a download cut short runs nothing.
main() {
  [ "$(id -u)" != 0 ] || fail "run this as your own user, without sudo"
  command -v curl >/dev/null || fail "curl is needed"

  case $(uname -s) in
    Darwin) os=darwin ;;
    Linux) os=linux ;;
    *) fail "this installer is for macOS and Linux" ;;
  esac
  case $(uname -m) in
    x86_64 | amd64) arch=amd64 ;;
    arm64 | aarch64) arch=arm64 ;;
    *) fail "there is no Persona for $(uname -m) processors" ;;
  esac
  # A terminal under Rosetta calls an Apple chip x86_64.
  if [ "$os" = darwin ] && [ "$(sysctl -n sysctl.proc_translated 2>/dev/null || true)" = 1 ]; then arch=arm64; fi

  releases=https://github.com/CaioSilveira63/persona/releases
  if [ -n "${PERSONA_VERSION:-}" ]; then from=$releases/download/$PERSONA_VERSION; else from=$releases/latest/download; fi
  from=${PERSONA_DOWNLOAD:-$from} # for tests
  file=persona-$os-$arch
  bin=${PERSONA_BIN:-$HOME/.local/bin}

  mkdir -p "$bin"
  tmp=$(mktemp -d "$bin/.persona-XXXXXX")
  trap 'rm -rf "$tmp"' EXIT
  trap 'exit 1' HUP INT TERM

  echo "Downloading Persona..."
  curl -fsSL -o "$tmp/$file" "$from/$file" || fail "the download failed"
  curl -fsSL -o "$tmp/SHA256SUMS" "$from/SHA256SUMS" || fail "the download failed"
  want=$(awk -v file="$file" '$2 == file { print $1 }' "$tmp/SHA256SUMS")
  [ -n "$want" ] && [ "$(checksum "$tmp/$file")" = "$want" ] || fail "the download is damaged; try again"

  chmod 755 "$tmp/$file"
  mv -f "$tmp/$file" "$bin/persona"
  "$bin/persona" install

  case ":$PATH:" in
    *":$bin:"*) ;;
    *) printf '\nTo use the persona command in a terminal, add %s to your PATH.\n' "$bin" ;;
  esac
}

main
