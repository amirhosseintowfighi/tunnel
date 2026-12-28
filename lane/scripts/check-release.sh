#!/bin/bash
# Before a release is built: is VERSION well formed, is it in the changelog, and
# can it be signed? A final version must be signed; v1.2.3-rc.1 may go without
# as long as the repository holds no key.
#   RELEASE_KEY=... scripts/check-release.sh VERSION
set -euo pipefail
cd "$(dirname "$0")/.."
V=${1:?usage: check-release.sh VERSION}
no(){ echo "::error::$*"; exit 1; }
[[ $V =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-rc\.[1-9][0-9]*)?$ ]] || no "$V: expected a version like v1.2.3 or v1.2.3-rc.1"
scripts/release-notes.sh "$V" > /dev/null || no "CHANGELOG.md has no section for ${V%%-*}"
PUB=internal/update/release.pub
if ! grep -q 'BEGIN PUBLIC KEY' $PUB; then
  [[ $V == *-* ]] || no "a final release must be signed, and there is no release key yet: run lane/scripts/release-key.sh on your own computer"
  echo "::warning::no release key yet: $V will not be signed"; exit 0
fi
[ -n "${RELEASE_KEY:-}" ] || no "the secret RELEASE_KEY is missing"
pub(){ openssl pkey "$@" -pubout -outform DER 2>/dev/null | sha256sum; }
want=$(pub -pubin -in $PUB)
[ "$(printf '%s\n' "$RELEASE_KEY" | pub)" = "$want" ] || no "the secret RELEASE_KEY does not belong to $PUB"
[ "$(sed -n "/^KEY='/,/'\$/p" install.sh | sed "s/^KEY='//; s/'\$//" | pub -pubin)" = "$want" ] || no "install.sh holds another key than $PUB"
echo "$V can be released and signed"
