#!/bin/bash
# iso.sh SCRIPT: run a test with its own processes, mounts and network, so that
# it cannot touch this machine's FastLane and several can run at once. Needs root.
exec unshare -mpfn --mount-proc bash -c '
set -e
mount --make-rprivate /; mkdir -p /usr/local/lib/fastlane /etc/netns /var/lib/fastlane
K=$(mktemp -d); cp -a /usr/local/lib/fastlane $K/
mount -t tmpfs t /usr/local/lib/fastlane; cp -a $K/fastlane/. /usr/local/lib/fastlane/; rm -rf $K
mkdir -p /etc/systemd/system /etc/golden-gre; for d in /run /etc/netns /var/lib/fastlane /etc/systemd/system /etc/golden-gre; do mount -t tmpfs t $d; done
mkdir -p /run/netns; ip link set lo up
exec "$0"' "$1"
