#!/bin/sh
# FastLane installer:  curl -fsSL https://github.com/amirhosseintowfighi/tunnel/releases/latest/download/install.sh | sudo sh
set -eu
REPO=amirhosseintowfighi/tunnel
[ "$(id -u)" = 0 ] || { echo "run as root (sudo)"; exit 1; }
[ "$(uname -s)" = Linux ] || { echo "Linux only"; exit 1; }
case "$(uname -m)" in x86_64|amd64) A=amd64;; aarch64|arm64) A=arm64;; *) echo "unsupported CPU $(uname -m)"; exit 1;; esac
VER=${FASTLANE_VERSION:-}
if [ -z "$VER" ]; then
  VER=$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" | sed -n 's/.*"tag_name": *"\([^"]*\)".*/\1/p' | head -1)
fi
[ -n "$VER" ] || { echo "cannot determine latest version"; exit 1; }
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
F="fastlane-$VER-linux-$A.tar.gz"
B="https://github.com/$REPO/releases/download/$VER"
echo "Downloading FastLane $VER ($A)..."
curl -fsSL -o "$T/$F" "$B/$F"
curl -fsSL -o "$T/SHA256SUMS" "$B/SHA256SUMS"
( cd "$T" && grep " $F\$" SHA256SUMS | sha256sum -c - ) || { echo "checksum mismatch, aborting"; exit 1; }
tar -xzf "$T/$F" -C "$T"
install -m 0755 "$T/fastlane" /usr/local/bin/fastlane
# bundled tunnels (Golden-GRE, khaymali) and their licenses
if [ -d "$T/lib" ]; then
  mkdir -p /usr/local/lib/fastlane/bin /usr/local/share/doc/fastlane
  for f in "$T"/lib/*; do install -m 0755 "$f" /usr/local/lib/fastlane/bin/; done
  cp -r "$T/LICENSES" /usr/local/share/doc/fastlane/
fi
echo "Installed /usr/local/bin/fastlane (+ Golden-GRE, khaymali in /usr/local/lib/fastlane/bin)"
if [ -d /run/systemd/system ] && systemctl is-active --quiet fastlane; then
  echo "FastLane is running the previous version until you restart it: sudo systemctl restart fastlane"
fi
echo "Next: sudo fastlane      (interactive setup wizard)"
