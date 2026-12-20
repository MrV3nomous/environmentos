#!/usr/bin/env bash
set -euo pipefail
REPOSITORY="${ENVOS_REPOSITORY:-MrV3nomous/environment-os}"
INSTALL_DIR="${ENVOS_INSTALL_DIR:-$HOME/.local/bin}"
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"
case "$OS" in linux) GOOS=linux ;; darwin) GOOS=darwin ;; *) echo "Unsupported OS: $OS" >&2; exit 1 ;; esac
case "$ARCH" in x86_64|amd64) GOARCH=amd64 ;; aarch64|arm64) GOARCH=arm64 ;; *) echo "Unsupported architecture: $ARCH" >&2; exit 1 ;; esac
mkdir -p "$INSTALL_DIR"
API="https://api.github.com/repos/$REPOSITORY/releases/latest"
RELEASE_JSON="$(curl -fsSL "$API")"
ASSET="$(printf '%s' "$RELEASE_JSON" | python3 -c 'import json,sys; d=json.load(sys.stdin); print(next((a["browser_download_url"] for a in d.get("assets",[]) if "cli-'"$GOOS"'-'"$GOARCH"'" in a["name"]), ""))')"
CHECKSUMS="$(printf '%s' "$RELEASE_JSON" | python3 -c 'import json,sys; d=json.load(sys.stdin); print(next((a["browser_download_url"] for a in d.get("assets",[]) if a["name"] == "SHA256SUMS.txt"), ""))')"
if [[ -z "$ASSET" || -z "$CHECKSUMS" ]]; then echo "Release is missing the expected CLI asset or SHA256SUMS.txt." >&2; exit 1; fi
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT
curl -fsSL "$ASSET" -o "$TMP/archive.zip"
curl -fsSL "$CHECKSUMS" -o "$TMP/SHA256SUMS.txt"
ASSET_NAME="$(basename "$ASSET")"
( cd "$TMP" && grep -E "  ${ASSET_NAME//./\.}$" SHA256SUMS.txt | sha256sum -c - )
unzip -q "$TMP/archive.zip" -d "$TMP/extracted"
BIN="$(find "$TMP/extracted" -type f -name environment-os -print -quit)"
if [[ -z "$BIN" ]]; then echo "Archive did not contain the Environment OS CLI." >&2; exit 1; fi
install -m 0755 "$BIN" "$INSTALL_DIR/environment-os"
echo "Installed Environment OS to $INSTALL_DIR/environment-os"
echo "Ensure $INSTALL_DIR is on PATH, then run: environment-os doctor"
