#!/bin/sh
# Deploy the lineage package then the Palimpsest registry to the Gno.land testnet.
# Usage: PALIMPSEREST_KEY=<key> sh scripts/deploy.sh [--dry-run]
set -eu

: "${PALIMPSEREST_RPC:=https://rpc.onyx.testnets.gno.land:443}"
: "${PALIMPSEREST_CHAIN:=onyx-1}"
: "${PALIMPSEREST_KEY:?set PALIMPSEREST_KEY to a local gnokey key name}"
PKG="gno.land/p/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/lineage/v1"
RLM="gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1"

for path in "$@"; do
  if [ "$path" = "--dry-run" ]; then
    echo "DRY RUN: addpkg $PKG from ./package"
    echo "DRY RUN: addpkg $RLM from ./realm"
    echo "DRY RUN: gnoweb https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1"
    exit 0
  fi
done

deploy() {
  pkgpath="$1"; pkgdir="$2"
  echo "deploying $pkgpath from $pkgdir"
  gnokey maketx addpkg \
    -insecure-password-stdin \
    -pkgpath "$pkgpath" -pkgdir "$pkgdir" \
    -gas-fee 60000ugnot -gas-wanted 50000000 -max-deposit 20000000ugnot \
    -chainid "$PALIMPSEREST_CHAIN" -remote "$PALIMPSEREST_RPC" \
    "$PALIMPSEREST_KEY"
}

deploy "$PKG" ./package
deploy "$RLM" ./realm
echo "PACKAGE=$PKG"
echo "REGISTRY=$RLM"
echo "UI=https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1"
