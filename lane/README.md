# lane — original Rakhsh-/Sepand-style tunnels

Original code (not a copy of the decompiled PXCloud binaries; no license/lease DRM) that follows the
same architecture found by reverse engineering, plus changes aimed at surviving flow-based filtering.

| PXCloud piece | here | what differs |
|---|---|---|
| Rakhsh (UDP, DTLS v3, KCP, FEC, TUN) | `cmd/fastlane` | Noise_IK instead of DTLS; **facades** (valid DNS-in-EDNS0, raw UDP) with **auto fallback**; no KCP (TCP-in-tunnel does its own retransmit) |
| Sepand (mTLS HTTP-shaped, uTLS) | `cmd/weblane` | Chrome uTLS hello, pinned cert, HMAC cookie gate, nginx **decoy** for everyone else; single stream (no multi-lane/RFC 9218 scheduler yet) |

Tests: `go test ./...` (crypto replay/reorder/tamper, strict DNS decode, facade fallback through a filtering proxy,
TLS pin + decoy). Filter simulation: `sudo test/netns_filter.sh udp|dns|auto` (client ns → nftables ns → server ns, real TUN).

See `DESIGN.md` for the opinion on the original design and what was added.
