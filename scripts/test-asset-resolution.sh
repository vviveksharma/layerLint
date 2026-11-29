#!/bin/sh
# Verifies that release archives resolve regardless of whether the release used
# layerLint_* (legacy) or layerlint_* (current) asset names.
set -eu

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
. "${SCRIPT_DIR}/asset-name.sh"

CHECKSUMS_LEGACY="${SCRIPT_DIR}/testdata/checksums-legacy.txt"
CHECKSUMS_CURRENT="${SCRIPT_DIR}/testdata/checksums-current.txt"

failures=0

check_asset() {
  checksums=$1
  expected=$2
  want=$3
  got=$(find_asset_name "$checksums" "$expected")
  if [ "$got" = "$want" ]; then
    echo "ok   $(basename "$checksums"): ${expected} -> ${got}"
  else
    echo "FAIL $(basename "$checksums"): ${expected} -> '${got}', want '${want}'" >&2
    failures=$((failures + 1))
  fi
}

# The lookup is always called with the lowercase expected name (what the
# installer/action build), and must return the exact spelling from the fixture.
for checksums in "$CHECKSUMS_LEGACY" "$CHECKSUMS_CURRENT"; do
  case "$(basename "$checksums")" in
    *legacy*) prefix="layerLint" ;;
    *) prefix="layerlint" ;;
  esac
  check_asset "$checksums" "layerlint_2.0.0_Linux_x86_64.tar.gz" "${prefix}_2.0.0_Linux_x86_64.tar.gz"
  check_asset "$checksums" "layerlint_2.0.0_Darwin_arm64.tar.gz" "${prefix}_2.0.0_Darwin_arm64.tar.gz"
  check_asset "$checksums" "layerlint_2.0.0_Windows_x86_64.zip" "${prefix}_2.0.0_Windows_x86_64.zip"
done

# install.sh cannot source scripts/asset-name.sh because it is piped from curl,
# so it embeds an identical copy. Fail if the two copies drift.
extract_lookup() {
  sed -n '/^find_asset_name() {/,/^}/p' "$1"
}
if [ "$(extract_lookup "${SCRIPT_DIR}/asset-name.sh")" != "$(extract_lookup "${SCRIPT_DIR}/../install.sh")" ]; then
  echo "FAIL install.sh find_asset_name does not match scripts/asset-name.sh" >&2
  failures=$((failures + 1))
fi

if [ "$failures" -gt 0 ]; then
  echo "${failures} check(s) failed" >&2
  exit 1
fi

echo "All asset-resolution checks passed."
