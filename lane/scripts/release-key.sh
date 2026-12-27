#!/bin/bash
# Make the key that signs releases. Run this once, on your own computer:
#
#   lane/scripts/release-key.sh ~/fastlane-release.key
#
# The private key goes to that file (keep it, and a copy somewhere safe; never
# commit it). The public key goes into internal/update/release.pub and
# install.sh: commit both. From then on releases without a signature are refused.
set -euo pipefail
cd "$(dirname "$0")/.."
OUT=${1:?usage: release-key.sh FILE_FOR_THE_PRIVATE_KEY}
case "$(realpath -m "$OUT")" in "$(realpath ..)"/*) echo "put the private key outside the repository"; exit 1;; esac
if [ ! -e "$OUT" ]; then
  (umask 077; openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -out "$OUT")
  echo "made $OUT"
else
  echo "using the key in $OUT"
fi
PUB=$(openssl pkey -in "$OUT" -pubout)
printf '%s\n' "$PUB" > internal/update/release.pub
PUB=$PUB perl -0pi -e "s/^KEY='[^']*'/KEY='\$ENV{PUB}'/m" install.sh
cat <<X
The public key is in internal/update/release.pub and install.sh: commit them.
Now give the private key to GitHub, as the secret RELEASE_KEY:
  https://github.com/amirhosseintowfighi/tunnel/settings/secrets/actions/new
  (or: gh secret set RELEASE_KEY < "$OUT")
X
