> Early notes, kept for the reasoning behind the first design. Parts are out of date (ICMP, FEC and key rotation exist now);
> the current design is in [docs/en/architecture.md](../docs/en/architecture.md).

# Opinion on the original design, and what this adds

## Evidence tiers (same convention as the comparison report)
- **A** third-party measurement on Iranian paths (Golden-GRE `FILTER.md`, one author, path-specific, Oct 2026):
  UDP flows cut after ~6 packets, TCP after the first few KB, GRE/other IP protocols cut, ICMP echo and
  UDP/53 with a valid DNS message pass. Flow-based, not content-based.
- **B** measured here (netns + nftables simulator that *encodes tier A as rules*; it proves the code reacts
  correctly to those rules, **not** that Iranian DPI behaves that way today).
- **C** reasoning.

## Is the original (Rakhsh/Sepand) design good?
Engineering: good. Anti-censorship under *this* filter model: mixed, and I would not rely on it alone.

1. **DTLS v3 over arbitrary UDP port (Rakhsh)** — C/A: a DTLS ClientHello is a recognisable fingerprint, and per tier A an
   unrecognised UDP flow dies after ~6 packets regardless of content. DTLS handshake alone is >6 packets. Predict: cut.
2. **KCP+FEC over an L3 TUN** — C: TCP-over-KCP-over-UDP gives double retransmit/congestion control (meltdown
   under loss) and a very regular packet-size/timing signature. FEC is the right idea, KCP under a TUN is not.
3. **20-byte fixed carrier header, fixed max payload 1400** — C: constant-size/constant-prefix is trivially
   fingerprintable if anyone looks beyond flow counters.
4. **Sepand TLS/mTLS multi-lane (TCP)** — A: TCP flows are cut after the first KBs on the measured path; uTLS and
   mTLS don't help against a flow-volume rule. Good when the path is merely SNI/fingerprint-filtered, useless on the strict one.
5. **Lease/DRM (Ed25519 signed lease)** — irrelevant to censorship resistance; adds a failure mode (expired lease = outage).
6. Strengths worth keeping: TUN L3 design, lane classification, egress ACL (`Policy.Permits`), sane MTU choices.

## What is added here (and why)
| Addition | Idea from | Status |
|---|---|---|
| Valid-DNS facade: every datagram strictly decodes as DNS (1 question, echo of query id/name, EDNS0 option), UDP/53 | Golden-GRE | implemented, tested (strict decode, id echo, rejects random bytes) |
| Auto fallback across facades (udp→dns) with ~9 s silence detection | khaymali autopilot | implemented, tested in-process and in netns |
| Noise_IK (server silent to unauthenticated probes), explicit-nonce AEAD, replay window, timestamped hello | khaymali / Noise | implemented, tested |
| Random padding per frame | — | implemented (`-pad`) |
| TLS lane with Chrome hello, pin, HMAC cookie, nginx decoy | Sepand | implemented, tested (pin mismatch, probe gets decoy) |

## Netns filter simulator results (B, loopback-class numbers, not Iran)
| scenario | result |
|---|---|
| raw UDP facade, port 5353 | handshake + first pings pass, then flow cut by the "UDP >6 pkts" rule; iperf3 fails |
| DNS facade, port 53 (structural check: QDCOUNT=1, opcode 0) | passes; iperf3 ≈ 750 Mbit/s over the veth/TUN path |
| auto (udp then dns) | udp session dies, client falls back to dns in ~10 s, traffic resumes |
Throughput numbers say only that the user-space implementation is not the bottleneck; they say nothing about Iranian links.

## Known weaknesses / not done (be honest)
- **ICMP facade not implemented** (Golden-GRE has it; needs `icmp_echo_ignore_all` + raw sockets). Tier A says ICMP echo passes, so it is the best next fallback.
- DNS facade payload is high-entropy EDNS0 data on UDP/53 to a non-resolver: a stateful censor that checks "does this IP answer like a resolver / are responses plausible" or entropy of the OPT option will flag it. Real mitigation: front a real recursive resolver, or carry data in plausible TXT/qname encodings at much lower throughput.
- Handshake tag byte and 8-byte plaintext counter are static-ish fields inside the facade payload; obfuscate them (e.g. ChaCha mask) before relying on this.
- No FEC yet (design: RS over 8+2 shards with 5 ms flush; Golden-GRE's data shows FEC pays ~13 % CPU). No multi-lane scheduler, no key rotation, one peer only, IPv4/6 TUN but no ACL.
- weblane is one TCP stream: on the strict path of tier A it will be cut; use it only where UDP is blocked outright.
- Nothing here was tested against real Iranian infrastructure; the author of tier A's data tested one path.
