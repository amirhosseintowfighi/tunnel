# Changelog

## Unreleased

Update the exits first; an entry tells you when an exit is too old for this.

### Added
- **The exit's tunnels from the entry's panel**, without SSH: add, replace, turn off, remove, go back. Allow it once on the exit
  with `sudo fastlane manage on`. A change is tried first; without a confirmation the exit goes back by itself.
- **Path test**: which ports and protocols get through between the two servers, in both directions.
- **Automatic tunnels** (off by default): when no tunnel works well, the next kind of your list is tested and added.
- **The client's own IP** for a service on the exit, per port: as it is, or in a PROXY v2 header (TCP). Off by default; the
  exit has to allow it once with `sudo fastlane real-ip on`. Websites still see the exit's IP. `lightway` cannot do it.
- **The exit can connect to the entry** (reversed), for when the exit cannot be reached from Iran but the other way is open. For
  `frp`, `xray` and `backhaul`; setup and the panel ask *Who connects?* The entry needs a public IPv4 and an open TCP port.
  Pools, switching, limits and speed tests stay the same. The entry has to be new too.
- **New tunnel `web-wss`**: WebSocket in TLS 1.3 on TCP 8443, for paths where only web ports get through. Chrome's fingerprint, a
  pinned certificate, a path and Host of your choice; strangers see an ordinary nginx. Recommended in setup, also in the panel.
  Both servers need this version: an older entry only says that it does not know the tunnel and uses the others.
- **Links: `frp`, `backhaul` and `xray` through GRE.** `link-gre`, `link-6to4`, `link-4in6` and `link-wss` carry these engines instead of a
  straight connection. The automatic path leaves a link that fails and comes back later; or fix it to the link or the public address. Set it
  in setup, in the panel (*Tunnels → Path*) or with `fastlane carriers way`. The engines keep their own encryption, and nothing else can
  use a link. Both servers need this version.
- **More transports for `frp`, `backhaul` and `xray`**: multiplexed TCP, KCP, QUIC, WebSocket, WebSocket or gRPC or XHTTP in TLS,
  Reality with XHTTP or gRPC. Setup and the panel ask *How it travels*; the default stays. FastLane makes and pins the
  certificates. `xray` can go through a CDN with a domain of yours. Both servers need this version.
- **DNS failover for several records, domains and accounts**, on its own page in the panel: Cloudflare, **ArvanCloud**, a signed webhook, or by
  hand. Checks by TCP, HTTP, HTTPS, ping or a working tunnel; one server or all healthy ones in a record; a return by hand or automatic;
  history; `fastlane dns`. When the API is blocked, requests go through the exit (which has to be new too), and another FastLane server can
  change the record after a signed message, with its own account. An old `dns` setting goes on working; what you save in the panel
  replaces it, and v1.4.0 does not know the new one.
- **Servers without SSH**: a server joins the panel with a one-time token (`sudo fastlane node join`) and connects by itself, also from behind NAT.
  You decide on the server what the panel may do: updates, backups, tunnels. Updates of several servers go one by one and go back if one fails.
  The panel can make a tunnel between two servers, and can be replaced by another one if it is lost. Management over SSH stays.
- **Only from these networks**: a port can be limited to chosen networks.

- **VPN with L2TP/IPsec, GRE, ESP, AH, ping** and a few other protocols without ports can be forwarded, only from networks that
  you name and after a warning. API tokens cannot do it. ESP needs a way without NAT; otherwise clients use NAT-T (UDP 4500).
- **IPv6 for clients**, per port: IPv4 (default), both, or IPv6 only, with the same plan, limits and pool. A /64 counts as one
  client. The service on the exit has to listen on `::`. Both servers need this version and the `sit` module.
- **IPv6 in DNS failover:** servers with an IPv6 address get an AAAA record, checked over IPv6.

### Fixed
- After a change on the exit (a new invite, for example) the `fastlane` tunnel was silent for about 20 seconds, because the exit did not
  say goodbye. Now the entry connects again at once. The exit has to be new.
- **Open connections go on when the tunnel changes**, also when the one in use breaks or the exit restarts; until now they hung. Both
  servers need this version. Services on the exit now see the entry as `10.77.N.225` to `.253` instead of the tunnel's own address, and
  forwarded ports reach them at `10.77.N.254`: one that listens on, or allows, only a single tunnel address has to be changed. Not
  for clients' IPv6, ports that show the client's IP, protocols without ports, and `lightway`.
- After a sudden break of the path `backhaul` could stay down for minutes: the exit held on to the dead connection. Now half a minute at most.
- `backhaul` no longer holds small packets back for 40 ms, which made it slow at times.

### Security
- **`backhaul`:** the program sends its token in plain text. Whoever read it on the path could get into the tunnel. New `backhaul`
  carriers send everything through a session encrypted by FastLane. **For those you have, update both servers, then run on both
  `sudo fastlane carriers seal backhaul`** and restart. A new `backhaul` carrier does not work with an entry of v1.4.0; the others do.
- An exit drops packets from the tunnels whose source is not an address of the tunnel, unless `real-ip` is on.

### Fixed
- On kernels without `/proc/net/nf_conntrack` (Ubuntu 24.04 among them) the list of clients was empty and pools did not
  see the open connections.
- UDP clients that never pause (WireGuard, a game) stayed on a tunnel that was down, or on a port that was removed. They now
  follow the rules at once.
- A carrier that was removed while it was still coming up went on running, and kept its port.
- `khaymali` could stay down after its session ended: the exit kept the device busy and refused the new session until
  something was sent into the tunnel.

## v1.4.0

After the update run `sudo fastlane service` once for the new systemd unit; it cuts the tunnels for some seconds.

### Added
- **Tunnel map** in the panel (Overview, *Full map*): each exit with all of its tunnels, their ping and speed, and the one
  that carries the traffic now. Also on a phone.
- **Health and alerts** (the bell): exits and tunnels that are down, plans near their end, servers that do not answer, an
  update, settings that are a risk; and the doctor of this server in the panel.
- **`fastlane repair`**, and the same in the panel: does what the doctor recommends, after asking. A missing module or
  package, file modes, a port of the panel that is taken, an old unit, forwarding, NAT, routes, a broken config with a good
  copy. It stops no other program, deletes nothing and opens no firewall.
- **History of measurements** (page Speed test): compare tunnels by exit, country, internet and hour of the day, for up to
  180 days, with a suggestion. Reports of `fastlane probe` can be added. It stays on the server.
- **Servers over SSH** (page Servers): add a server with its address and, once, its root password; then prepare it,
  install or update FastLane, measure it, watch it and change its address. You confirm the host key first. The work goes
  on when SSH is cut, and a server that cannot download a release gets it from the panel. The signature is checked on
  the server.

- **Four carriers that the kernel encrypts** with IPsec (AES-256-GCM): `ipsec-udp`, `ipsec-esp`, `ipsec-fou` and
  `ipsec-moi`. Keys are new in every session and change every hour without a cut. Setup says if a kernel module is
  missing. For new exits; see [docs/en/carriers.md](docs/en/carriers.md#ipsec).

### Security
- A webhook must be `https://` (`http://` only for the server itself), also after a redirect. One that was set before goes
  on, with a warning in the log. Downloads of `fastlane update` follow redirects to `https://` only.
- **Password guessing:** many logins sent at the same moment got more guesses than the lock allows, and could take all of
  the processor. Two passwords are checked at a time now, and the lock is looked at again before each. The password that
  the settings ask for (new password, two-step off) had no limit at all: five wrong ones lock it now.
- The install commands no longer run a download unseen (`curl ... | sh`): `install.sh` is saved first. A copy that was cut
  off on the way does nothing. The old command still works.
- The service may no longer make system calls it never needs (mounts, clocks, swap, raw I/O, debugging). `fastlane setup`
  and saying yes to the service puts the new unit in place; `fastlane doctor` tells when it is an old one.
- The values in the files that Golden-GRE's scripts read are quoted, and these files are replaced in one step.
- An encrypted backup can no longer ask for more than 128 MB of memory when it is opened.
- Failed logins can no longer fill the memory: at most 10000 addresses are remembered. An IPv6 lock holds for the /64.

### Fixed
- `xray`, `frp`, `backhaul`, `khaymali` and `lightway` start beside a program that has their port on `127.0.0.1` or another IP
  only. If the port is really taken, the message names the program.
- `fastlane update` on a service that runs but is not enabled at boot replaced the program without a restart or a check.
- `fastlane probe` with several exits wrote all reports to one file; each exit has its own now.
- `golden-gre`: a server that is an entry and an exit at once used one file for both sides, and one of them did not come up.
- The check for kernel support could fail when several carriers started at the same moment.
- `fastlane uninstall` deleted all of `/etc/golden-gre` and any interface whose name starts with `fl` or `fs`, also of
  other programs. It takes only what FastLane made. It stops if the service cannot be stopped, instead of going on.
- Installing the service: if systemd refuses the new unit, or the service ran before and does not stay up with it, the
  old unit is put back. Setup also said "started" when the service ended at once.
- Restoring a backup from the panel keeps the config it replaces: `sudo fastlane restore-config` goes back.
- `fastlane update -rollback` checks that the earlier version runs before it stops the service.
- Programs, backups, traffic counters and statistics are on the disk before the old file is replaced: a power cut could
  leave an empty one.

## v1.3.0

Security release. Read [docs/en/migration.md](docs/en/migration.md) ([فارسی](docs/migration.md)) before updating from v1.2.0 or older.

### Changed in a way you may notice
- **Web terminal:** it can be turned on only on the server (`sudo fastlane terminal on`, for 24 hours unless you say
  otherwise), no longer from the panel. Opening it needs two-step sign-in, the password and a fresh code. It is off
  after the update, also where it was on.
- **Backups are always encrypted.** `GET /api/backup` no longer returns plain JSON: it needs a backup password that was
  set before, or use `POST /api/backup` with `{"pass": "..."}`. Scheduled backups without a password pause until you set
  one. Old plain backup files can still be restored.
- **Servers page:** adding a panel with a self-signed certificate shows its fingerprint first; `POST /api/servers`
  answers 409 with `pin`, to be sent back once compared. `http://` addresses are refused, except on loopback.
- **xray, frp and backhaul** run only if FastLane checked them when they were installed. Copies you put in place
  yourself are not used any more: `sudo fastlane addon install FILE`.
- **Keys and passwords leave `config.json`** about 10 minutes after the new version started, for `config.secrets.json`
  (encrypted) and `config.secrets.key`. Copy all three files if you copy the config by hand.
- A two-step code works once. New recovery codes have 16 characters; old ones keep working.

- **Risky carriers need your approval:** `vxlan`, `gre`, `6to4`, `4in6` (not encrypted), `fastlane-raw` and
  `fastlane-spoof` (AUP). New ones stay off until the warning is accepted on each server. Those already in use go on, with
  a request to confirm. `probe` skips them without `-allow-risky`.
- **`frp` and `backhaul`:** new invites with them need this version on the entry too.
- Plans with absurd limits are refused.
- `fastlane invite NAME` refuses a name that is taken. A password typed for `panel-passwd` is not printed again.

### Security
- **A crafted invite could run commands as root on the entry** (v1.2.0 and older): a field of a `golden-gre` carrier went
  into a file that a shell script reads. Every field of an invite is checked now.
- **`backhaul` carried traffic without encryption**, although the README said otherwise, and `frp` did not authenticate
  the exit. New carriers are encrypted by FastLane (Noise NNpsk0); for old ones run `fastlane carriers seal`.
- The Noise carriers change keys every 3 to 6 minutes, so a stolen session key opens minutes of traffic, not all of it.

### Added
- **Try before use.** *Test first* in the panel, and the wizard, measure an invite before anything is saved.
- **Changes with a way back.** Choosing a carrier measures it first and watches it for 8 seconds; *Replace invite* gives an
  exit a new invite. If the new one does not work, the earlier one comes back by itself.
- **Clients of an exit:** `fastlane invite list`, `show NAME` and `revoke NAME`. Revoking also replaces the secrets that a
  carrier shares between clients.
- `fastlane doctor`: checks this server and says what is wrong and what to do.
- `fastlane backup` and `fastlane restore`: encrypted, in the format of the panel's backups.
- `-json` for `status`, `doctor` and `invite list`.
- **Watchdog:** systemd restarts the service when it hangs (needs the unit of `sudo fastlane service`).
- A carrier that breaks again and again is set aside until it has been stable for 10 minutes.
- **Plan profiles:** save a plan under a name and use it when selling the next port.
- Architecture, carriers and troubleshooting in Persian and English.
- `fastlane carriers` to list, approve, revoke and seal carriers; the same approval in the panel.
- The probe, `status` and the panel call a carrier weak or cut when it answers but moves next to no data.
- Setup tests what the kernel can do and says in plain words which module is missing.
- `fastlane update -file ARCHIVE` and `install.sh ARCHIVE`: install without reaching GitHub.
- `fastlane terminal`, `fastlane addon`, `fastlane restore-config`.
- Releases are signed (ECDSA P-256): the installer and the updater refuse a release without a valid signature. The updater
  of v1.2.0 and older checks only the checksum. Releases carry SBOMs and build provenance, and become the latest only after
  they were installed and updated to on clean machines.

### Fixed
- A carrier did not start if another program had its TCP port on a local address only (a proxy on `127.0.0.1:443`). It uses
  the server's own address then.
- Choosing a carrier while another one was down took effect up to 4 seconds after the panel said so.
- One plan with a limit nftables cannot take stopped the rules of every port.
- An exit carrier that found its TCP port in use right after a restart waited 5 seconds; now it takes the port as soon as
  it is free, and names the program that holds it.
- 27 known vulnerabilities reachable from v1.2.0 (Go standard library and modules).
- The API token of another panel was sent before that panel's certificate was known.
- The first packets of a `fastlane` session could be lost if they came just before the other side was ready.
- Archives are unpacked with limits; links, repeated names and paths that leave the target are refused.
- The systemd unit takes rights away from the service. Run `sudo fastlane service` once to get it.
- Two-step sign-in could be replaced from an open session without the password.
- `fastlane update` refreshes the licence texts; `fastlane uninstall` removes `fastlane.prev`.
- Keys and passwords are blanked out in logs.

## v1.2.0 and older

See the [releases](https://github.com/amirhosseintowfighi/tunnel/releases).
