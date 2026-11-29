#!/bin/sh
# Shared release-asset lookup.
#
# Older releases publish layerLint_<ver>_<Os>_<Arch>.* while newer releases
# publish layerlint_<ver>_<Os>_<Arch>.*. GitHub URLs are case-sensitive, so the
# exact name must always come from checksums.txt rather than being guessed.
#
# Usage: find_asset_name <checksums.txt> <expected-name>
# Prints the matching name from checksums.txt, or nothing when absent.
#
# Keep in sync with the copy embedded in install.sh (the test script checks it).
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
