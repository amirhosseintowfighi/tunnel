#!/bin/bash
# The text of a GitHub release: the changelog of VERSION, and how to install it.
set -euo pipefail
cd "$(dirname "$0")/../.."
V=${1:?usage: release-notes.sh VERSION}; R=https://github.com/amirhosseintowfighi/tunnel
log=$(awk -v h="## ${V%%-*}" '/^## /{on=($0==h || index($0, h " ")==1); next} on' CHANGELOG.md)
[ -n "${log//[$'\n ']/}" ] || { echo "no changelog for $V" >&2; exit 1; }
cat <<X
Install (Linux, amd64 or arm64):

\`\`\`
curl -fsSLO $R/releases/download/$V/install.sh
sudo sh install.sh
sudo fastlane
\`\`\`

Update: \`sudo fastlane update$([[ $V == *-* ]] && echo " -version $V")\`. From v1.2.0 or older, read this first: [English]($R/blob/$V/docs/en/migration.md), [فارسی]($R/blob/$V/docs/migration.md).

${log//](docs\//]($R/blob/$V/docs/}

### Check this release
\`gh attestation verify fastlane-$V-linux-amd64.tar.gz --repo amirhosseintowfighi/tunnel\`; more in [SECURITY.md]($R/blob/$V/SECURITY.md).

Contains Golden-GRE (Apache-2.0), khaymali (MIT) and Lightway (AGPL-3.0; its source is \`lane/third_party/lightway\` at the pinned commit). Licences are in \`LICENSES/\`.
Tested on GitHub's machines with a model of the filter, not on real Iranian networks: run \`fastlane probe\` from inside Iran.
X
