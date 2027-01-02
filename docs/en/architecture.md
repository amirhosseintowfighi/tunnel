# Architecture

[فارسی](../architecture.md)

## At a glance

```
user ─► a port or subnet on the entry (Iran)
            │  nftables: DNAT to the tunnel address  |  ip rule: routing of a subnet
            ▼
        supervisor (sup) ── which carrier is active?
            │
   ┌────────┼─────────┬──────────┐      all connected at once, each a network device (fl1fl, fl1web, ...)
 fastlane  sayeh   noise-dns  web-tls ...
   └────────┼─────────┴──────────┘
            ▼
        exit (abroad) ── NAT ─► the internet, or a service on the exit itself
```

Each carrier is a complete layer-3 tunnel with a subnet of its own. Changing the carrier only changes a route, so it takes
about a second.

Open connections outlive that. Each side has one more address that belongs to no carrier (`10.77.N.225` to `.254`). The entry
hides its clients behind its own, and after a change it asks the exit, with a signed request through the new carrier, to answer
there. The exit remembers the way in `/run/fastlane/ways.json`, also over a restart. This does not cover clients' IPv6, ports that
show the client's own IP, protocols without ports, and `lightway`.

## Parts (`lane/internal`)

| Package | What it does |
|---|---|
| `config` | the config and its migration, invites and the check of every field, approvals of risky carriers |
| `secure`, `backup` | encryption of secrets and backups |
| `sup` | keeps the carriers up, measures them, chooses, changes with a way back |
| `carrier` | brings up each carrier on both sides; `link` is the shared session and the Noise key change |
| `ipsec` | the IPsec carriers: handshake, change of keys, and the kernel's side with a way back |
| `dgram`, `web`, `sayeh`, `sshcarrier`, `raw`, `facade` | the engines of the carriers |
| `realip`, `proxyproto`, `control` | the client's own IP for a service on the exit, the PROXY v2 header, and the entry's signed request to the exit inside the tunnel (port 7777) |
| `steady` | the addresses of the two sides that stay the same, so that connections outlive a change of the carrier |
| `six`, `ct` | the IPv6 link on top of each carrier's tunnel; reading the open connections from the kernel |
| `manage`, `pathtest` | changing the exit's carriers from the entry's panel, with a way back; the path test between the servers |
| `forward` | rules of the ports, protocols without ports (`raw.go`), plans, pools and traffic counters, with nftables |
| `panel` | API, web panel, accounts, bot, backups, probe |
| `addon`, `update`, `unpack` | pinned downloads, updates, safe unpacking |
| `dnsfo`, `apiway` | DNS failover: health, choice, providers, state; the way to their APIs through an exit |
| `bench`, `health` | history and comparison of the measurements; the list of checks and allowed repairs |
| `node` | servers that connect to the panel by themselves: tokens, keys, typed commands, the agent and jobs on several servers |
| `ops`, `sysinfo`, `speed`, `metrics` | the system, speed tests, history |

## Engines over links

An engine (`frp`, `backhaul`, `xray`) connects to `127.77.N.x:29502`. A relay in FastLane (`carrier/way.go`) takes each connection either out
of the link's own address or to the exit's public address, so the engine's configuration stays the same whatever the path. Without the link that
address is not there and the connection fails; it never takes another way silently. The firewall of a link (`carrier/linkguard.go`) is an nft
table of its own that comes and goes with it. `sup` never chooses a link for the users' traffic.

## Choosing a carrier

- **Alive:** a small TCP connection inside every carrier each 10 seconds. Two failures mean down, and the traffic moves at once.
- **Speed:** small and large tests within a daily budget. Another carrier must be 1.2 times faster.
- **Shaky carriers:** one that breaks three times in 10 minutes while in use is set aside. Until it has gone 10 minutes
  without a break it is used only if nothing else works. Otherwise the traffic would jump back and forth.
- **Your choice:** the carrier is measured first, then the traffic moves and is watched for 8 seconds. If it breaks, the
  earlier choice comes back.

## Changes with a way back

| Action | Before | If it fails |
|---|---|---|
| Add an exit | *Test first* measures everything and saves nothing | — |
| Replace an invite | the invite is checked | with no carrier up after 40 seconds, the old one comes back |
| Change the carrier | it is measured | the earlier choice comes back |
| Update | checksum and signature | a version that does not stay up for 15 seconds is undone |
| Restore a backup | the whole file is checked | the config before it is kept with the suffix `.bak` |

## Watchdog

Every 30 seconds the service tells systemd that it is well, but only while the loop of every exit does its work. After 3
minutes of silence systemd restarts it. The program turns the watchdog on, not the unit, so a version that does not know it
is not killed after a rollback.

## Files

| Path | Content |
|---|---|
| `/etc/fastlane/config.json` | settings (0600), no secrets |
| `/etc/fastlane/config.secrets.json` and `.key` | the encrypted secrets and their key (0600) |
| `/var/lib/fastlane` | history, activity log, backups |
| `/var/lib/fastlane/dns.json` | state and history of the DNS failover, without tokens |
| `/etc/fastlane/node.json` | identity of this server at the panel that looks after it (0600) |
| `/var/lib/fastlane/node.json` | commands that are done, so that none is repeated |
| `/run/fastlane/node.sock` | from the agent to the running service; root only |
| `/run/fastlane` | the current state, for `fastlane status` |
| `/usr/local/lib/fastlane/bin` | the helper programs of some carriers |

## What leaves the server

There is no telemetry. FastLane connects only to:

- your own servers, with speed tests inside the tunnels between them;
- GitHub, for updates and helper programs, when you ask for them;
- Telegram, a webhook, Cloudflare, ArvanCloud, Let's Encrypt and other panels, only if you set them up. The APIs of Cloudflare and ArvanCloud may be reached through your exit;
- the panel that you gave this server to with `fastlane node join`: it gets the state, the version and the names of the tunnels every few seconds;
- the sites you give to `fastlane sni-scan` (a fixed list if you give none).
