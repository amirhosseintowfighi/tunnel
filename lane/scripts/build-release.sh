#!/bin/bash
# Build a FastLane release tarball for the machine's own architecture:
#   scripts/build-release.sh v1.2.3   ->  out/fastlane-v1.2.3-linux-<arch>.tar.gz
# The tarball holds the fastlane binary plus the bundled Golden-GRE, khaymali and
# Lightway (static builds from third_party/, see their LICENSE files).
# Needs: go, gcc (static glibc), rustup, musl-tools, cmake, autoconf, automake,
# libtool, clang, python3, initialised submodules.
set -euo pipefail
cd "$(dirname "$0")/.."
V=${1:?usage: build-release.sh VERSION}
case "$(uname -m)" in
  x86_64) A=amd64; RT=x86_64-unknown-linux-musl ;;
  aarch64) A=arm64; RT=aarch64-unknown-linux-musl ;;
  *) echo "unsupported arch $(uname -m)"; exit 1 ;;
esac
GG=third_party/golden-gre; KM=third_party/khaymali; LW=third_party/lightway
[ -f $GG/relay/golden-gre-relay.c ] && [ -f $KM/Cargo.toml ] && [ -f $LW/Cargo.toml ] || { echo "run: git submodule update --init"; exit 1; }

S=$(mktemp -d); trap 'rm -rf "$S"' EXIT
mkdir -p "$S/lib" "$S/LICENSES" out

echo "==> fastlane ($A)"
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$V" -o "$S/fastlane" ./cmd/fastlane

echo "==> golden-gre relay"
gcc -O2 -static -pthread -o "$S/lib/golden-gre-relay" $GG/relay/golden-gre-relay.c $GG/relay/monocypher.c
strip "$S/lib/golden-gre-relay"
for f in up down relay check; do install -m 0755 $GG/scripts/golden-gre-$f.sh "$S/lib/"; done
cp $GG/LICENSE "$S/LICENSES/golden-gre.LICENSE"

# C code built by Rust crates (wolfSSL in Lightway) goes through musl-gcc, which
# does not see the kernel headers; give it only those (not the glibc headers).
KH="$S/kernel-headers"; mkdir -p "$KH"
for d in linux asm-generic; do ln -s /usr/include/$d "$KH/$d"; done
ln -s "/usr/include/$(gcc -dumpmachine)/asm" "$KH/asm"
RTU=${RT//-/_}
MCF="-isystem $KH"
# Ubuntu's aarch64 gcc defaults to outline atomics, whose libgcc helper needs
# glibc's __getauxval (missing in musl); inline the atomics instead.
[ "$A" = arm64 ] && MCF="$MCF -mno-outline-atomics"
export "CC_$RTU=musl-gcc" "CFLAGS_$RTU=$MCF"

echo "==> khaymali"
TC=$(sed -n 's/^channel *= *"\(.*\)"/\1/p' $KM/rust-toolchain.toml)
rustup toolchain install "$TC" --profile minimal --target "$RT" >/dev/null
(cd $KM && cargo +"$TC" build --release --locked --target "$RT")
install -m 0755 $KM/target/$RT/release/khaymali "$S/lib/khaymali"
cp $KM/LICENSE "$S/LICENSES/khaymali.LICENSE"

echo "==> lightway"
TC=$(sed -n 's/^channel *= *"\(.*\)"/\1/p' $LW/rust-toolchain.toml)
rustup toolchain install "$TC" --profile minimal --target "$RT" >/dev/null
(cd $LW && cargo +"$TC" build --release --locked --target "$RT" -p lightway-client -p lightway-server)
for b in lightway-client lightway-server; do
  install -m 0755 $LW/target/$RT/release/$b "$S/lib/$b"
  strip "$S/lib/$b"
done
cp $LW/LICENSE "$S/LICENSES/lightway.LICENSE"

echo "==> licences"
scripts/notices.sh --check
cp ../LICENSE ../THIRD_PARTY_NOTICES "$S/LICENSES/"
for r in $KM $LW; do
  TC=$(sed -n 's/^channel *= *"\(.*\)"/\1/p' $r/rust-toolchain.toml)
  (cd $r && cargo +"$TC" metadata --format-version 1 --locked --filter-platform "$RT") |
    scripts/crate-licenses.py "$S/LICENSES/rust/$(basename $r)"
done
cp "$(find $LW/target/$RT/release/build -path '*wolfssl-src/COPYING' | head -1)" "$S/LICENSES/wolfssl.COPYING"

cat > "$S/LICENSES/README" <<EOF
fastlane          FastLane    $V  https://github.com/amirhosseintowfighi/tunnel  (LICENSE)
lib/golden-gre-*  Golden-GRE  $(git -C $GG rev-parse HEAD)  https://github.com/LivingG0D/Golden-GRE  (Apache-2.0)
lib/khaymali      khaymali    $(git -C $KM rev-parse HEAD)  https://github.com/DevSorena/khaymali    (MIT)
lib/lightway-*    Lightway    $(git -C $LW rev-parse HEAD)  https://github.com/expressvpn/lightway   (AGPL-3.0)

Lightway is AGPL-3.0. Its complete source for this exact build is the commit
above, also included in the FastLane repository as lane/third_party/lightway.
Its Cargo.lock fixes the source of every crate, wolfSSL (GPL-3.0) included.
THIRD_PARTY_NOTICES covers what is compiled into fastlane, rust/ the crates in
khaymali and Lightway.
EOF
# no names, times or order of this machine in the archive
tar -C "$S" --sort=name --owner=0 --group=0 --numeric-owner --mtime="@$(git log -1 --format=%ct)" -cf - fastlane lib LICENSES |
  gzip -9n > "out/fastlane-$V-linux-$A.tar.gz"
echo "==> out/fastlane-$V-linux-$A.tar.gz"
