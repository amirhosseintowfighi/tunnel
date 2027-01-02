# Phase 6: plan and state

[فارسی](../phase6.md)

Audit of commit `f266242` (v1.4.0), 2026-12-31. Line numbers are of that commit, paths are inside `lane/`. Test results:
[validation.md](../validation.md) (Persian).

This phase follows a list of needs. No code, text, design or name of another product is used, and nothing is put behind a
license.

## Before phase 6

Phase 5 is closed: v1.4.0 is out, the signing key is the owner's (`release.pub`), and CI was green on amd64 and arm64.

## The list

| Id | Need | State in v1.4.0 | Evidence | Overlap with phase 5 |
|---|---|---|---|---|
| H1 | The client's own IP on the exit, PROXY v2 | absent; **done now** | every port was masqueraded: `internal/forward/forward.go:450` | — |
| H2 | IPv6 next to IPv4 | absent; **built now** | `table ip`: `internal/forward/forward.go:386`; only the AAAA record exists: `internal/cloudflare/cloudflare.go:111` | — |
| H3 | Raw protocols (GRE, ESP, ICMP) and L2TP/IPsec | absent; **built now** | tcp, udp and both only: `internal/forward/forward.go:180-186` | — |
| H4 | Managing carriers of both sides from the entry's panel | partial; **built now** | before: only the invite change with a way back: `internal/panel/trial.go:36` | 5.1, over SSH |
| H5 | Reverse direction (the exit connects) | absent; **built now** | the entry always connects: `internal/carrier/pipe.go:159-275` | — |
| H6 | More transports for frp, backhaul and xray | partial; **built now** | one each: `internal/carrier/pipe.go:168-276`, `internal/xray/xray.go:81` | — |
| H7 | A carrier of WebSocket over TLS | absent; **built now** | there was `web-tls` (`internal/web/web.go`); WebSocket served only the terminal | — |
| H8 | An agent on the server, without SSH | partial; **finished now** | `internal/fleet/tasks.go`, `internal/panel/remotes.go` | extends 5.1 |
| H9 | Several entries with one leader | absent | — | — |
| H10 | DNS failover with several providers | partial; **finished now** | Cloudflare and one record only: `internal/dnsfo/dnsfo.go:40` | — |
| H11 | Abuse guard for the whole server | partial | limits per plan, none for the server | — |
| H12 | Continuous checks, cause, status page | partial | `internal/panel/alerts.go`, `internal/health` | extends 5.4 |
| H13 | Tuning and quick repair | partial | `internal/ops/tune.go:15`, `cmd/fastlane/repair.go` | extends 5.4 |
| H14 | An exit that belongs to a customer | absent | — | owner decides |
| H15 | Advice which tunnel to use in which situation | partial | suggestion from history: `internal/bench/compare.go:162` | extends 5.4 |
| H16 | MikroTik | absent | — | owner decides |
| H17 | Split and direct download configs | absent | — | owner decides |
| H18 | An eBPF engine | absent | the only BPF is a small ICMP filter: `internal/ops/echo.go:8` | 5.2 is another thing (xfrm) |
| H19 | frp, backhaul and xray on top of GRE | absent; **built now** | GRE stands alone: `internal/carrier/kernellink.go` | — |

## Order

1. **6.1:** H1, H2, H4, H3 and H5 (done)
2. **6.2:** H6 (done), H7 (done), H19 (done)
3. **6.3:** H10 (done), H8 (done), H9
4. **6.4:** H11, H12, H13
5. **6.5:** H15, and what the owner approves

## Decisions of the owner

| Item | Suggestion | Why |
|---|---|---|
| H14 customer's exit | yes, after H8 | it uses the same agent. The customer is root on that exit, so quotas have to be kept on the entry |
| H16 MikroTik | only make a `.rsc` file, never log in to the router | taking a router's password and installing packages on it is a large risk |
| H17 direct download | no | not the work of a tunnel manager, and a data centre may block the server for it |
| H18 eBPF | not now; later only as a separate experiment | no encryption, and it needs Linux 6.6 or newer |

None of them is built before the owner decides.

## H1: what was built

Three choices for each port: the tunnel's address (default, as before), the client's own IP, or the own IP in a PROXY v2
header. Also a list of allowed networks.

- **The exit decides:** until `sudo fastlane real-ip on` is run on the exit, the entry cannot send client addresses. The exit
  drops packets with a foreign source even while this is off.
- **Requests:** the entry says what it needs through the tunnel, signed with its own key over a one-time number of the exit.
  Only one known action is accepted. H4 uses this channel too.
- **Answers** go back through the tunnel the connection came from, by a mark.
- **When the exit is not ready:** "own IP" falls back to the tunnel's address and the panel says why. "PROXY v2" stays closed,
  because the service would misread a connection without the header.
- **A client with a private IP** is always seen with the tunnel's address, so that it does not mix with the exit's own network.
- **Websites still see the exit's IP.** No packet with a client's address leaves the exit to the internet.
- `lightway` translates addresses itself and cannot deliver the client's IP; the panel says so.
- Existing configs do not change.

## H2: what was built

Three choices for each port: IPv4 only (default, as before), both, or IPv6 only. Both share the plan, quota, speed limit, pool
and backup exit.

- **The carriers did not change.** On top of the IPv4 tunnel of each carrier there is a 6in4 link (`sit`) with private
  addresses (`fd66:6c61:7374::/96`). Its MTU is 1280, so a large IPv6 packet goes through the tunnel in two pieces. The MSS is
  held at 1120, so TCP is not cut.
- **Readiness is measured:** the entry sends its signed request over the link itself too, in large packets. The port opens
  for IPv6 only after the answer. Until then it stays closed and the panel says why.
- **The service on the exit has to listen on `::`.** When it is on `0.0.0.0` only, the panel says so, with the port.
- **Max IPs:** a /64 counts as one client, because one subscriber usually has a whole /64. The limit is per family: with a
  limit of 1, one IPv4 address and one /64 are let in together. Connections, speed and quota are shared.
- **Own IP and PROXY v2** work for IPv6 too, with the same `real-ip` permission on the exit.
- **Routed networks:** the routing of an exit takes IPv6 networks; they reach the internet with the exit's public IPv6.
- **DNS failover:** IPv6 addresses among the servers get an AAAA record of their own and are checked over IPv6. When all of
  them are down the record stays as it is.
- **`forwarding` and `accept_ra`:** before IPv6 forwarding is switched on, `accept_ra=1` becomes 2. Otherwise a server that
  gets its IPv6 from router advertisements would lose its route.
- Both servers need this version and the `sit` module. No link and no rule is made while no port asks for IPv6.

## H4: what was built

Each exit has a **Tunnels** tab in the entry's panel: add, replace, turn on and off, remove, path test, history and automatic
tunnels. No SSH is needed and no password is stored.

- **The exit decides:** run `sudo fastlane manage on` on the exit once. It is off by default.
- **The channel** is the signed request inside the tunnel (the key of the invite and a one-time number of the exit, so a
  recorded command is not accepted again). It knows five commands: list, prepare, confirm, undo and path test. No shell, no
  writing of files. It answers only through an encrypted carrier.
- **Tried first:** the new carrier starts next to the old ones and nothing is saved. The entry tests it and confirms. Without a
  confirmation in time (45 seconds by default, 20 to 300) the exit goes back by itself. If it restarts meanwhile, the saved
  config is still the old one.
- **Lock and version:** one change at a time. Each change names the list it was based on and is refused if the list changed.
- **Refused:** removing the last encrypted carrier, a carrier without encryption, a port in use by another one, and a risky
  carrier whose warning was not accepted.
- **History:** the exit keeps the last five lists. Revoking a client with `fastlane invite` clears it, because it holds the old keys.
- **Path test:** TCP, UDP, ICMP and the protocols GRE, 41, ESP and MPLS. Both sides count the packets. The result is about
  these packets only; a filter may treat the real tunnel differently.
- **Automatic tunnels (off by default):** if no tunnel works well for some minutes, the next kind in the administrator's list
  gets a path test and is then tried. There is a limit per hour and a rest between changes. A kind that failed is left alone for
  6 hours. Risky kinds are not accepted, tunnels that you made are never removed, and while the exit cannot be reached it only waits.
- **Access:** administrators only, with CSRF, the panel's audit log and the exit's log. API tokens cannot change anything here.
- Both servers need this version. Existing configs do not change.

## H3: what was built

The form of a forward has two new choices: **VPN with L2TP/IPsec** (UDP ports 500, 1701 and 4500 together with ESP) and **IP
protocol** for protocols without ports.

- **Protocols:** gre, esp, ah, icmp and icmpv6 (these two only as pings), ipip, 6in4, etherip, ipcomp, l2tpv3, sctp, udplite and
  mpls. The API takes their numbers too. All others are refused.
- **Only from networks that you name:** without them nothing is made, and a network larger than /8 (IPv4) or /16 (IPv6) is
  refused. Packets from elsewhere reach the server itself, as before.
- **FastLane's own tunnels are left alone:** the addresses of all exits are always excepted, so a `gre` or `ipsec-esp` carrier
  does not get mixed up with a forward of GRE or ESP.
- **A warning to accept:** a box in the panel, `accept_ip_protos` in the API. API tokens may not. Adding a protocol or a network
  asks again. The audit log records it.
- **Plans, quota, speed, statistics, backup exits and pools** work; pools only in the modes that keep a client on one exit (not
  balance and least).
- **When an exit fails:** a VPN sends without a pause, and the kernel looks at the rules only for the first packet. So connections
  without TCP to a dead tunnel or of a removed forward are dropped from the kernel's list, and their next packet finds the new way.
  Ordinary UDP ports get this too. The VPN itself may have to connect again, because another server answers.

Limits:

- **ESP behind NAT is not guaranteed.** Most home routers do not pass it. Keep NAT-T (UDP 4500) on.
- **Several clients at once** with GRE, ESP or AH work only with the client's own IP (`sudo fastlane real-ip on` on the exit). With
  the tunnel's address all of them look like one to the exit, and only one works.
- **AH** signs the addresses of a packet and the destination is changed here: ordinary IPsec with AH does not work.
- **GRE and ESP may be blocked on the way.** The path test (H4) looks at the way between the two servers only, not at the way from
  a client to the entry.
- **Port 1701** (L2TP without IPsec) is not encrypted. Set up the service on the exit so that it refuses L2TP without IPsec.
- **The service runs on the exit itself** and has to answer from the address that the packet came to (the tunnel's). Large packets may
  be cut in pieces: use an MTU of about 1200 to 1300 inside the VPN.
- For IPsec in tunnel mode with `real-ip` on, the exit needs this version too.
- An older version does not know this field: it leaves the protocols out and keeps the ports. If it saves the config, they have to
  be made again.

## H5: what was built

For when the exit cannot be reached from Iran but the other way is open. `frp`, `xray` and `backhaul` have a new choice: **who
connects?** The default is as before (the entry to the exit). Reversed, the exit connects to a TCP port of the entry.

- **Nothing else changes:** inside the tunnel the roles stay, so pools, switching, speed tests, plans, quotas, statistics and
  the client's own IP work as before.
- **A gate on the entry.** FastLane itself has the open port; the helper program listens on loopback only. Per address: 64
  connections at once, then 4 per second, and at most 128 open; 512 in all.
- **A stolen key gives no proxy:** frp opens only that one door, and FastLane refuses all else that is asked of it (stcp, socks5,
  another port). The xray user can only be the reversed side of this carrier; it is refused as a proxy. backhaul is behind a
  session encrypted with the key of the invite.
- **FastLane's own encryption** (Noise) is inside all three, so reaching the helper program is not reaching the tunnel.
- **The port:** the panel and setup refuse ports of customers, of the panel, of SSH, of another reversed carrier and of other
  programs. Nobody can forward that port afterwards.
- **Where to choose it:** in the exit's setup, and in the *Tunnels* tab of the entry's panel (with the trial and the way back of
  H4). When the entry's firewall is closed, the error says so.
- **backhaul got safer in both directions:** the program sends its token in plain text. All of its connections are now inside a
  session encrypted by FastLane. An older carrier stays as it is until you run `sudo fastlane carriers seal backhaul` on both
  servers; `doctor` and the panel remind you.

Limits:

- The entry needs a public IPv4 and a TCP port that is open in its firewall. IPv6 is not used for this connection.
- The site that a reversed `xray` borrows has to open from the entry itself. Otherwise this carrier does not come up.
- An exit connects to one entry only (its first client).
- When no tunnel to an existing exit works, the panel cannot reach it. Run `sudo fastlane setup` on the exit and use a new invite.
- Automatic tunnels add only ordinary carriers.
- An ordinary `xray` (not reversed) has no second encryption by FastLane; as before it relies on that of xray.

## H6: what was built

`frp`, `backhaul` and `xray` have a new choice: **how it travels**. The default is the one from before, and existing
carriers work with the configuration they have.

| Carrier | Transports | What the path sees |
|---|---|---|
| `frp` | `tcpmux`, `kcp`, `quic`, `ws`, `wss` | frp as before; UDP for `kcp` and `quic`; Chrome visiting a site for `wss` |
| `backhaul` | `tcpmux`, `ws`, `wsmux`, `wss`, `wssmux` | an encrypted stream without a name; Chrome visiting a site for `wss` and `wssmux` |
| `xray` | `reality-xhttp`, `reality-grpc`, `kcp`, `ws`, `httpupgrade`, `xhttp`, `grpc` | Reality as before; nameless UDP for `kcp`; ordinary TLS for the rest, directly or through a CDN |

- **The certificate:** for the TLS transports FastLane makes one and puts its fingerprint in the invite. The other side accepts no
  other. You need no domain.
- **The outer TLS of frp and backhaul is FastLane's own**, because those programs do not check the certificate properly. A
  stranger gets a plain web site.
- **Encryption:** Noise inside frp and backhaul is always on, and nothing turns it off. With Reality `xray` relies
  on its own, as before; its TLS transports and `kcp` have Noise inside, too, so a CDN cannot read what they carry.
- **CDN:** for `ws`, `httpupgrade`, `xhttp` and `grpc`. It takes a domain of yours, SSL set to Full, and a port that the CDN serves.
  Reality makes no sense behind a CDN and is refused. The CDN shows its own certificate and opens the TLS, so what is inside
  (which the tunnel has encrypted) passes through it. Read the CDN's terms of use.
- **Where to choose it:** in the exit's setup, and in the *Tunnels* tab of the entry's panel, with the trial and the way back of H4.
  The UDP transports are not there for reversed carriers.
- **The usual `backhaul` got better, too:** small packets were sometimes held back for 40 ms (Nagle's algorithm). That is off now, and
  works with an older server as well.
- **Version:** both servers need this one. The panel does not offer transports for an older exit.

Limits:

- `kcp` in `frp` and `xray` is for paths that lose packets, and uses more bandwidth. On a clean path it is much slower than the rest.
- `frp` with `kcp` or `quic` also takes the TCP port of the same number (that is how frps works).
- `ws` and `wsmux` in `backhaul` run inside FastLane's encrypted session, so the path does not see WebSocket.
- Through a CDN, `ws` and `grpc` need one request and are faster. `xhttp` sends hundreds of requests per second under load: use it
  only if those two do not get through.
- `invite revoke` now also renews the Reality key pair and the certificates of shared carriers.

Left out on purpose:

| Item | Why |
|---|---|
| Turning Noise off | the data would rely on the helper program alone; frp does not authenticate the other side |
| `udp` and `accept_udp` of backhaul | it sends its token in plain text, and the encrypted session does not fit around it |
| `useEncryption` and `useCompression` of frp | the data is encrypted already: a second time only costs speed, and encrypted data does not compress |
| `proxyProtocolVersion`, port ranges, several proxies | inside frp there is one stream between two FastLanes. The client's IP is H1's job, and FastLane forwards the ports |
| `edge_ip` of backhaul | the token would go through TLS that the CDN opens. Use `xray` for a CDN |

## H7: what was built

`web-wss` is for a path where IP protocols 47 (GRE) and 41 (6to4) are closed but a TCP port that looks like the web is open.

- **On the wire:** TLS 1.3 with Chrome's ClientHello on TCP 8443 (any port can be chosen), then a WebSocket (RFC 6455). Port,
  path, Host and SNI can be set. There is no way to turn TLS off.
- **Who gets in:** the entry accepts only the pinned certificate. The exit wants the path and a cookie made from the secret and
  the time (2 minutes, so both clocks must be right). Everybody else gets nginx pages: 200 on `/`, 404 elsewhere.
- **Speed and stability:** 4 connections side by side, like `web-tls`; keepalive every 5 seconds, a silent connection is given up
  after 25; a new attempt every 2 seconds. A slow line slows the sender down instead of filling memory.
- **Limits:** 128 KB per frame, 1 MB per message, 16 KB for the request. Wrong frames end the connection. MTU inside is 1200.
- **Limits of the disguise:** the certificate is self-signed, so a visitor who checks it notices. Traffic volume and timing are not
  hidden. For the SNI use a domain of yours that points at the exit.

**This is not kernel GRE.** It carries IP packets through a TUN device, in the FastLane process, over TCP. Users, ports and
switching work as with any other tunnel. But another router or program that wants to speak GRE (protocol 47) with the exit cannot
use it. TCP inside TCP is also slower than UDP carriers on a lossy path. There is no mode for kernel GRE inside it: nothing here
needs one. For engines and GRE see H19 below.

## H19: what was built

`frp`, `backhaul` and `xray` can reach the exit through a **link** instead of straight. A link is a tunnel that carries only engines:

| Link | On the wire | MTU | Needs |
|---|---|---|---|
| `link-gre` | GRE, IP protocol 47 | 1380 | the module `ip_gre`, public IPv4 of both servers |
| `link-6to4` | GRE in IP protocol 41 | 1280 | `sit` and `ip6_gre` |
| `link-4in6` | GRE over the public IPv6 | 1280 | `ip6_gre`, public IPv6 of both servers |
| `link-wss` | like `web-wss`, TCP 8443 | 1360 | no module |

- **Path:** `auto` (the default) uses the link while it works, otherwise the public address, and comes back later. `gre` is always the
  link and `public` always the public address; no check changes these two.
- **When it changes:** after 3 failed checks in a row, and only if the public address answers. Back after 5 good checks and at least 30
  seconds; if the link lasted less than 10 minutes, that wait doubles each time, up to 10 minutes. It comes back sooner if the public
  address fails. A check is 3000 bytes there and back through the link, and the engine's port answering.
- **The engine is left alone:** it is connected to a fixed local address, and FastLane takes each connection along the right path. A
  change closes the earlier connections and the engine connects again, which takes some seconds. Users go through the other tunnels then.
- **Where to set it:** when the exit is set up, in the entry's panel (*Tunnels → Path*), or on the entry:

```bash
sudo fastlane carriers way frp link-gre auto
```

With `off` in place of the link the engine goes straight again. This is the entry's own choice; nothing changes on the exit.

**Security.** GRE has no encryption and does not know who is on the other side. So:

- Traffic of users never goes through a link directly, not even if no other tunnel works.
- Only an engine that encrypts is accepted (Noise for `frp` and `backhaul`, Reality or TLS for `xray`). An old `frp` or `backhaul` that is
  not sealed is refused.
- The firewall of a link lets through only the ports of the engines and the port of the check (7777) on the exit. The entry accepts no new
  connection from it, and nothing is forwarded from or to a link.
- TCP segments are held to the MTU of the link, so packets are not split.

Limits:

- IP protocols 47 and 41 are blocked in many networks. A link does not open them: try `link-wss` or `link-4in6`, or let `auto` take the
  public address.
- Only engines that the entry connects, over TCP and without a CDN. Not reversed ones, `kcp`, `quic` or a CDN.
- A link is one more layer. It makes nothing faster on a path that works; `link-wss` is TCP inside TCP, and slower.
- `link-6to4` does not fit next to `6to4` on one exit, nor `link-4in6` next to `4in6`. `link-gre` works next to `gre`.
- Both servers need this version. An older entry does not know links and connects the engines straight.

The carriers that stand alone (`gre`, `6to4`, `4in6`, `vxlan`, `golden-gre`) did not change.

Found and fixed on the way: when a path broke suddenly, the exit took the earlier connection of `backhaul` for alive for minutes and accepted
no new one. A connection without answers is now closed after about half a minute, also without a link.

## H10: what was built

The page *DNS* in the panel, the command `fastlane dns`, and the DNS step of the wizard.

| Provider | How | What stays after a change |
|---|---|---|
| `cloudflare` | API token; one record for each address | comment, tags and proxying of the record |
| `arvancloud` | API key; one record with a list of addresses | port, weight, country and CDN of the record |
| `webhook` | a JSON message, signed with HMAC-SHA256 in `X-FastLane-Signature` | the receiver changes the record |
| `manual` | the panel and an alert say where the record should point | you press *I did it* |

- **Health:** `tcp`, `http`, `https` (needs a valid certificate), `icmp` or `tunnel`. 3 failures or 3 successes in a row change the
  state; in doubt the checks come every 4 seconds. This server's own address counts as healthy while the tunnel behind that port works.
- **Choice:** the first healthy server, or all healthy ones together (`spread`). A record stays where it is while its server is
  healthy. With `failback: auto` it returns when the better server has been healthy for 5 minutes, and at least twice the TTL. A server you chose
  by hand also stays until it fails. If all are down the record is left alone.
- **Easy on the API:** the record is read every 5 minutes. Two changes are a TTL apart (a minute at most), unless the record points
  at a server that is down. After an error the wait grows from 30 seconds to 15 minutes, and `Retry-After` is obeyed.
- **Addresses of others:** an address in the record that is not on your list stays, unless it is the only one: then it is replaced.
- **Lasting:** state and history are in `/var/lib/fastlane/dns.json`. After a restart or an outage of the provider it goes on from there.

If the API cannot be reached, there are two other ways:

1. **Through the tunnel.** The exit connects only to `api.cloudflare.com` and `napi.arvancloud.ir` on port 443, with limits on
   number, size and time. TLS reaches to the provider itself, so the exit does not see the token. *Straight only* turns this off.
2. **A signed message** to a program, or to another FastLane panel (`/hook/dns`). That panel changes only a record you made there for
   this sender, only to the addresses of that record, and with its own account. No token travels. A message that is older than
   5 minutes or comes twice is refused.

An example of the message:

```json
{"event":"dns","id":"...","at":1767355200000,"name":"t.example.com","zone":"example.com","type":"A","addresses":[{"ip":"192.0.2.10"}],"ttl":60,"why":"health"}
```

Limits:

- ArvanCloud and Cloudflare were tested only against a copy of their APIs, not with a real account. All healthy servers
  together at ArvanCloud is the least certain part: try it with a test record first. *Test* shows whether your account
  works, and changes nothing.
- DNS failover is not immediate: noticing takes about half a minute, and some carriers ignore the TTL. Open connections do not move.
- Health is what this server sees, not what the user sees.
- Two servers must not change one record independently. Let one decide and the other act only when asked.
- The way through the tunnel needs an exit that is up to date.

## H8: what was built

A second way to look after servers, next to SSH: the server connects to the panel by itself. Nothing has to be open on it, it may be behind
NAT, and the panel holds no login of it. SSH management of phase 5.1 stays as it is.

**Add a server.** *Servers → Add without SSH* asks for a name and for what the panel may do, and shows a token once. On the server:

```bash
sudo fastlane node join
```

It asks for the token, shows what the panel wants, and you decide. This starts `fastlane-node.service`, apart from the tunnels.

| Command on the server | What it does |
|---|---|
| `fastlane node status` | which panel, what it may do, does it answer |
| `fastlane node allow update,backup` | change that; also `tunnels`, `move`, `all`, `none` |
| `fastlane node move HOST:PORT` | the same panel has another address now |
| `fastlane node leave` | belong to no panel any more |

**What the panel can do:** state, log and doctor always. With your permission: update, go back, restart, repair, tune the network (`update`);
backup and restore (`backup`); make and remove tunnels, path test (`tunnels`); hand over to another panel (`move`). The server checks the
permission itself. There is no operation that runs a command or a script.

- **Identity.** The token works once, for an hour, and only its hash is stored. Both sides then know each other by pinned keys in
  TLS 1.3. *Change the key* makes a new one; *Revoke* cuts the server off at once.
- **Once only.** Every command has an id that the server remembers, also after a restart. A repeated one is not done again, and
  one that is too late is not started.
- **Update of several servers** goes one by one. The next starts when the one before is back with the new version and its service runs. If one
  fails, those updated before it go back too, unless you choose to keep them. Each server checks the signature itself. If it cannot reach
  GitHub, the panel passes the release on.
- **Tunnel between two servers.** The panel has an invite made on one and added on the other, and waits until the tunnel is up. If it does not come
  up within two minutes, both are as they were. An empty server becomes an exit first, with the recommended carriers.
- **If the panel is lost**, tunnels go on and the agents keep trying. A panel restored from its backup is the same to its servers.
  Or save the *Key of the center* (encrypted with a password) and load it into any other panel; if the address changed, run
  `fastlane node move`. To change panels while both live, make a token in the new one and use *Hand over*; the server joins the new one before it leaves the old.
- A panel that listens on `127.0.0.1` only, or has no HTTPS, can open a port for servers alone (*Panel address*).

Limits:

- The list of running jobs is in the memory of the panel. If the panel restarts in the middle of a job, each server finishes the command it has,
  but the job does not go on and nothing is taken back.
- Only one entry at a time can use an exit, as before. Removing one client renews the keys that it shared with the others, so those need a new invite.
- v1.4.0 and older have no agent. The panel refuses to update or to go back to them.
- A path test needs `sudo fastlane manage on` on the exit, as before.
- Whoever controls the panel controls the servers, within the permissions. `update` restarts services and installs signed releases only;
  `backup` can read and replace all keys.
