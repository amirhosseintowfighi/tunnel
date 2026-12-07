# FastLane

FastLane is a multi-tunnel manager. One exit server (outside Iran) offers several tunnels
("carriers"). The entry server (in Iran):

* keeps **all of them up at once** (hot standby);
* **speed-tests every carrier every minute** and moves traffic to the fastest one;
* **fails over within seconds** when the active tunnel is cut;
* is managed from a **web panel**.

One entry can use several exits (locations) and send different user subnets through different exits.

```
curl -fsSL https://github.com/amirhosseintowfighi/tunnel/releases/latest/download/install.sh | sudo sh
sudo fastlane                                # interactive wizard (exit or entry)
```
Building from source: `go build -o fastlane ./cmd/fastlane` (Go version from `go.mod`, Linux, run as root).

## Tunnels (carriers)
| # | name | what it is | wire |
|---|---|---|---|
| 1 | `fastlane` | **UDP + DTLS + KCP + FEC + TUN**: DTLS 1.2 with a pinned cert, KCP with Reed-Solomon FEC 10/3 | raw UDP (5353) |
| 2 | `fastlane-dns` | same stack | every datagram is a valid DNS message, UDP/53 |
| 3 | `fastlane-icmp` | same stack | ICMP echo |
| 4 | `sayeh` | **WireGuard + junk/obfs** (userspace wireguard-go). Random junk packets before the handshake, random padding on handshake messages, and randomised message-type bytes, so WireGuard's fixed signatures are gone | raw UDP (51820) |
| 5 | `sayeh-dns` | same, inside DNS messages | UDP/53 |
| 6 | `noise-dns` | Noise_IK + AEAD frames | UDP/53 |
| 7 | `noise-icmp` | Noise_IK | ICMP echo |
| 8 | `web-tls` | TLS 1.3 with a Chrome uTLS hello, pinned cert, HMAC cookie; unauthenticated visitors get an nginx decoy page | TCP/443 |
| 9 | `lightway` | **Lightway + wolfSSL** (ExpressVPN's open-source protocol, external binary) | UDP (27690) |
| 10 | `khaymali` | external `khaymali` binary in TUN mode | per khaymali |
| 11 | `golden-gre` | external Golden-GRE (GRE over FOU with DNS/ICMP shaping) | ICMP/UDP |
| 12 | `vxlan` | kernel VXLAN (no encryption, for clean paths / inside another tunnel) | UDP 4789 |
| 13 | `gre` | kernel GRE (no encryption) | IP proto 47 |

All UDP/53 carriers share one socket on the exit; the first byte of each datagram decides which
carrier gets it. Carriers 11-13 need the entry's public IP during exit setup.

**External binaries.** `lightway-client`/`lightway-server`, `khaymali` and the `golden-gre` scripts are
not bundled. Put them in `PATH` or in `/usr/local/lib/fastlane/bin/`. The wizard marks carriers whose
binary is missing with `[needs binary]`. Lightway is built from
<https://github.com/expressvpn/lightway> (`cargo build --release`).

## Workflow
1. **Exit (foreign VPS):** `sudo fastlane` → *Exit server*. Pick carriers and an exit number (tunnel IPs
   become `10.77.<number>.x`). The wizard prints an **invite** `FL1:...`, which contains keys: send it privately.
   Invites contain only addresses, keys and parameters, never commands.
2. **Tester inside Iran (optional):** `sudo fastlane probe --invite 'FL1:...' --isp "MCI Tehran"`.
   It shows which carriers work and how fast, and writes `fastlane-report.json` (no keys in it).
3. **Entry (Iran server):** `sudo fastlane` → *Entry*. Paste the invite and choose which source subnets use this
   exit. Run it again with another invite to add more exits. The wizard also enables the web panel and prints the
   URL, user and password.
4. `fastlane status` prints the same information as the panel. Config is in `/etc/fastlane/config.json`.

Commands: `setup` (default) · `run` · `probe` · `status` · `invite NAME` · `service` · `panel-passwd`.

## Switching between tunnels
* Every `check_every` (10 s), each carrier is probed with a TCP connect inside the tunnel. Two failures
  mark it down and traffic moves to the best other carrier at once. Dead carriers are restarted with backoff.
* Every `speed_every` (default **1 m**), the carriers are speed-tested one at a time; each test downloads at most
  `speed_bytes` (2 MB). The fastest carrier becomes active if it beats the current one by `hysteresis`
  (1.2×), so traffic doesn't flap between two equal tunnels.
* `strategy: ordered` uses the first working carrier in the list instead of the fastest.
* From the panel you can pin a carrier ("Use"), test one now, or go back to automatic.

**Cost:** a full speed round is up to 2 MB per carrier. With 8 carriers every minute that is about
23 GB/day per exit. The panel's settings page shows the estimate. Raise `speed_every` or lower
`speed_bytes` if traffic is metered.

## Web panel (entry)
HTTPS on `0.0.0.0:8443` by default, with a self-signed certificate (your browser will warn once).
The password is stored as a bcrypt hash; reset it with `sudo fastlane panel-passwd`. Requests that change
anything need a session cookie and a custom header, which blocks CSRF. Five failed logins lock login for 10 minutes.

The panel shows each exit with all its carriers (state, RTT, loss, speed, restarts) and recent events and logs.
From it you can add an exit by invite, remove an exit, change routing, and change the check and speed intervals.
To expose it only to yourself, set `listen` to `127.0.0.1:8443` and use an SSH tunnel.

## What was tested (and what was not)
* `go vet`, `go test ./...`, plus root-only netns tests:
  * `test/e2e_fastlane.sh`: drives the wizard, then checks the panel login/API, failover, pin/unpin, and user traffic.
  * `test/e2e_all.sh`: brings up every carrier and measures it.
  * `test/e2e_multi.sh`: two exits routing two subnets.
* With an nftables filter that models third-party Iran measurements:
  * these die: raw UDP after about 6 packets, TCP after about 4 KB;
  * these get through: valid DNS on :53 and ICMP;
  * so the DNS and ICMP carriers keep working;
  * blocking :53 moves traffic to `noise-icmp` in about 18 s.

  This is a model of the filter, not the real DPI.
* Without the filter, all eleven testable carriers came up. Throughput over veth (Mbit/s):

  | carrier | Mbit/s |
  |---|---|
  | lightway | 1114 |
  | web-tls | 890 |
  | sayeh | 456 |
  | sayeh-dns | 256 |
  | fastlane | 219 |
  | noise-dns | 182 |
  | khaymali | 167 |
  | noise-icmp | 113 |
  | fastlane-dns | 102 |
  | fastlane-icmp | 69 |

  These numbers only show that the CPU is not the limit; they say nothing about Iranian links.
* **Not tested:**
  * `golden-gre` and `gre`: the test kernel has no GRE/FOU modules;
  * anything on a real Iranian network. Use `fastlane probe` from inside Iran.

## Known limits
* One client per exit at a time. After adding an invite on the exit, run `systemctl reload fastlane`.
* DNS and ICMP carriers send high-entropy data to hosts that are not real resolvers. A censor that checks
  for that can still flag them.
* `vxlan` and `gre` are not encrypted.
* The entry masquerades traffic that leaves through `fl*` devices. Routing all of the host's own traffic is
  deliberately not offered, because of the risk of locking yourself out.
