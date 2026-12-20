#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP_PARENT="${TMPDIR:-/tmp}"
TMP="$(mktemp -d "${TMP_PARENT%/}/envos-installer.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"

case "$OS" in
  linux) GOOS=linux ;;
  darwin) GOOS=darwin ;;
  *) echo "Unsupported test OS: $OS" >&2; exit 1 ;;
esac

case "$ARCH" in
  x86_64|amd64) GOARCH=amd64 ;;
  aarch64|arm64) GOARCH=arm64 ;;
  *) echo "Unsupported test architecture: $ARCH" >&2; exit 1 ;;
esac

ASSET_NAME="environment-os-cli-${GOOS}-${GOARCH}.zip"
ARTIFACT_DIR_NAME="environment-os-cli-${GOOS}-${GOARCH}"
RELEASE_DIR="${TMP}/release"
INSTALL_DIR="${TMP}/installed"
ARTIFACT_DIR="${RELEASE_DIR}/${ARTIFACT_DIR_NAME}"

mkdir -p "$ARTIFACT_DIR" "$INSTALL_DIR"

if ! command -v zip >/dev/null 2>&1; then
  echo "zip is required for the installer smoke test." >&2
  exit 1
fi

make_release_fixture() {
  local version="$1"

  rm -f "${RELEASE_DIR}/${ASSET_NAME}"
  rm -f "${RELEASE_DIR}/SHA256SUMS.txt"
  rm -f "${ARTIFACT_DIR}/environment-os"

  cat > "${ARTIFACT_DIR}/environment-os" <<STUB
#!/usr/bin/env sh
printf '%s\n' '${version}'
STUB

  chmod 0755 "${ARTIFACT_DIR}/environment-os"

  (
    cd "$RELEASE_DIR"
    zip -qr "$ASSET_NAME" "$ARTIFACT_DIR_NAME"
  )

  (
    cd "$RELEASE_DIR"

    if command -v sha256sum >/dev/null 2>&1; then
      sha256sum "$ASSET_NAME" > SHA256SUMS.txt
    elif command -v shasum >/dev/null 2>&1; then
      shasum -a 256 "$ASSET_NAME" > SHA256SUMS.txt
    else
      echo "Neither sha256sum nor shasum is available." >&2
      exit 1
    fi
  )
}

run_installer() {
  ENVOS_RELEASE_BASE_URL="file://${RELEASE_DIR}" \
  ENVOS_INSTALL_DIR="$INSTALL_DIR" \
    bash "${ROOT}/scripts/install.sh"
}

assert_installed_version() {
  local expected="$1"
  local actual

  if [[ ! -x "${INSTALL_DIR}/environment-os" ]]; then
    echo "Installed executable is missing or not executable." >&2
    exit 1
  fi

  actual="$("${INSTALL_DIR}/environment-os" --version)"

  if [[ "$actual" != "$expected" ]]; then
    echo "Expected installed version '${expected}', got '${actual}'." >&2
    exit 1
  fi
}

# 1. Fresh install.
make_release_fixture "environment-os-install-smoke-v1"
run_installer
assert_installed_version "environment-os-install-smoke-v1"
echo "Fresh installation passed."

# 2. Upgrade over the existing installation.
make_release_fixture "environment-os-install-smoke-v2"
run_installer
assert_installed_version "environment-os-install-smoke-v2"
echo "Upgrade installation passed."

# 3. Tamper with the archive while retaining the original checksum.
printf '%s' 'tampered-archive-data' >> "${RELEASE_DIR}/${ASSET_NAME}"

if run_installer > "${TMP}/tampered-install.log" 2>&1; then
  echo "Installer accepted a tampered archive." >&2
  exit 1
fi

if ! grep -Fq "SHA-256 verification failed" "${TMP}/tampered-install.log"; then
  cat "${TMP}/tampered-install.log" >&2
  echo "Installer failed for an unexpected reason." >&2
  exit 1
fi

# A failed update must leave the previous working binary untouched.
assert_installed_version "environment-os-install-smoke-v2"
echo "Tampered archive rejected; existing installation preserved."

echo "POSIX installer smoke test passed on ${GOOS}/${GOARCH}."
