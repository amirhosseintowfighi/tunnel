# lane — original Rakhsh-/Sepand-style tunnels

Original code (not a copy of the decompiled PXCloud binaries; no license/lease DRM) that follows the
same architecture found by reverse engineering, plus changes aimed at surviving flow-based filtering.

| PXCloud piece | here | what differs |
|---|---|---|
| Rakhsh (UDP, DTLS, KCP, FEC, TUN) | `cmd/fastlane -proto rakhsh` (default; `internal/rakhsh`) | pion/dtls 1.2 + kcp-go (stream mode, RS FEC 10/3) over a pinned self-signed cert pair. The older Noise+facade variant is `-proto facade`. Old row: | Noise_IK instead of DTLS; **facades** (valid DNS-in-EDNS0, raw UDP) with **auto fallback**; no KCP (TCP-in-tunnel does its own retransmit) |
| Sepand (mTLS HTTP-shaped, uTLS) | `cmd/weblane` | Chrome uTLS hello, pinned cert, HMAC cookie gate, nginx **decoy** for everyone else; single stream (no multi-lane/RFC 9218 scheduler yet) |

Tests: `go test ./...` (crypto replay/reorder/tamper, strict DNS decode, facade fallback through a filtering proxy,
TLS pin + decoy). Filter simulation: `sudo test/netns_filter.sh udp|dns|auto` (client ns → nftables ns → server ns, real TUN).

See `DESIGN.md` for the opinion on the original design and what was added.

## fastlane -proto rakhsh (UDP + DTLS + KCP + FEC + TUN)
```
fastlane gencert s ; fastlane gencert c           # prints pins; writes s.crt/s.key, c.crt/c.key
fastlane server -listen :5353 -cert s -peer-pin <client pin> -tun fl0
fastlane client -server HOST:5353 -cert c -peer-pin <server pin> -tun fl0
```
Measured (netns, no filter): ping OK, iperf3 ~210 Mbit/s. Through the nftables filter simulator (UDP cut after 6 pkts), on port 5353 *and* 53: handshake never completes, tunnel dead. That matches the prediction in DESIGN.md; the facade variant is what survives that simulator.
Note: DTLS here is v1.2 (pion/dtls v3 has no DTLS 1.3), and the KCP+FEC layer runs inside DTLS, so FEC protects the DTLS-visible datagrams.
