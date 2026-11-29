#!/bin/sh
set -eu

# LayerLint installer
# Usage: curl -sSL https://raw.githubusercontent.com/vviveksharma/layerLint/main/install.sh | sh
#
# Asset naming (must match .goreleaser.yml project_name + name_template):
#   layerlint_<version>_<Os>_<Arch>.tar.gz|zip
# Releases up to v2.0.0 used layerLint_* (capital L); both casings are supported
# because the exact name is looked up case-insensitively in checksums.txt.
# Example: layerlint_1.0.0_Linux_x86_64.tar.gz

REPO="vviveksharma/layerLint"
BINARY_NAME="layerlint"
GITHUB_API="https://api.github.com/repos/${REPO}/releases/latest"
DOWNLOAD_BASE="https://github.com/${REPO}/releases/download"

OS=$(uname -s)
ARCH=$(uname -m)

case "$OS" in
  Linux*) OS="Linux" ;;
  Darwin*) OS="Darwin" ;;
  MINGW*|MSYS*|CYGWIN*) OS="Windows" ;;
  *)
    echo "Error: unsupported operating system: $OS" >&2
    exit 1
    ;;
esac

case "$ARCH" in
  x86_64|amd64) ARCH="x86_64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *)
    echo "Error: unsupported architecture: $ARCH" >&2
    exit 1
    ;;
esac

download() {
  url="$1"
  out="$2"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$url" -o "$out"
  elif command -v wget >/dev/null 2>&1; then
    wget -qO "$out" "$url"
  else
    echo "Error: curl or wget is required" >&2
    exit 1
  fi
}

fetch_body() {
  url="$1"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$url"
  elif command -v wget >/dev/null 2>&1; then
    wget -qO- "$url"
  else
    echo "Error: curl or wget is required" >&2
    exit 1
  fi
}

# Prints the matching asset name from checksums.txt, or nothing when absent.
# Keep in sync with scripts/asset-name.sh (checked by scripts/test-asset-resolution.sh).
find_asset_name() {
  checksums=$1
  expected=$2
  want=$(printf '%s' "$expected" | tr 'A-Z' 'a-z')
  awk -v want="$want" '
    {
      name = $2
      sub(/\r$/, "", name)
      if (tolower(name) == want) {
        print name
        exit
      }
    }
  ' "$checksums"
}

echo "Resolving latest LayerLint release..."
RELEASE_JSON=$(fetch_body "$GITHUB_API") || {
  echo "Error: failed to query GitHub releases API" >&2
  exit 1
}

TAG=$(printf '%s' "$RELEASE_JSON" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)
if [ -z "$TAG" ]; then
  echo "Error: could not determine latest release tag" >&2
  exit 1
fi

VERSION="${TAG#v}"
if [ "$OS" = "Windows" ]; then
  ARCHIVE_EXT="zip"
else
  ARCHIVE_EXT="tar.gz"
fi

EXPECTED_ASSET="${BINARY_NAME}_${VERSION}_${OS}_${ARCH}.${ARCHIVE_EXT}"
CHECKSUMS_URL="${DOWNLOAD_BASE}/${TAG}/checksums.txt"

TMP_DIR=$(mktemp -d)
trap 'rm -rf "$TMP_DIR"' EXIT INT TERM
cd "$TMP_DIR"

echo "Downloading checksums.txt..."
download "$CHECKSUMS_URL" checksums.txt || {
  echo "Error: failed to download checksums.txt from ${CHECKSUMS_URL}" >&2
  exit 1
}

ASSET_NAME=$(find_asset_name checksums.txt "$EXPECTED_ASSET")
if [ -z "$ASSET_NAME" ]; then
  echo "Error: no asset matching ${EXPECTED_ASSET} found in checksums.txt" >&2
  echo "Names listed in checksums.txt:" >&2
  awk '{ print "  " $2 }' checksums.txt >&2
  exit 1
fi
ASSET_URL="${DOWNLOAD_BASE}/${TAG}/${ASSET_NAME}"

echo "Downloading ${ASSET_NAME}..."
download "$ASSET_URL" "$ASSET_NAME" || {
  echo "Error: failed to download ${ASSET_URL}" >&2
  exit 1
}

EXPECTED=$(awk -v f="$ASSET_NAME" '$2 == f { print $1; exit }' checksums.txt)
if [ -z "$EXPECTED" ]; then
  echo "Error: no checksum entry found for ${ASSET_NAME} in checksums.txt" >&2
  exit 1
fi

if command -v sha256sum >/dev/null 2>&1; then
  ACTUAL=$(sha256sum "$ASSET_NAME" | awk '{ print $1 }')
elif command -v shasum >/dev/null 2>&1; then
  ACTUAL=$(shasum -a 256 "$ASSET_NAME" | awk '{ print $1 }')
else
  echo "Error: sha256sum or shasum is required to verify the download" >&2
  exit 1
fi

if [ "$ACTUAL" != "$EXPECTED" ]; then
  echo "Error: checksum mismatch for ${ASSET_NAME}" >&2
  echo "  expected: ${EXPECTED}" >&2
  echo "  actual:   ${ACTUAL}" >&2
  exit 1
fi
echo "Checksum OK"

if [ "$ARCHIVE_EXT" = "tar.gz" ]; then
  tar xzf "$ASSET_NAME"
else
  if ! command -v unzip >/dev/null 2>&1; then
    echo "Error: unzip is required for Windows archives" >&2
    exit 1
  fi
  unzip -q "$ASSET_NAME"
fi

if [ "$OS" = "Windows" ]; then
  BINARY="${BINARY_NAME}.exe"
else
  BINARY="${BINARY_NAME}"
fi

if [ ! -f "$BINARY" ]; then
  echo "Error: archive did not contain ${BINARY}" >&2
  exit 1
fi

if [ -w "/usr/local/bin" ]; then
  INSTALL_DIR="/usr/local/bin"
elif [ -w "${HOME}/.local/bin" ] || mkdir -p "${HOME}/.local/bin" 2>/dev/null; then
  INSTALL_DIR="${HOME}/.local/bin"
else
  INSTALL_DIR="${HOME}/bin"
  mkdir -p "$INSTALL_DIR"
fi

echo "Installing ${BINARY} to ${INSTALL_DIR}..."
if [ -w "$INSTALL_DIR" ]; then
  mv "$BINARY" "${INSTALL_DIR}/"
  chmod +x "${INSTALL_DIR}/${BINARY}"
else
  echo "Installing to ${INSTALL_DIR} requires elevated permissions..."
  sudo mv "$BINARY" "${INSTALL_DIR}/"
  sudo chmod +x "${INSTALL_DIR}/${BINARY}"
fi

echo ""
echo "LayerLint ${TAG} installed successfully."
echo "Run 'layerlint --help' to get started."

case ":${PATH}:" in
  *:"${INSTALL_DIR}":*) ;;
  *)
    echo ""
    echo "Note: ${INSTALL_DIR} is not in your PATH."
    echo "Add this to your shell profile:"
    echo "  export PATH=\"\$PATH:${INSTALL_DIR}\""
    ;;
esac
