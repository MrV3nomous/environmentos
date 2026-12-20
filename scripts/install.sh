#!/usr/bin/env bash
set -euo pipefail

REPOSITORY="${ENVOS_REPOSITORY:-MrV3nomous/environmentos}"
INSTALL_DIR="${ENVOS_INSTALL_DIR:-$HOME/.local/bin}"
RELEASE_BASE_URL="${ENVOS_RELEASE_BASE_URL:-https://github.com/${REPOSITORY}/releases/latest/download}"
RELEASE_BASE_URL="${RELEASE_BASE_URL%/}"

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"

case "$OS" in
  linux) GOOS=linux ;;
  darwin) GOOS=darwin ;;
  *) echo "Unsupported OS: $OS" >&2; exit 1 ;;
esac

case "$ARCH" in
  x86_64|amd64) GOARCH=amd64 ;;
  aarch64|arm64) GOARCH=arm64 ;;
  *) echo "Unsupported architecture: $ARCH" >&2; exit 1 ;;
esac

ASSET_NAME="environment-os-cli-${GOOS}-${GOARCH}.zip"
ASSET_URL="${RELEASE_BASE_URL}/${ASSET_NAME}"
CHECKSUMS_URL="${RELEASE_BASE_URL}/SHA256SUMS.txt"

TMP_PARENT="${TMPDIR:-/tmp}"
TMP="$(mktemp -d "${TMP_PARENT%/}/envos-installer.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

ARCHIVE="${TMP}/${ASSET_NAME}"

echo "Downloading ${ASSET_NAME}..."
curl -fsSL "$ASSET_URL" -o "$ARCHIVE"
curl -fsSL "$CHECKSUMS_URL" -o "${TMP}/SHA256SUMS.txt"

EXPECTED_HASH="$(
  awk -v name="$ASSET_NAME" '$2 == name { print $1; exit }' \
    "${TMP}/SHA256SUMS.txt"
)"

if [[ ! "$EXPECTED_HASH" =~ ^[[:xdigit:]]{64}$ ]]; then
  echo "No valid SHA-256 checksum found for ${ASSET_NAME}." >&2
  exit 1
fi

if command -v sha256sum >/dev/null 2>&1; then
  ACTUAL_HASH="$(sha256sum "$ARCHIVE" | awk '{ print $1 }')"
elif command -v shasum >/dev/null 2>&1; then
  ACTUAL_HASH="$(shasum -a 256 "$ARCHIVE" | awk '{ print $1 }')"
else
  echo "Neither sha256sum nor shasum is available; cannot verify download." >&2
  exit 1
fi

EXPECTED_HASH="$(printf '%s' "$EXPECTED_HASH" | tr '[:upper:]' '[:lower:]')"
ACTUAL_HASH="$(printf '%s' "$ACTUAL_HASH" | tr '[:upper:]' '[:lower:]')"

if [[ "$ACTUAL_HASH" != "$EXPECTED_HASH" ]]; then
  echo "SHA-256 verification failed for ${ASSET_NAME}." >&2
  exit 1
fi

echo "SHA-256 verified."

mkdir -p "${TMP}/extracted"
unzip -q "$ARCHIVE" -d "${TMP}/extracted"

BIN="$(find "${TMP}/extracted" -type f -name environment-os -print -quit)"

if [[ -z "$BIN" ]]; then
  echo "Archive did not contain the Environment OS CLI." >&2
  exit 1
fi

mkdir -p "$INSTALL_DIR"
install -m 0755 "$BIN" "${INSTALL_DIR}/environment-os"

echo "Installed Environment OS to ${INSTALL_DIR}/environment-os"
echo "Ensure ${INSTALL_DIR} is on PATH, then run: environment-os doctor"
