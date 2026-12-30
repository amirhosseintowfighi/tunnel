#!/bin/sh
# FastLane installer. Download it, have a look, run it:
#   curl -fsSLO https://github.com/amirhosseintowfighi/tunnel/releases/latest/download/install.sh && sudo sh install.sh
# From a copied archive (SHA256SUMS and SHA256SUMS.sig next to it):  sudo sh install.sh ./fastlane-v1.2.3-linux-amd64.tar.gz
set -eu
REPO=amirhosseintowfighi/tunnel
# The release this copy of the script came with; empty in the repository, where
# the newest release is asked for.
DEFAULT=
# The key releases are signed with (scripts/release-key.sh puts it here).
KEY='-----BEGIN PUBLIC KEY-----
MFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAEFLOU5LcVjmni2S4w6SVQ8YSvd0hf
2/jZ1tj231RiCe1ByMPZH87UW3p2Mxo1PvAstDBiTl7LdDeTEzKcw8/sig==
-----END PUBLIC KEY-----'

# In one piece, so that a script that was cut off on the way does nothing at all.
main() {
BIN=${FASTLANE_BIN:-/usr/local/bin}
LIB=${FASTLANE_LIB:-/usr/local/lib/fastlane/bin}
DOC=${FASTLANE_DOC:-/usr/local/share/doc/fastlane}
die() { echo "FastLane was not installed: $*" >&2; exit 1; }
[ "$(id -u)" = 0 ] || die "run as root (sudo)"
[ "$(uname -s)" = Linux ] || die "Linux only"
case "$(uname -m)" in x86_64|amd64) A=amd64;; aarch64|arm64) A=arm64;; *) die "unsupported CPU $(uname -m)";; esac
umask 022
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT

FILE=${1:-}
if [ -n "$FILE" ]; then
  F=$(basename "$FILE"); D=$(dirname "$FILE")
  VER=${F#fastlane-}; VER=${VER%"-linux-$A.tar.gz"}
  [ "$F" = "fastlane-$VER-linux-$A.tar.gz" ] || die "expected a file named like fastlane-v1.2.3-linux-$A.tar.gz"
  for f in "$F" SHA256SUMS; do cp "$D/$f" "$T/$f" || die "$D/$f is missing"; done
  [ -z "$KEY" ] || cp "$D/SHA256SUMS.sig" "$T/" || die "$D/SHA256SUMS.sig is missing"
else
  VER=${FASTLANE_VERSION:-$DEFAULT}
  [ -n "$VER" ] || VER=$(curl -fsSL --proto '=https' "https://api.github.com/repos/$REPO/releases/latest" | sed -n 's/.*"tag_name": *"\([^"]*\)".*/\1/p' | head -1)
  case "$VER" in ''|*[!A-Za-z0-9._-]*) die "cannot determine the version";; esac
  F="fastlane-$VER-linux-$A.tar.gz"
  B="https://github.com/$REPO/releases/download/$VER"
  echo "Downloading FastLane $VER ($A)..."
  get() { curl -fsSL --proto '=https' --max-filesize "$2" -o "$T/$1" "$B/$1" || die "cannot download $B/$1"; }
  get SHA256SUMS 1048576
  [ -z "$KEY" ] || get SHA256SUMS.sig 65536
  get "$F" 536870912
fi

if [ -n "$KEY" ]; then
  command -v openssl >/dev/null || die "openssl is needed to check the signature; install it and try again"
  printf '%s\n' "$KEY" > "$T/key.pem"
  openssl base64 -d -A -in "$T/SHA256SUMS.sig" -out "$T/sig" 2>/dev/null &&
    openssl dgst -sha256 -verify "$T/key.pem" -signature "$T/sig" "$T/SHA256SUMS" >/dev/null 2>&1 ||
    die "SHA256SUMS is not signed by the FastLane release key"
  echo "signature ok"
else
  echo "note: releases are not signed yet; only the checksum is checked"
fi
want=$(awk -v f="$F" '$2 == f || $2 == "*" f {print $1; exit}' "$T/SHA256SUMS")
got=$(sha256sum "$T/$F" | cut -d' ' -f1)
[ -n "$want" ] && [ "$want" = "$got" ] || die "checksum mismatch"
echo "checksum ok"

# only plain files and directories, inside the archive, once each, and not too much
tar -tvzf "$T/$F" > "$T/list" || die "the archive is damaged"
awk '{ n=$NF; sub(/^\.\//, "", n); size+=$3 }
  !/^[-d]/ || NF != 6 || n ~ /^\// || n ~ /(^|\/)\.\.(\/|$)/ || (n != "" && seen[n]++) { bad=1 }
  END { exit bad || NR > 10000 || size > 805306368 }' "$T/list" || die "the archive holds something a release never does"
mkdir "$T/x"
tar -xzf "$T/$F" -C "$T/x" --no-same-owner 2>/dev/null || tar -xzof "$T/$F" -C "$T/x" || die "cannot unpack"
out=$("$T/x/fastlane" version) || die "the program does not run on this system"
[ "$out" = "fastlane $VER" ] || die "the archive holds $out, not $VER"

# copy everything next to its place first; then only renames are left, and the
# files of the previous version stay as *.prev (fastlane update -rollback)
mkdir -p "$BIN" "$LIB" "$DOC"
: > "$T/plan"
[ ! -d "$T/x/lib" ] || for f in "$T"/x/lib/*; do echo "$LIB/$(basename "$f") $f" >> "$T/plan"; done
echo "$BIN/fastlane $T/x/fastlane" >> "$T/plan"
while read -r dst src; do
  { cp "$src" "$dst.new" && chmod 0755 "$dst.new"; } || { while read -r d _; do rm -f "$d.new"; done < "$T/plan"; die "cannot write $dst"; }
done < "$T/plan"
while read -r dst _; do
  rm -f "$dst.prev"; [ ! -e "$dst" ] || ln "$dst" "$dst.prev" 2>/dev/null || cp -p "$dst" "$dst.prev"
  mv -f "$dst.new" "$dst"
done < "$T/plan"
if [ -d "$T/x/LICENSES" ]; then rm -rf "$DOC/LICENSES"; cp -R "$T/x/LICENSES" "$DOC/"; fi

echo "Installed $BIN/fastlane $VER (+ bundled tunnels in $LIB)"
if [ -d /run/systemd/system ] && systemctl is-active --quiet fastlane; then
  echo "FastLane is running the previous version until you restart it: sudo systemctl restart fastlane"
  echo "If the new one does not work: sudo fastlane update -rollback"
else
  echo "Next: sudo fastlane      (interactive setup wizard)"
fi
}
main "$@"
