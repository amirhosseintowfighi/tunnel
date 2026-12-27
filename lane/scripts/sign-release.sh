#!/bin/bash
# Sign DIR/SHA256SUMS with the key in $RELEASE_KEY (PEM) -> DIR/SHA256SUMS.sig,
# and check the result with the public key in the repository.
set -euo pipefail
cd "$(dirname "$0")/.."
D=${1:?usage: sign-release.sh DIR}
PUB=internal/update/release.pub
if ! grep -q 'BEGIN PUBLIC KEY' $PUB; then
  echo "::warning::no release key yet (scripts/release-key.sh): this release is not signed"; exit 0
fi
[ -n "${RELEASE_KEY:-}" ] || { echo "::error::the secret RELEASE_KEY is missing: programs that know the key would refuse this release"; exit 1; }
K=$(mktemp); S=$(mktemp); trap 'rm -f "$K" "$S"' EXIT
printf '%s\n' "$RELEASE_KEY" > "$K"
openssl dgst -sha256 -sign "$K" -out "$S" "$D/SHA256SUMS"
openssl dgst -sha256 -verify $PUB -signature "$S" "$D/SHA256SUMS"
openssl base64 -A -in "$S" > "$D/SHA256SUMS.sig"
