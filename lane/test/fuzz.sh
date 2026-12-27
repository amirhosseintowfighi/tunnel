#!/bin/bash
# Runs every fuzz test for a short time: test/fuzz.sh [TIME, default 15s]
# With root and nft, nft itself checks the firewall scripts too.
set -u
cd "$(dirname "$0")/.." || exit
T=${1:-15s}; bad=0
[ "$(id -u)" = 0 ] && command -v nft > /dev/null && export FUZZ_NFT=1
while IFS=: read -r file fn; do
  out=$(go test -run '^$' -fuzz "^$fn\$" -fuzztime "$T" "./$(dirname "$file")" 2>&1) && r=ok || { r=FAIL; bad=1; }
  echo "$r $fn $(grep -oE 'execs: [0-9]+' <<< "$out" | tail -1)"
  [ $r = ok ] || tail -30 <<< "$out"
done < <(grep -rnoE '^func Fuzz[A-Za-z]+' --include='*_test.go' internal | sed -E 's/:[0-9]+:func /:/')
[ $bad = 0 ] && echo PASS || echo FAIL
exit $bad
