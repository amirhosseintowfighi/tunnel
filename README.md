# FastLane

**English** · [فارسی](README.fa.md)

FastLane is a multi-tunnel manager for two Linux servers, one inside Iran and one outside it.

* The foreign server (**exit**) offers up to 21 different tunnel types at the same time.
* The server in Iran (**entry**) keeps all of them up at once and sends your traffic through the best one.
* When a tunnel is cut, traffic moves to the next working one within seconds.
* Every minute it checks which tunnel is fastest and switches to it, within a daily test-traffic budget.
* Everything can be managed from a web panel on the Iran server: live traffic map, port forwarding with sellable plans (traffic, time, speed, users), long-term statistics, speed tests, Telegram/webhook notifications and an API.

```
   users (WireGuard / OpenVPN / ...)                                   internet
              │                                                           ▲
              ▼                                                           │
   ┌────────────────────┐   fastlane / sayeh / noise-dns / lightway / ... ┌────────────────────┐
   │  ENTRY  (Iran)     │ ═══════════ 21 tunnel types, all kept up ═════► │  EXIT  (abroad)    │
   │  fastlane + panel  │      traffic goes through the best one          │  fastlane          │
   └────────────────────┘                                                 └────────────────────┘
```

> **Status:** everything was tested in a lab, using network namespaces and an nftables model of the Iranian
> filter. Nothing has been tested yet on a real Iranian network. Use `fastlane probe` from inside Iran
> to see what really works (see [Testing from Iran](#4-testing-from-inside-iran-optional)).

---

## Contents
1. [Quick start](#1-quick-start)
2. [Requirements](#2-requirements)
3. [Installation](#3-installation)
4. [Testing from inside Iran](#4-testing-from-inside-iran-optional)
5. [Setting up the exit (foreign server)](#5-setting-up-the-exit-foreign-server)
6. [Setting up the entry (Iran server)](#6-setting-up-the-entry-iran-server)
7. [Sending your users through the tunnel](#7-sending-your-users-through-the-tunnel)
8. [The tunnels](#8-the-tunnels)
9. [Automatic switching and speed tests](#9-automatic-switching-and-speed-tests)
10. [Web panel](#10-web-panel)
11. [Command reference](#11-command-reference)
12. [Configuration file](#12-configuration-file)
13. [Day-to-day management](#13-day-to-day-management) · [Uninstall](#uninstall)
14. [Troubleshooting](#14-troubleshooting)
15. [Security notes](#15-security-notes)
16. [What was tested, and limits](#16-what-was-tested-and-limits)
17. [Building from source](#17-building-from-source)
18. [Licenses and third-party software](#18-licenses-and-third-party-software)

---

## 1. Quick start

On **both** servers, as root:
```bash
curl -fsSLO https://github.com/amirhosseintowfighi/tunnel/releases/latest/download/install.sh
sudo sh install.sh
```

**Foreign server (exit):**
```bash
sudo fastlane          # choose "Exit server", accept the defaults
```
At the end it prints an **invite**, a long string that starts with `FL2:`. Copy it.

**Iran server (entry):**
```bash
sudo fastlane          # choose "Entry", paste the invite
```
At the end it prints the **web panel address, user and password**. Open
`https://<Iran-server-IP>:2244` in a browser.

Check it any time with:
```bash
fastlane status
```

To remove FastLane from a server later: `sudo fastlane uninstall` (see [Uninstall](#uninstall)).

---

## 2. Requirements

| | |
|---|---|
| OS | Linux with systemd (Ubuntu 20.04+, Debian 11+ and similar), **amd64 or arm64** |
| Access | root |
| Tools | `ip` (iproute2) and `nft` (nftables). Both are on any modern distribution. If needed: `apt install iproute2 nftables` |
| Kernel | TUN device (always available). Only for `golden-gre` / `gre`: the `ip_gre` and `fou` modules, which normal VPS kernels have |
| Network (exit) | a public IPv4 address, and the tunnel ports open (see [ports](#firewall-ports-on-the-exit)) |
| Network (entry) | the panel port open to you (2244/TCP by default) |

Everything else is bundled: Lightway, khaymali and Golden-GRE come inside the release package.

---

## 3. Installation

### Latest version
```bash
curl -fsSLO https://github.com/amirhosseintowfighi/tunnel/releases/latest/download/install.sh
sudo sh install.sh
```
The installer:
* detects amd64 or arm64;
* downloads the matching package and **verifies its SHA-256 checksum**, and, from v1.3.0 on, its signature;
* installs:
  * `/usr/local/bin/fastlane`;
  * the bundled tunnel programs, in `/usr/local/lib/fastlane/bin/`;
  * their licenses, in `/usr/local/share/doc/fastlane/LICENSES/`.

### A specific version
```bash
curl -fsSLO https://github.com/amirhosseintowfighi/tunnel/releases/latest/download/install.sh
sudo FASTLANE_VERSION=v1.0.4 sh install.sh
```

### Without GitHub
Download these from the [Releases page](https://github.com/amirhosseintowfighi/tunnel/releases) on any machine:
`install.sh`, `fastlane-<version>-linux-<arch>.tar.gz`, `SHA256SUMS`, and `SHA256SUMS.sig` if the release has one.
Copy them into one directory on the server (with `scp`), then:
```bash
sudo sh install.sh ./fastlane-*-linux-amd64.tar.gz
```
The same checks are made. A FastLane that is installed already (after v1.2.0) can do it too, and rolls back if needed:
`sudo fastlane update -file fastlane-vX.Y.Z-linux-amd64.tar.gz`. `xray`, `frp` and `backhaul` are separate downloads:
`fastlane addon list` shows the addresses, `sudo fastlane addon install FILE` installs a copied file.

---

## 4. Testing from inside Iran (optional)

Before you set up the real entry, someone inside Iran can test which tunnels work on their ISP.
It doesn't install a service or change routing for good:
```bash
sudo fastlane probe --invite 'FL2:...' --isp "MCI Tehran"
```
It brings up every tunnel in the invite and measures latency, loss and download/upload speed. It prints
✔ (good), ! (weak) or ✘ for each tunnel, also when a tunnel connects but almost no traffic gets through, and writes `fastlane-report.json`. The report holds only measurements, no keys;
ask the tester to send it back.

Use a **separate invite** for the tester (`fastlane invite tester` on the exit), and make sure nothing else
is using that invite at the same moment. Each invite can only be used by one machine at a time.
You can also start the tester from the wizard: `sudo fastlane` → *Tester*.

---

## 5. Setting up the exit (foreign server)

```bash
sudo fastlane
```
Choose **Exit server**. The wizard asks:

| Question | What to enter |
|---|---|
| Public IPv4 or hostname | Detected automatically; press Enter |
| Exit number (1-99) | `1` for the first exit. **Every exit used by the same entry needs a different number.** Tunnel addresses become `10.77.<number>.x` |
| Carriers | Which tunnels to offer (numbers, comma separated). The recommended set is preselected. More tunnels means more options when one gets blocked. See [the tunnels](#8-the-tunnels) |
| Port for each tunnel | Press Enter for the default, or pick another port |
| SNI (for `web-tls` and `web-wss`) | The site name shown to scanners, e.g. a real-looking domain |
| Path and Host (for `web-wss`) | Press Enter: a random path, and the same name as the SNI |
| NAT | **Yes**. Lets tunnel users reach the internet through this server |
| Outgoing interface | Detected automatically (e.g. `eth0`) |
| Name of the first client | e.g. `iran1` |
| Public IPv4 of the entry | Asked only if you chose a tunnel that needs it, such as `golden-gre`, `vxlan`, `gre` or `link-gre` |
| Install the service | **Yes**. FastLane then starts now and after every reboot |

At the end you get:
1. **The list of ports to open** in your firewall or your provider's panel.
2. **The invite** `FL2:...`. It contains the keys for this client: send it over a private channel.
   It's a single long line. If a messenger wraps it, that's fine: line breaks and spaces are removed when
   you paste. You can also save it to a file and give the wizard the file's path.
   An invite only holds addresses, keys and settings; it can never make the other server run a command.

> If you enable any ICMP tunnel (`fastlane-icmp`, `noise-icmp`, `golden-gre`), this server's **public address
> stops answering ping** while FastLane runs. That's expected: the ICMP tunnels need it.
> Pings that come **through the tunnels** are still answered (from v1.0.4), so the exit's tunnel addresses
> (`10.77.<exit-number>.x`) can be pinged from the entry. When FastLane stops, the server answers ping again.

### Firewall ports on the exit
| Tunnel | Open |
|---|---|
| `fastlane` | UDP, a random port between 20000 and 60000 picked by the wizard (5353 in setups made before v1.0.3) |
| `fastlane-dns`, `sayeh-dns`, `noise-dns` | UDP 53 (they share it) |
| `sayeh` | UDP 51820 |
| `web-tls` | TCP 443 |
| `web-wss` | TCP 8443 |
| `lightway` | UDP 27690 |
| `khaymali` | TCP 4443 |
| `vxlan` | UDP 4789 |
| `gre`, `link-gre` | IP protocol 47 |
| `link-wss` | TCP 8443, or the next free web port |
| `ipsec-udp` | UDP, a random port picked by the wizard |
| `ipsec-esp` | the same, and IP protocol 50 |
| `ipsec-fou` | that UDP port and the one after it |
| `ipsec-moi` | that UDP port, and IP protocol 137 |
| `fastlane-icmp`, `noise-icmp`, `golden-gre` | ICMP echo |

These are the defaults; the wizard prints your actual list. With `ufw`, for example:
`ufw allow 53/udp && ufw allow <fastlane-port>/udp && ufw allow 443/tcp ...`

Make sure nothing else on the exit uses UDP 53 (e.g. `systemd-resolved` bound to `0.0.0.0:53`).

### Choosing ports for speed
* **fastlane:** keep the random high port. UDP 5353 is the mDNS port, which many providers rate-limit
  because it is abused for DDoS reflection.
* **web-tls:** use TCP 443, and as SNI a domain you own whose DNS points to the exit. A well-known
  domain on an IP that doesn't belong to it is easy for a filter to spot, and such connections are often throttled.

---

## 6. Setting up the entry (Iran server)

```bash
sudo fastlane
```
Choose **Entry**. The wizard asks:

| Question | What to enter |
|---|---|
| Invite | Paste the `FL2:...` string from the exit |
| Local name for this exit | A short name such as `de`, `nl` or `us` |
| Which traffic should use this exit | See [Sending your users through the tunnel](#7-sending-your-users-through-the-tunnel) |
| Strategy | `fastest` (recommended) or `ordered` (always the first working tunnel in the list) |
| Speed-test automatically | **Yes** = use the fastest tunnel; No = use the one with the lowest latency |
| Speed-test every | `1m` |
| Max speed-test traffic per day | `10` GB (shared by all exits) |
| Web panel | **Yes**, address `0.0.0.0:2244` |
| Measure all carriers now | Yes: you see which tunnels work before anything is saved |
| Install the service | **Yes** |

Write down the panel address, user (`admin`) and **password** printed at the end. The password is shown only once.
If you lose it, run `sudo fastlane panel-passwd`.

**More exits (locations):** add them from the web panel (*Exits & routing → Add exit*); this takes effect
right away. You can also run `sudo fastlane` → *Entry* again with the new invite, then run
`systemctl restart fastlane`. Each exit must have a different exit number.

---

## 7. Sending your users through the tunnel

FastLane carries IP traffic between the two servers. You choose **which traffic** goes through each exit:

1. **From certain source subnets (most common).** For example, all users of a WireGuard/OpenVPN/L2TP server
   running on the entry, whose clients get addresses in `10.8.0.0/24`. Enter `10.8.0.0/24`. Their traffic leaves
   Iran through the exit. The server's own traffic, including your SSH, is not touched.
2. **To certain destinations.** Only traffic to the CIDRs you list goes through the exit.
3. **Nothing automatic.** You do your own routing. The tunnel's interface name (`fl…`) is shown in `fastlane status`.

How it works:
* FastLane installs policy routing (one routing table per exit, `100 + exit number`).
* It always points that table at the tunnel that is active right now.
* It masquerades traffic that leaves through `fl*` interfaces.
* On the exit, traffic from the tunnel is NATed to the internet.

**Several exits:** give each one a different source subnet. For example, `10.8.0.0/24` leaves through `de` and
`10.8.1.0/24` through `nl`. You can change the routing later in the panel.

FastLane deliberately does not offer "route everything from this server", because a mistake there would lock
you out of SSH.

---

## 8. The tunnels

| # | Name | What it is | On the wire |
|---|---|---|---|
| 1 | `fastlane` | **UDP + DTLS + FEC + TUN**: DTLS 1.2 with a pinned certificate; Reed-Solomon parity that follows the measured loss rebuilds lost packets without resending (KCP only towards servers older than v1.1.1) | raw UDP |
| 2 | `fastlane-dns` | same stack | every packet is a valid DNS message on UDP/53 |
| 3 | `fastlane-icmp` | same stack | ICMP echo (ping) |
| 4 | `sayeh` | **WireGuard + junk/obfuscation**: junk packets before the handshake, random padding, random message-type bytes, so WireGuard's fixed fingerprint is gone | raw UDP |
| 5 | `sayeh-dns` | same, inside DNS messages | UDP/53 |
| 6 | `noise-dns` | Noise IK encryption, lightweight | UDP/53 |
| 7 | `noise-icmp` | Noise IK | ICMP echo |
| 8 | `web-tls` | TLS 1.3 that looks like Chrome, pinned certificate. Anyone else who connects sees an ordinary nginx page | TCP/443 |
| 9 | `lightway` | **Lightway + wolfSSL**, ExpressVPN's open-source protocol | UDP |
| 10 | `khaymali` | khaymali in TUN mode | TCP |
| 11 | `golden-gre` | Golden-GRE: GRE over FOU, shaped as ICMP | ICMP |
| 12 | `vxlan` | kernel VXLAN, **not encrypted** | UDP 4789 |
| 13 | `gre` | kernel GRE, **not encrypted** | IP proto 47 |
| 14 | `fastlane-raw` | the FastLane stack carried **inside raw TCP segments** with no kernel socket, so a filter that keys on handshakes or connection tracking has nothing to match (raket-style) | raw TCP |
| 15 | `fastlane-spoof` | the FastLane stack inside **forged-source UDP**: each server stamps a different source address, so a source-IP whitelist firewall sees two unrelated one-way flows (mutual IP spoofing). Find addresses the path passes with `fastlane spoof-scan` | spoofed UDP |
| 16 | `ssh` | a **pool of SSH connections** (OpenSSH banner, pinned host key); the tunnel's packets are spread across the pool | TCP (SSH) |
| 17 | `6to4` | GRE over a private IPv6 carried in **IP protocol 41** — for paths that drop 47 but pass 41 | IP proto 41 |
| 18 | `4in6` | GRE between the two servers' **public IPv6** addresses — when the IPv4 path is blocked | IP proto 47 over IPv6 |
| 19 | `xray` | the FastLane stack tunnelled over **Xray VLESS + Reality**, so the link looks like an ordinary HTTPS visit to a borrowed SNI; Xray-core is fetched on demand and checked against a pinned SHA-256 | TCP 443 |
| 20 | `frp` | the FastLane stack over one TCP stream carried by **frp** (fast reverse proxy), fetched on demand | TCP |
| 21 | `backhaul` | the FastLane stack over **Backhaul**, a reverse tunnel tuned for Iran-abroad links, fetched on demand | TCP |
| 22 | `ipsec-udp` | **IPsec in the kernel**: ESP with AES-256-GCM inside UDP. The kernel encrypts, FastLane only changes the keys | raw UDP |
| 23 | `ipsec-esp` | same, without UDP around it: the least overhead | IP proto 50 |
| 24 | `ipsec-fou` | same, inside GRE over UDP (FOU) | raw UDP |
| 25 | `ipsec-moi` | same, inside MPLS over IP, for paths that pass only unusual protocols | IP proto 137 |
| 26 | `web-wss` | **WebSocket in TLS 1.3** that looks like Chrome, pinned certificate, for paths where IP protocols 47 and 41 are closed but a web port is open. Anyone else who connects sees an ordinary nginx. It carries packets like the other TUN carriers and is [no replacement for kernel GRE](docs/en/phase6.md#h7-what-was-built) | TCP 8443 |
| 27–30 | `link-gre`, `link-6to4`, `link-4in6`, `link-wss` | not tunnels for users but [paths for `frp`, `backhaul` and `xray`](docs/en/phase6.md#h19-what-was-built), with an automatic way back to the public address | IP proto 47, 41, 47 over IPv6, TCP 8443 |

Carriers 14–16 need the entry's public IPv4 (the exit addresses its return packets to it); the wizard asks.
`fastlane-spoof` only works where the servers' provider lets them send packets with a forged source address, and
`6to4` / `4in6` need the `sit` / `ip6gre` kernel modules and (for `4in6`) a public IPv6 on both servers.
The `ipsec-*` carriers need the kernel modules `esp4` and `xfrm_interface`, plus `fou` and `ip_gre` for `ipsec-fou`, or
`mpls_router`, `mpls_iptunnel` and `ipip` for `ipsec-moi`. Setup says what is missing. They do not hide that they are IPsec,
so a strict filter can recognise them. Behind a NAT use `ipsec-udp`. Details: [docs/en/carriers.md](docs/en/carriers.md#ipsec).
`xray`, `frp` and `backhaul` run an external program per carrier. Inside `frp` and `backhaul` FastLane encrypts with its
own keys (Noise), so the external program is transport only. That holds for carriers made after v1.2.0; older ones
relied on the program alone, and **`backhaul` was not encrypted at all**. Turn it on for them with `fastlane carriers seal`
([migration](docs/en/migration.md)). `xray` relies on its own VLESS + Reality encryption. All three
can [travel in other ways](docs/en/phase6.md#h6-what-was-built), such as WebSocket in TLS, gRPC, KCP or QUIC. The binaries
are downloaded once into `/usr/local/lib/fastlane/bin`, each verified against a pinned SHA-256, and never bundled.
With these three the **exit can connect to the entry** instead (next version), for when only that way is open; setup and the panel
ask who connects. The entry then needs a public IPv4 and one open TCP port. Details: [docs/en/phase6.md](docs/en/phase6.md).
For `xray`, pick a disguise site (Reality SNI) that is reachable from Iran, supports TLS 1.3 + HTTP/2 and is
unrelated to you — find one with `fastlane sni-scan`.

**Which ones to pick for Iran?** Offer several. The entry keeps them all up and uses whichever works.
* Public measurements of Iranian networks suggest that plain UDP and TLS often get cut after a short time,
  while valid DNS on port 53 and ICMP usually get through.
* That is why the **DNS** (`fastlane-dns`, `sayeh-dns`, `noise-dns`) and **ICMP** (`noise-icmp`, `fastlane-icmp`)
  tunnels are in the default set.
* The plain UDP/TCP tunnels are often faster where they aren't blocked.
* What really works depends on the ISP and changes over time. Test with `fastlane probe`.

**Carriers that need your approval.** `vxlan`, `gre`, `6to4` and `4in6` carry no encryption: use them only when the traffic
inside is encrypted already. `fastlane-raw` and `fastlane-spoof` can break the terms (AUP) of your provider; spoofing is
forbidden almost everywhere. They stay off until you accept the warning in setup, in the panel, or with
`sudo fastlane carriers approve NAME`, on **each** of the two servers. More: [docs/en/carriers.md](docs/en/carriers.md).

---

## 9. Automatic switching and speed tests

**Failover (always on):**
* Every 10 seconds each tunnel is probed with a small TCP connection inside it.
* After two failures the tunnel counts as down, and traffic moves at once to the best working one.
* A tunnel that breaks three times in 10 minutes while in use is set aside until it has been stable for 10 minutes; it is used only if nothing else works.
* Dead tunnels are restarted in the background with increasing delays.
* Because every tunnel is kept up at all times, a switch only changes the route, so it takes about a second.
* This costs only a few MB per day.

**Speed tests (on by default):**
* At startup and every 6 hours, each tunnel gets a **large test**: a download of at most 32 MB in 3 seconds, over
  4 parallel streams. The start is left out of the result, because TCP needs a while to reach full speed on a long path.
* In between, the active tunnel and some of the others, taken in turn, get a **small test** of at most 2 MB. It only
  checks that the tunnel hasn't become much slower; if it has, a new large test follows within minutes.
* **Speed-test all** in the panel runs the large test at once.
* A different tunnel becomes active only if it is at least **1.2× faster**, so traffic doesn't bounce
  between two equally good tunnels.

**Daily budget, 10 GB per day by default, shared by all exits:**
* Each round tests only as many tunnels as the budget allows. If even two don't fit, the interval is stretched.
* At most half of it goes to the large tests; with many tunnels they get smaller.
* Every test is counted, with 30% added for tunnel overhead.
* When the last 24 hours reach the budget, tests pause until it frees up.
* The counter survives restarts.
* With the defaults and one exit, small tests of the active tunnel plus one other run about every 1.5 minutes.

**Turning speed tests off:**
* Use the **Speed test: ON/OFF** button at the top of the panel, the Settings page, or the wizard.
* With tests off there is no test traffic at all. The tunnel with the lowest latency is used, and failover keeps working.

**Pinning:**
* In the panel, **Use** on a tunnel forces it. The tunnel is measured first and watched for 8 seconds; if it does not work, the traffic stays or goes back.
* If a pinned tunnel dies, traffic still fails over, and comes back to it when it recovers.
* **Back to automatic** removes the pin.

**Network tuning (both servers):**
* At startup FastLane raises the kernel's network limits for long, lossy links. It only ever raises values, never lowers them:
  * TCP buffers up to 64 MB per connection (less on servers with little memory), and 8 MB buffers on every tunnel socket;
  * more memory for all TCP connections together (`tcp_mem`), up to a quarter of the RAM;
  * a larger packet backlog;
  * TCP MTU probing;
  * BBR congestion control with the `fq` qdisc, when the kernel has it.
* The log shows what was changed (`network tuning for long, lossy links: ...`).
* To turn it off, add `"no_tune": true` at the top level of `/etc/fastlane/config.json` and restart.

---

## 10. Web panel

Address: `https://<Iran-server-IP>:2244`. The certificate is self-signed, so your browser warns once; accept it.
If you open `http://` by mistake, you are redirected to `https://` (from v1.0.3).

From v1.1.0 the panel is new: Persian and English, dark and light, and it works on a phone (tab bar at the bottom).

* **Overview:**
  * a live map of where traffic goes: each exit is a line in its own colour, thicker when it carries more,
    dashed when it is down; click a line to open that exit;
  * CPU (and the busiest core), memory, tunnel ping, network card speed, today's and this month's traffic;
  * tunnel traffic over the last hour, server details (uptime, BBR, kernel), recent events.
* **Exits:** one card per exit with download/upload, today's traffic, the active tunnel and every standby tunnel.
  * **Test**, **Restart**, **Turn off/on** an exit without deleting it;
  * details drawer: every tunnel with ping, loss and speed, **Use** (pin) / **Back to automatic**;
  * **speed cap** (Mbit/s) and **monthly traffic limit** per exit; when the limit is reached the exit stops until next month;
  * a name for each exit (for example "Germany · Hetzner"), routing (source/destination subnets), add and remove;
  * **Test first** when adding: measures every tunnel of the invite, saves nothing;
  * **Replace invite**: new keys, address and tunnels for the same exit; ports, routes and limits stay. If no new tunnel connects, the old invite comes back.
  * **Tunnels** (next version): add, replace, turn off or remove the tunnels of the exit from here, without SSH. Run
    `sudo fastlane manage on` on the exit once. Each change is tried first; if it does not work, the exit goes back by itself.
    With a path test, a history and, if you like, **automatic tunnels** that add the next kind when none works well.
* **Ports (port forwarding):** each port of this server can be sent to one exit server:
  * one port, a range (`2053-2056`) or a list (`8080,8443`); TCP, UDP or both; another port on the exit if needed;
  * **backup exits**: when the chosen exit has no working tunnel, the port moves to the next one, and comes back;
  * **the client's own IP** (next version): the service on the exit sees it, directly or in a PROXY v2 header. Run
    `sudo fastlane real-ip on` on the exit first, then choose it in the form of the port. Websites still see the exit's IP;
    `lightway` cannot do it;
  * **IPv6** (next version): clients connect over IPv4, both, or IPv6 only. The service on the exit has to listen on `::`;
  * **only from these networks**: limit a port to chosen networks;
  * **VPN with L2TP/IPsec, and GRE, ESP or ping** (next version): protocols without ports go to the exit too, only from networks
    that you name and after you accept a warning. ESP does not get through most home routers, so clients need NAT-T (UDP port
    4500). For several clients at once turn on the client's own IP too. Limits: [docs/en/phase6.md](docs/en/phase6.md);
  * download/upload speed, this month's traffic, open connections and the list of client IPs (with their traffic);
  * **plans** to sell a port: customer name, traffic (GB) per period, a new period every N days, end date,
    speed cap, maximum connections, maximum client IPs at once, pause; **Renew** adds days and can start a new period;
  * **profiles**: save a plan under a name ("Monthly 50 GB") and choose it for the next port;
  * when traffic runs out or the date passes, the port closes by itself, and a notification is sent;
  * daily traffic chart and a CSV download for each port;
  * **pools** (from v1.1.0): one port served by several exits at once. Choose how new connections are shared:
    * *failover*: the first healthy exit by priority; *manual failback* keeps traffic on the backup until you move it back;
    * *balance*: shared by weight; *sticky*: one client IP always lands on the same exit;
    * *latency*: the exit with the lowest ping; *least*: the exit with the fewest open connections.

    Each member has a weight, a priority, a connection limit (*full* above it), *standby* (used only when no
    other member can take traffic), *drain* (no new connections; open ones finish) and its own port on the exit.
    With the **service check** on, every member is also tested by connecting to the service through its tunnel
    every 5 seconds (you can change it); 3 failures in a row take it out, 3 successes bring it back. The pool drawer shows each member's state and share.
* **Statistics:** 1 hour, 6 hours, 24 hours, 7, 30 and 90 days, or since the start; for the whole server,
  one exit, or one port. Each point shows the average for its time slice and a light band up to the peak,
  so short spikes are not hidden. Includes traffic, ping, CPU and memory, load, daily traffic, and a per-exit table.
  History is kept in `/var/lib/fastlane` and survives restarts (minute detail for 24 hours, hourly for 90 days, daily for 3 years).
* **Speed test:** choose an exit, a tunnel (or the active one), 5–30 seconds per direction and 1–32 connections;
  a live gauge and chart; the first seconds (TCP warm-up) are left out of the result. **Compare all tunnels** tests each in turn.
* **Diagnose** (a tab on every exit, from v1.1.0): checks the exit end to end for 10 seconds to 5 minutes and says
  what is wrong in plain words:
  * ping stability through the tunnel, with a chart of every sample (lost pings in red);
  * the largest packet that passes the tunnel (Don't Fragment set);
  * the difference between the two servers' clocks (TLS tunnels and two-step codes need them close);
  * each forwarded TCP service on the exit, reached through the tunnel: open, nothing listening, or no answer;
  * the route to the exit's public address.
* **Servers** (from v1.1.0): watch your other FastLane panels from this one. Add each with its address and a
  read-only API token; you see reachability, healthy exits, ports, traffic, CPU and memory, and the version,
  and get an alert when a server stops answering. The certificate seen when a server is added is pinned.
* **Managed over SSH** (on the Servers page, not released yet): add a server abroad with its IP or domain and, once, its
  root password (or a key that you put there yourself). The panel shows the fingerprint of the host key and sends no
  password and no command until you confirm it; the password is not stored. Then: check and prepare, install and update
  FastLane, measure, a status every minute, and **change address**, which first makes sure that it is the same server and
  then points its exits to the new address.
  * The work runs on the server itself and goes on when SSH is cut.
  * The server downloads the release by itself. If it cannot, the panel does and hands it over: from a one-time address
    on the panel's port, or else in pieces over SSH. Whichever way it came, the server checks signature and checksum.
  * This key is root on those servers: keep the panel behind a strong password and two-step sign-in. An invite is still
    made on the server (`sudo fastlane setup`).
* **Managed without SSH** (on the Servers page, next version): the server connects to the panel by itself, also from behind NAT. Make a
  token in the panel and run `sudo fastlane node join` on the server; there you decide what the panel may do. Then: updates of
  several servers one by one, with a way back; restart, repair, log, check, backup and restore; a tunnel between two servers in one step.
  * The panel can only ask for these operations. It cannot run commands, and it holds no password of the server.
  * If the panel is lost, the tunnels go on, and another panel can take its place. Details: [docs/en/phase6.md](docs/en/phase6.md#h8-what-was-built).
* **Commands:** the useful shell commands, ready to copy.
* **Settings:**
  * tunnel selection: speed tests on/off, daily budget, intervals, switch threshold, strategy;
  * account: your password, **two-step sign-in** (any TOTP app; 8 single-use recovery codes), and how long
    an idle session stays signed in;
  * **users**: more accounts, each an *admin* or a *viewer* (viewers see everything but change nothing);
  * **activity**: every sign-in, sign-out and change, with who, when and from where;
  * panel address: port and a **secret path** (for example `https://IP:2244/k3x9…/`), so the panel is not found by scanners;
    and a **domain** for a **Let's Encrypt** certificate (the domain must point to the server and port 80 must be open;
    the self-signed certificate still answers for the IP address);
  * language and theme;
  * **notifications**: **Telegram** (alerts and an interactive bot, see below) and/or a **webhook**: on an exit going down
    or coming back, a tunnel switch, a port closing (traffic or date), and 3 days before a port's end date;
  * **API tokens** with three levels: read only, ports (manage forwards and plans), full;
  * **backup**: download the configuration and **restore** it; **automatic backups** every few hours or days,
    kept on the server (you choose how many) and optionally **sent to Telegram**. Backups are always encrypted with
    your password (AES-256-GCM);
  * system: network tuning (BBR, buffers), **update now** (see [Day-to-day management](#13-day-to-day-management)), service restart,
    and the state of the optional **web terminal** (below).
* **Logs:** the latest log lines.

**DNS failover (optional).** The *DNS* page keeps the names your users connect to on a server that works. Any number of
records, A and AAAA, in several domains and accounts:
* **Where the DNS is:** Cloudflare (an API token with *Zone.DNS\:Edit* for that domain only), ArvanCloud (the API key of a
  machine user that may change that domain only), a signed webhook for a program of your own, or by hand: the panel says where the
  record should point, and you change it.
* **The servers:** list their addresses, the most wanted first. Each is checked every 30 seconds by TCP, HTTP, HTTPS, ping or
  "has a tunnel that works". After 3 failures in a row the record moves to the next healthy server. It stays there when the
  first one recovers, so that users are not cut off twice; you can choose an automatic return. Or put all healthy servers in the
  record at once. If all are down, nothing changes.
* **If the API is blocked from Iran,** the requests go through the tunnel and the exit. The exit sees only encrypted traffic to
  the provider, never the token. The exit has to be up to date.
* **If the tunnels are down too,** the record can be changed by another FastLane server: it gets a signed message and uses its own
  account, only for the addresses you wrote down there. Add this server there under *Servers that may ask*, and put the key and
  address you get into a provider of the kind *webhook* here.

`fastlane dns` shows the records, their servers and the last changes. The wizard can set up the first record. An old `dns` setting
goes on working and shows up on the page. Details: [docs/en/phase6.md](docs/en/phase6.md).

**Web terminal (optional, off by default).** A root shell on the entry, in the browser, for when you would otherwise
reach for SSH. Only root on the server can turn it on, so that someone who gets into the panel does not get the server:
```bash
sudo fastlane terminal on          # for 24 hours; -for 1h, or -for 0 for no end
sudo fastlane terminal off
```
A *Terminal* page then appears for admins. Opening it needs two-step sign-in on your account, your password and a new
code, every time. A session lasts an hour at most, two can be open at once, and each is written to the activity log.

**Telegram bot** (from v1.1.0). In *Settings → Notifications*, give the bot token from @BotFather and turn on
*Interactive bot*. Then press *Make pairing code* (admin or viewer) and send `/pair CODE` to your bot in a private chat;
a code works once, for 15 minutes. Paired accounts can:
* `/status`, `/exits`, `/ports`, `/logs` (or the buttons of `/menu`);
* admins only: run a speed test, restart an exit's tunnels, pause or resume a port, renew a port for 30 days;
* `/api GET /api/overview` or `/api POST /api/forwards/renew {"id":1,"days":30}`: any panel API call; changes ask to confirm;
* `/mute` and `/unmute` alerts for themselves.

Everything the bot does goes through the panel API as that account, so viewers stay read-only and the activity log
records it. **If Telegram is blocked** on the Iran server, choose the route *Automatic* (default) or *Through a tunnel*:
the bot and the alerts then reach `api.telegram.org` through an exit. The exit relays only to `api.telegram.org:443`,
and only for connections that arrive through the tunnel. The exit must run v1.1.0 or later for this.

**Prometheus:** `GET /metrics` with any API token (`Authorization: Bearer fl_…`) gives CPU, memory, load, each exit's
state and rate, each tunnel's ping, and each port's traffic and state.

**API:** every page uses the same JSON API, so you can script it. Create a token in *Settings → API*, then:
```bash
curl -sk -H "Authorization: Bearer fl_..." https://IP:2244/api/overview
curl -sk -H "Authorization: Bearer fl_..." -d '{"exit":"de","ports":"8443","proto":"tcp","plan":{"customer":"ali","quota_gb":100,"reset_days":30}}' https://IP:2244/api/forwards
```
Tokens are stored as hashes; a token can never change the password, tokens, notifications, backup or system settings.
The webhook is a JSON `POST` signed with HMAC-SHA256 in the `X-FastLane-Signature: sha256=…` header; failed deliveries are retried 3 times.

**How ports and limits work:** forwarding uses nftables (`table ip fastlane_fwd`): traffic to the port is sent to the exit's
tunnel address and masqueraded, so replies come back the same way. Speed caps (`table ip fastlane_limits` and per port)
drop what goes over the rate. Both tables are removed when the service stops. Ports 22, 7777 and the panel port cannot be forwarded.

**Security:**
* Passwords are stored as bcrypt hashes; two-step codes are checked with a one-step allowance for clock drift,
  and each recovery code works once.
* Five wrong sign-ins within 10 minutes lock out that address for 15 minutes; each further lock doubles, up to 24 hours.
* A session ends after the idle time you set (60 minutes by default).
* Every request that changes something needs a valid session and a special header, which blocks CSRF.
* Viewer accounts and API tokens cannot reach users, tokens, backups, notifications or system settings.
* Every change is written to the activity log (`/var/lib/fastlane/audit.log`).

Change the password:
```bash
sudo fastlane panel-passwd && sudo systemctl restart fastlane
```
**To keep the panel private:**
1. Set `"listen": "127.0.0.1:2244"` in `/etc/fastlane/config.json` and restart.
2. Reach the panel through SSH: `ssh -L 2244:127.0.0.1:2244 root@<Iran-server>`, then open `https://127.0.0.1:2244`.

---

## 11. Command reference

| Command | Where | What it does |
|---|---|---|
| `fastlane` or `fastlane setup` | both | interactive wizard (exit / entry / tester / uninstall) |
| `fastlane run [-c FILE]` | both | runs the exit server or the entry supervisor; systemd uses this |
| `fastlane status [-json]` | entry | active tunnel, speeds, switches, the state of every tunnel |
| `fastlane doctor [-json]` | both | checks this server and says what is wrong and what to do; changes nothing; exit code 1 if something is broken |
| `fastlane repair [-dry-run] [-only a,b] [-y]` | both | does what the doctor recommends, as far as that needs no decision of yours; asks first |
| `fastlane probe --invite FL2:... [--isp NAME] [--out FILE]` | anywhere | one-time test of every tunnel in an invite |
| `fastlane probe [-c FILE] [-exit NAME]` | entry | the same, for exits already in the config |
| `fastlane carriers` | both | lists the carriers, their risk, and whether they are allowed |
| `fastlane carriers approve NAME` / `revoke NAME` | both | allows or forbids a risky carrier |
| `fastlane carriers way ENGINE LINK [auto\|gre\|public]` | entry | sends `frp`, `backhaul` or `xray` through a link; `off` in place of the link goes straight again |
| `fastlane carriers seal NAME` | both | adds FastLane's encryption to an `frp` or `backhaul` carrier made with v1.2.0 or older |
| `fastlane invite NAME [-c FILE]` | exit | creates another client and prints its invite (reloads the service) |
| `fastlane invite list [-json]` / `show NAME` | exit | the clients; prints an invite again |
| `fastlane invite revoke NAME [-y]` | exit | that client cannot connect any more; secrets it shared with others are replaced |
| `fastlane backup [-o FILE] [-pass-file FILE]` | both | saves the configuration, always encrypted with a password |
| `fastlane restore FILE [-pass-file FILE] [-y]` | both | puts it back; the current one is kept (`restore-config`) |
| `fastlane service [-c FILE]` | both | installs and starts the systemd service `fastlane.service` |
| `fastlane panel-passwd [-c FILE]` | entry | sets a new panel password (or enables the panel) |
| `fastlane update [-version vX.Y.Z] [-y]` | both | installs a release after checking its `SHA256SUMS` (and signature), restarts the service, and puts the old version back if the new one does not stay up |
| `fastlane update -file ARCHIVE` | both | the same from a copied file, with `SHA256SUMS` (and `.sig`) next to it |
| `fastlane update -rollback` | both | puts back the version kept by the last update |
| `fastlane dns [-n 10]` | entry | records of the DNS failover, their servers, the last changes |
| `fastlane terminal on [-for 24h]` / `off` / `status` | entry | allows or forbids the panel's web terminal |
| `fastlane addon list` / `fetch` / `install FILE` | both | the programs of the `xray`, `frp` and `backhaul` tunnels |
| `fastlane restore-config` | both | goes back to the config that setup replaced |
| `fastlane spoof-scan recv` / `send -to IP -ips LIST` | both | find which forged source addresses a path passes, to set up the `fastlane-spoof` carrier (run `recv` on one server, `send` on the other, then swap) |
| `fastlane sni-scan [hosts...] [-f FILE] [-ok]` | both | test hosts for use as the `xray` carrier's Reality disguise SNI (TLS 1.3 + HTTP/2 + a valid public certificate); with no hosts it scans a built-in list of common foreign CDNs |
| `fastlane uninstall [-y] [-keep-config]` | both | removes FastLane from this server (see [Uninstall](#uninstall)) |
| `fastlane version` | both | prints the version |

The default config file is `/etc/fastlane/config.json` (mode 600). Keys and passwords are in two files next
to it: `config.secrets.json` (encrypted) and `config.secrets.key`. Keep the three together.
Logs: `journalctl -u fastlane -f`.

---

## 12. Configuration file

Normally you never edit it by hand: use the wizard or the panel. After a manual edit, run `systemctl restart fastlane`.

**Entry** (`"role": "entry"`), the `client` section:

| Field | Default | Meaning |
|---|---|---|
| `exits` | | the exits (from invites), each with `name`, `host`, `index`, `carriers`, `sources`, `dests` |
| `strategy` | `fastest` | `fastest` or `ordered` |
| `check_every` | `10s` | liveness check interval (minimum 3s) |
| `speed_test` | `true` | automatic speed tests on/off |
| `speed_every` | `1m` | speed-test interval (minimum 30s) |
| `speed_bytes` | `2097152` | maximum bytes per test (256 KB – 100 MB) |
| `speed_budget_gb` | `10` | maximum speed-test traffic per day, all exits together |
| `hysteresis` | `1.2` | a challenger must be this much faster to take over (1–5) |
| `panel.listen` | `0.0.0.0:2244` | panel address |

**Exit** (`"role": "exit"`), the `server` section: `index`, `host`, `carriers` (with keys),
`clients`, `nat`, `out_iface`. Change carriers by running the wizard again.

**Both roles**, at the top level: `"no_tune": true` turns off the network tuning described in
[Automatic switching and speed tests](#9-automatic-switching-and-speed-tests).

---

## 13. Day-to-day management

**Status:**
```bash
fastlane status
journalctl -u fastlane -f
```

**Is everything all right?** On either server:
```bash
sudo fastlane doctor
```

**Another client on an exit** (e.g. a second Iran server, or a tester):
```bash
sudo fastlane invite iran2
```
Take it back:
```bash
sudo fastlane invite revoke iran2
```
Some carriers (`web-tls`, `web-wss`, `golden-gre`, `ipsec-*`, `lightway`, `xray`, `frp`, `backhaul`) share one secret between all clients. Revoking
replaces it, so the other clients need a new invite for these (`fastlane invite show NAME`); their other carriers go on. Put it in with
*Replace invite* in the panel (exit → *Manage*): if it does not work, the old one comes back by itself.

**Backup**, encrypted with a password you choose. Keep the file on another machine:
```bash
sudo fastlane backup -o fastlane.backup
```
```bash
sudo fastlane restore fastlane.backup
```

**Upgrade** both servers. Your configuration is kept. From v1.2.0 or older, read [docs/en/migration.md](docs/en/migration.md) first:
```bash
sudo fastlane update
```
It downloads the latest release, checks it against `SHA256SUMS`, installs it, restarts the service, and if the new
version does not stay running for 15 seconds, puts the old one back by itself. The panel's *Settings → System → Update now*
does the same. Versions before v1.1.0 do not have `fastlane update`; upgrade them once with the installer:
```bash
curl -fsSLO https://github.com/amirhosseintowfighi/tunnel/releases/latest/download/install.sh
sudo sh install.sh
sudo systemctl restart fastlane
```
Upgrade the exit and the entry to the same version.

**Stop or start:**
```bash
sudo systemctl stop fastlane
sudo systemctl start fastlane
```

### Uninstall

From v1.0.4:
```bash
sudo fastlane uninstall
```
This is also the **Uninstall** option in the `sudo fastlane` menu. It:
* shows what will be removed and asks first;
* stops and removes the service;
* removes the bundled programs and the NAT tables, routing rules and tunnel interfaces;
* leaves Golden-GRE tunnels of your own and interfaces of other programs alone;
* makes an exit answer ping again.

It asks separately about the config (`/etc/fastlane`), which holds the keys: keep it if you plan to reinstall.
Without questions, deleting the config too:
```bash
sudo fastlane uninstall -y
```
Without questions, keeping the config:
```bash
sudo fastlane uninstall -y -keep-config
```
The network tuning is not saved to disk, so a reboot restores the old values.

By hand, or with versions before v1.0.4:
```bash
sudo systemctl disable --now fastlane
sudo rm -f /etc/systemd/system/fastlane.service /usr/local/bin/fastlane
sudo rm -rf /usr/local/lib/fastlane /usr/local/share/doc/fastlane /etc/fastlane /run/fastlane
sudo rm -f /etc/golden-gre/f[ls][0-9]*.conf /etc/golden-gre/f[ls][0-9]*.key
sudo nft delete table ip fastlane_exit 2>/dev/null; sudo nft delete table ip fastlane_entry 2>/dev/null
sudo sysctl -w net.ipv4.icmp_echo_ignore_all=0     # exit only: answer ping again
```

---

## 14. Troubleshooting

Start with `sudo fastlane doctor` on both servers. Messages and what they mean: [docs/en/troubleshooting.md](docs/en/troubleshooting.md).

| Problem | What to check |
|---|---|
| `unexpected end of JSON input` or "invite is incomplete" when pasting the invite | The invite was cut off. Versions before v1.0.2 read at most 4096 characters per line from the terminal, and long invites are longer than that. Upgrade both servers and make a new invite (new invites are about half as long). With the old version, run `stty -icanon; sudo fastlane; stty icanon`. From v1.0.2 the wizard also accepts the path of a file containing the invite. |
| No tunnel comes up at all | Is the service running on the exit (`systemctl status fastlane`)? Are the ports open in the provider's firewall? Did both servers install the same version? |
| `fastlane-dns` / `noise-dns` / `sayeh-dns` don't work | Something else is using UDP 53 on the exit: `ss -ulpn 'sport = :53'`. Disable `systemd-resolved`'s stub listener or the other DNS service. |
| ICMP tunnels don't work | Some providers block ICMP. Make sure ping to the exit is allowed in their firewall. |
| The exit's tunnel address doesn't answer ping (`golden-gre` stays down) | Versions before v1.0.4 ignored every ping on an exit with ICMP tunnels, including pings through the tunnels. Upgrade the exit. |
| `golden-gre` / `gre` / `vxlan` / `6to4` / `4in6` don't come up | Setup, `fastlane status` and the log say which kernel module is missing and what to do. Container VPSes (OpenVZ/LXC) cannot load modules. The exit must know the entry's correct public IP. |
| A tunnel shows `[needs ...]` in the wizard | Its program is missing from `/usr/local/lib/fastlane/bin/`; reinstall with `install.sh`. |
| "exit number already used" | Every exit used by the same entry needs its own number; set the exit up again with another number. |
| Panel doesn't open | Open TCP 2244 on the Iran server; use **https**://. Check the log for `web panel on ...`. |
| Panel says `Client sent an HTTP request to an HTTPS server` | You opened `http://`. Use `https://<IP>:2244`. From v1.0.3 the panel redirects by itself. |
| One tunnel is much slower than the others | The automatic switching already uses the fastest. To speed up a slow one: give `fastlane` a high port instead of 5353, and run `web-tls` on 443 with your own domain (see [Choosing ports for speed](#choosing-ports-for-speed)). Make sure the log shows the `network tuning` line on both servers. |
| Forgot the panel password | `sudo fastlane panel-passwd && sudo systemctl restart fastlane` |
| Users have no internet but the tunnel is up | Check the source subnet in *Exits & routing*, and that NAT is on in the exit config. On the entry: `ip rule` should show your subnet. |
| The tester shows ✘ for everything | Nothing else may use that invite at the same time. Give the tester its own invite (`fastlane invite tester`). |
| Too much traffic from speed tests | Lower the budget or turn tests off in *Settings*. Failover keeps working either way. |

---

## 15. Security notes

* **Invites contain private keys.** Send them over a private channel. Anyone with an invite can use that exit
  as that client. To revoke one: `sudo fastlane invite revoke NAME`.
* An invite is checked field by field before it is used. **Up to v1.2.0 a crafted invite could run commands as root on the
  entry**; use invites only from exits you trust until both servers are updated.
* The Noise carriers change their keys every 3 to 6 minutes; WireGuard and SSH do so by themselves.
* All tunnels except `vxlan`, `gre`, `6to4` and `4in6` are encrypted and authenticate the other side: certificate pinning,
  Noise IK and WireGuard keys.
* Keys and passwords are kept encrypted in `config.secrets.json`, apart from `config.json`; the key is next to it, mode 600.
  This keeps them out of a config you copy or show to someone; it does not stop whoever is root on the server.
* How to report a problem and check a release: [SECURITY.md](SECURITY.md). The threat model: [docs/en/threat-model.md](docs/en/threat-model.md).
* The DNS and ICMP tunnels hide the traffic's form, not its existence. A censor that checks whether a server
  is a real DNS resolver could still flag them.
* The panel is HTTPS with a self-signed certificate (or Let's Encrypt with a domain). Keep the password strong,
  turn on two-step sign-in, or make the panel private (see [Web panel](#10-web-panel)).

---

## 16. What was tested, and limits

Last run 2026-12-27; commands, environment and numbers are in [docs/validation.md](docs/validation.md).

**Tested** in a lab (Linux network namespaces, plus an nftables model of the Iranian filter):
* Unit tests, with the race detector (a few small packages have none).
* End-to-end tests:
  * the wizard on both sides;
  * the panel's login, API and security checks;
  * failover;
  * pinning;
  * speed-test on/off and the budget;
  * user traffic;
  * two exits routing two user subnets.
* Every tunnel came up and carried traffic. `golden-gre`, `gre`, `6to4` and `4in6` ran on GitHub's machines, which have
  the kernel modules.
* All of these tests, and installing, updating, rolling back and uninstalling with a real systemd, passed on GitHub's
  amd64 and arm64 machines ([run](https://github.com/amirhosseintowfighi/tunnel/actions/runs/52185893772)).
* With the filter model:
  * plain UDP and TLS tunnels died;
  * the DNS and ICMP tunnels kept working;
  * when port 53 was also blocked, traffic moved to `noise-icmp` in about 18 seconds.
* Lab throughput, which only shows the software is not the bottleneck: from about 200 Mbit/s (`khaymali`) to several
  Gbit/s, depending on the tunnel.
* Over a simulated long path (`LOSS=1 test/e2e_wan.sh`: 42 ms and 1% loss each way, 300 Mbit/s limit) ten tunnels reached
  about 230–300 Mbit/s down and 60–200 Mbit/s up.
* Over a lossy, policed link (`LOSSY=1 test/e2e_all.sh`: 1% random loss each way, 100 Mbit/s limit), every
  tunnel kept working at about 40–140 Mbit/s. The `fastlane` family is among the lowest there, because its
  error correction spends about 30% of the bandwidth on repair data.

**Not tested:**
* Any real Iranian network. Use `fastlane probe` from inside Iran.

**Limits:**
* One invite (client) can only be connected from one machine at a time.
* After `fastlane invite` the exit reloads by itself. After a manual config edit, restart the service.
* Exits added through the wizard on a running entry need `systemctl restart fastlane`; exits added in the panel
  start right away.

---

## 17. Building from source

```bash
git clone --recursive https://github.com/amirhosseintowfighi/tunnel && cd tunnel/lane
go build -o fastlane ./cmd/fastlane          # FastLane alone (Go version from go.mod)
scripts/build-release.sh v1.2.3              # full bundle, for this machine's architecture
```
The full bundle also needs `gcc`, `musl-tools`, `rustup`, `cmake`, `autoconf`, `automake`, `libtool` and `clang`.

Tests:
```bash
go test ./...
sudo bin/fastlane addon fetch                # xray, frp, backhaul
sudo test/run.sh                             # every end-to-end test, from bin/fastlane; logs in out/e2e
sudo test/install.sh out/fastlane-….tar.gz   # install, update, roll back; only on a throw-away machine with systemd
```
The end-to-end tests need `nftables`, `iproute2`, `iperf3` and `python3-cryptography`. A test that cannot run says why and
counts as skipped, not as passed.

**Releases:**
* Releases are made from the *Actions* page: [docs/en/release.md](docs/en/release.md).
* It builds amd64 and arm64, runs all tests on the result, and publishes the release with `SHA256SUMS`, `install.sh`,
  SBOMs and build provenance.
* Every branch push does the same without publishing.
* Releases are signed from v1.3.0 on. How to make one: [docs/en/release.md](docs/en/release.md).

Layout:
| Path | |
|---|---|
| `lane/cmd/fastlane` | the program (wizard, run, probe, status, ...) |
| `lane/internal/` | tunnels (`rakhsh`, `sayeh`, `link`, `web`, `carrier`), failover (`sup`), panel, config |
| `lane/third_party/` | Golden-GRE, khaymali, Lightway (pinned submodules) |
| `lane/DESIGN.md` | design notes |
| `docs/` | architecture, carriers and AUP, troubleshooting, threat model, migration, releasing (Persian; English in `docs/en/`), plan and test results (Persian) |
| other `*.md` in the root | earlier research and comparison reports, not part of releases |

---

## 18. Licenses and third-party software

FastLane is licensed under the **GNU AGPL v3** ([LICENSE](LICENSE)). The licences of everything a release contains
are in [THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES). `pasarguard-pro/` is a separate program with its own MIT licence.

The release bundles these programs, built from the pinned submodules in `lane/third_party/`:

| Program | License | Source |
|---|---|---|
| Golden-GRE | Apache-2.0 | https://github.com/LivingG0D/Golden-GRE |
| khaymali | MIT | https://github.com/DevSorena/khaymali |
| Lightway | AGPL-3.0 | https://github.com/expressvpn/lightway. The exact source of the bundled build is `lane/third_party/lightway` at the pinned commit |

Their license texts are installed in `/usr/local/share/doc/fastlane/LICENSES/`. FastLane runs them as separate
programs.

The `xray`, `frp` and `backhaul` carriers download their program on demand (verified against a pinned SHA-256),
rather than bundling it:

| Program | License | Source |
|---|---|---|
| Xray-core | MPL-2.0 | https://github.com/XTLS/Xray-core |
| frp | Apache-2.0 | https://github.com/fatedier/frp |
| Backhaul | AGPL-3.0 | https://github.com/Musixal/Backhaul |

The web terminal uses **xterm.js** (MIT, https://github.com/xtermjs/xterm.js), vendored under
`lane/internal/panel/web/assets/vendor/` and served by the panel.
