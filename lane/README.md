# FastLane

Multi-carrier tunnel manager. One exit server offers several transports ("carriers"); the entry
measures all of them, uses the best, **fails over by itself** when one is blocked, and re-tests
everything every few hours. One entry can talk to **several exits** (locations) and route different
user subnets through different exits.

```
go build -o fastlane ./cmd/fastlane          # needs Go 1.24+, Linux, root to run
sudo ./fastlane                              # interactive wizard
```

## Carriers
| name | stack | wire |
|---|---|---|
| `noise-dns` | Noise_IK + AEAD frames | every datagram is a valid DNS message (EDNS0 option), UDP/53 |
| `rakhsh-dns` | **UDP + DTLS + KCP + FEC + TUN** (Rakhsh stack) | same DNS shaping, shares UDP/53 with noise-dns |
| `noise-icmp` / `rakhsh-icmp` | same stacks | ICMP echo request/reply (exit sets `icmp_echo_ignore_all=1`) |
| `rakhsh-udp` / `noise-udp` | same stacks | raw UDP |
| `web-tls` | TLS 1.3, Chrome uTLS hello, pinned cert, HMAC cookie, nginx decoy page | TCP/443 |
| `custom` | any external L3 tunnel you start by command (Golden-GRE, WireGuard, ...) | yours |

Health checks use a TCP probe *inside* the tunnel (not ping), because ICMP carriers need the exit
kernel to ignore echo requests.

## Workflow
1. **Exit (foreign VPS):** `sudo ./fastlane` -> *Exit server*. Pick carriers, give the exit a number
   (tunnel IPs are `10.77.<number>.x`). It prints an **invite** `FL1:...` (contains keys: send securely).
2. **Tester inside Iran (optional but recommended):**
   `sudo ./fastlane probe --invite 'FL1:...' --isp "MCI Tehran"` ->
   prints which carriers work and their latency/throughput, writes `fastlane-report.json`
   (measurements only, no keys). Ask them to send that file back. Use a separate exit instance/invite for
   testing; one client at a time per exit.
3. **Entry (Iran server):** `sudo ./fastlane` -> *Entry*, paste the invite, choose which source subnets
   (e.g. WireGuard users) use this exit. Run it again with another invite to add more exits/locations.
4. `fastlane status` shows the active carrier, speeds and switch count. Config: `/etc/fastlane/config.json`.

Commands: `setup` (default) · `run` · `probe` · `status` · `invite NAME` · `service`.

## How failover works
* every `check_every` (10 s) the active carrier is probed; 3 failures -> others are brought up **in parallel**,
  rated one by one, the best working one becomes active and the policy routes move to it;
* every `reeval_every` (3 h) all carriers are re-measured; a challenger only wins if it scores
  `hysteresis` (1.3x) better, to avoid flapping. `strategy: ordered` instead takes the first working
  carrier in the invite's order.

## What is verified (and what is not)
* `go test ./...` and `test/e2e_fastlane.sh`, `test/e2e_multi.sh` (need root; netns + nftables).
* The E2E drives the real wizard (scripted answers), the tester probe, the supervisor and a failover
  through an nftables *filter simulator* that encodes third-party measurements of Iranian paths
  (UDP cut after ~6 packets, TCP after ~4 KB, valid DNS on :53 and ICMP pass). Result: dns/icmp
  carriers work, raw-UDP/TLS carriers die, blocking :53 makes the entry switch to ICMP in ~35 s,
  and two exits route two subnets to two different locations.
* **Not verified:** anything on real Iranian networks. Throughput numbers are veth/loopback and only
  show that user space is not the bottleneck. Real DPI may behave differently; that is what the tester run is for.

## Known limits
* One client per exit at a time; adding an invite needs `systemctl reload fastlane`.
* DNS/ICMP carriers carry high-entropy data to hosts that are not real resolvers/pingable peers;
  a censor that checks that can still flag them.
* `custom` carriers must create a layer-3 device and offer a pingable/TCP-probeable peer IP.
  khaymali is SOCKS/port-forward based, so it needs a tun2socks adapter to be used this way;
  Golden-GRE needs its own GRE/FOU setup commands.
* Entry masquerades traffic leaving through `fl*` devices; `route_all` for the host itself is deliberately not offered (lock-out risk).
