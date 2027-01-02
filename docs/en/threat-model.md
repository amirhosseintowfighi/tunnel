# Threat model

[فارسی](../threat-model.md)

As of phase 3, 2026-12-27. This describes the code as it is, not a goal. Identifiers like G5 refer to [plan.md](../plan.md) (Persian).

## What is worth protecting

| Asset | Where | If it leaks |
|---|---|---|
| tunnel keys, invites | `config.secrets.json` (AES-256-GCM, 0600), the text of an invite | connecting as the client; posing as the exit |
| panel password | bcrypt in `config.json` | offline guessing, realistic only for a weak password |
| TOTP, bot token, webhook, backup password, tokens of DNS providers and other panels, keys of signed DNS messages | `config.secrets.json`, encrypted; key in `config.secrets.key` | direct misuse of that service |
| API tokens of the panel | HMAC with a pepper; the token itself is 192 random bits | the hash alone is of no use |
| recovery codes | HMAC with a pepper, 80 bits. Codes from before phase 1 stay 40 bits with SHA-256 until made anew | new: the hash is of no use. Old: can be broken |
| the users' traffic | on the way | depends on the carrier, see below |

## Attackers

| Attacker | Can | Defence | What remains |
|---|---|---|---|
| a censor on the path | watch, cut, change, probe actively | encryption and pinning; several carriers with automatic switching; a decoy site in web-tls | recognition by statistics and shape. DNS and ICMP change the form of the traffic, they do not hide that there is some |
| someone on the internet facing the panel | guess passwords, CSRF, hostile requests | lock-out, also for many guesses at the same moment, TOTP, secret path, SameSite=Strict, the X-FastLane header, body limits, CSP | a self-signed certificate on the first visit; the CSP still has `style-src 'unsafe-inline'` |
| a panel administrator, or a stolen session | whatever the panel can | viewer role, token scopes, activity log | the terminal can be turned on only on the server and asks for the password and a fresh code. An administrator still controls the traffic |
| a local user of the server | read files and the process list | mode 0600 | the service is root, in a confined unit; khaymali gets its key in the environment, which only root can read |
| someone with a backup | read the file | always AES-GCM with scrypt | weak passwords; plain backups downloaded before phase 1 |
| the supply chain | swap a release, an Action or a helper program | SHA256SUMS; ECDSA signature with the key inside the program; pinned checksums of add-ons, checked before every start; pinned Actions | releases before v1.3.0 are not signed. The first installation trusts install.sh itself |
| someone between the panel and an SSH server | take the root password, run commands | the host key is shown before anything else, then pinned; the password is sent once and only after that; a change of address checks host key and machine id | an administrator who does not compare it |
| an SSH server that was broken into | send the panel hostile output | output is limited, has no control characters and is only shown as text; no file comes from the server | the status it reports may be a lie |
| root on the panel's server | the panel's SSH key | encrypted in the config; the API never gives out the private key and runs only a few fixed tasks and signed releases; tokens and viewers have no access | **root on the panel's server is root on every server added over SSH** |
| a panel administrator or a stolen session, through *Repair* | run commands of their own as root | only the names of a few fixed repairs are taken, without parameters; administrators only, confirmed, in the activity log and `repair.log`; not for API tokens and viewers | can restart the service and cut it for some seconds |
| An entry that was taken over, while `real-ip` is on at the exit | Claims any client IP to services of the exit | Off by default and only switched on at the exit; private, loopback and the exit's own addresses are refused; nothing with a foreign source goes on to the internet; requests are signed over a one-time number | **The exit trusts the address the entry gives.** Access by IP in a service is only as good as the entry |
| An entry that was taken over, while `manage` is on at the exit | Changes the exit's tunnels, tests ports | Off by default and only switched on at the exit; five fixed commands, no shell and no files; signature and one-time number; only inside an encrypted carrier; all of it in the exit's log | **It can change or cut the carriers for every entry of that exit** and sees their keys. Leave it off when others use the exit too |
| Someone on the internet, when a port has IPv6 | Reach a service or an internal network of the exit over the IPv6 link | The link is only inside the encrypted tunnel; the exit takes only the addresses of that entry and sends nothing to private networks; off by default | IPv6 forwarding is switched on at both servers; the firewall you had must be right for IPv6 too |
| Someone on the internet, when GRE, ESP or ping is forwarded | Use the entry as a relay | Only from networks that the administrator named (IPv4 up to /8, IPv6 up to /16); the rest reaches the server itself, as before; only to that one exit; a closed list of protocols; of ICMP only pings; off by default, with a warning to accept, not with an API token, in the audit log | These protocols do not prove who sent a packet: **a forged source from the same network is let through.** Security is up to the VPN service; GRE, and L2TP without IPsec, are not encrypted |
| Someone who reaches a PROXY v2 service directly | Sends a made-up header | The panel says to let the service listen on `127.0.0.1` only | FastLane cannot check or force this |
| someone between two FastLane panels | MITM at the first connection | the fingerprint is shown before a token is sent, then pinned | an administrator who does not compare it |

## Secrets: what the encryption does and does not do

The key `config.secrets.key` is on the same server next to the encrypted file, because the service must start without a person.

- It **protects** a config that is copied, printed or sent to someone, and a copy that took only one of the two files.
- It **does not protect** from root on that server, or from someone who has both files or the whole disk.
- After going back to v1.2.0 the secrets are readable in `config.json` (0600) again.

## Limits of the systemd unit

The service cannot write to `/usr` or `/etc` (except its own directory) and has no spare capabilities, and
system calls for mounts, clocks, swap, raw I/O and debugging are refused. But it is root, and it
leaves the confinement through `systemd-run` for updates and the terminal. The unit contains mistakes of the program, not an
attacker who runs code of their choice inside it.

## Carriers

| Carrier | Encryption | Who is on the other side |
|---|---|---|
| fastlane, -dns, -icmp, -raw, -spoof | DTLS 1.2 | certificates pinned on both sides |
| noise-dns, noise-icmp | Noise IK with a replay window; a new key every 3 to 6 minutes, the old one wiped after 15 seconds | public key |
| sayeh, sayeh-dns | WireGuard | public key |
| web-tls | TLS that looks like Chrome | pinned server certificate and an HMAC cookie |
| web-wss | TLS 1.3 that looks like Chrome, WebSocket inside | pinned server certificate, a secret path and an HMAC cookie; one secret for all clients |
| ssh | SSH | pinned host key |
| frp (made after v1.2.0, or sealed); backhaul made or sealed with the version after v1.4.0 | Noise NNpsk0 inside the helper program; for backhaul also around it | the shared secret of the invite |
| backhaul sealed with v1.3.0 or v1.4.0 | the same Noise inside, but the program sends its secret in plain text | **whoever listened on the path can pose as either side**; seal it again |
| frp, xray, backhaul, reversed | the same; for xray also Noise inside | see below |
| frp and backhaul with `wss` or `wssmux` | the same Noise, inside TLS that looks like Chrome | the shared secret of the invite, plus a pinned certificate and an HMAC cookie |
| xray with `ws`, `httpupgrade`, `xhttp`, `grpc` | TLS, plus FastLane's own Noise inside | a pinned certificate; **through a CDN only the CDN's certificate**, so the CDN sees the id and the path of the carrier |
| an old frp, not sealed | frp's own | **the server is not authenticated** |
| **an old backhaul, not sealed** | **none** (shown by listening in) | only a token |
| ipsec-udp, -esp, -fou, -moi | ESP with AES-256-GCM in the kernel, replay window of 1024 and extended sequence numbers; new keys every hour from Noise NNpsk0, also after every restart. What was recorded earlier stays unreadable if the secret leaks later | shared secret of the invite: whoever has it can pose as either side |
| golden-gre | XChaCha20-Poly1305 | shared secret; no replay window |
| xray, lightway, khaymali | helper program | as in that project; not examined here |
| link-gre, link-6to4, link-4in6 | none of their own; they carry only engines that encrypt | none. Someone on the path can inject packets, but reaches only the engines' ports, which are public anyway, or break the link (then `auto` takes the public address) |
| link-wss | as web-wss | as web-wss |
| **vxlan, gre, 6to4, 4in6** | **none** | **none**; anyone on the path can read and inject |

Carriers without encryption, raw and spoof do not start until an administrator accepted the warning on **that** server. An
invite cannot accept anything for its receiver, nor can an API token. An approval is tied to the kind of risk: if that changes,
FastLane asks again. More: [carriers.md](carriers.md).

Forwarding GRE, ESP and ping sends traffic of others with your server's IP. Name only your own clients' networks, and check the
terms (AUP) of your provider.

## Reversed carriers: a port open on the entry

- FastLane has the port, limits the connections per address and in all, and passes them on to a helper program on loopback.
- The keys for it are in the invite of that exit only. With them one can take the place of that exit's end, or keep it from
  connecting. One cannot use the entry as a proxy or reach its other ports; the tests try this with stolen keys.
- To a stranger, the port of `xray` shows the borrowed site. That of `frp` can be recognised as frp. That of `backhaul` says nothing.
- The exit cannot tell the entry to connect anywhere: both ends are fixed.

## DNS failover

- A token is encrypted in `config.secrets.json` and never comes back from the API, nor does it appear in logs, errors or the history. Give it
  rights for one domain only: whoever has root on the entry can use it.
- When a request goes through the exit, TLS ends at the provider and its certificate is checked as usual. The exit learns that you
  use this provider, and when. It can block the request, not read or change it.
- The exit connects for the entry only to two fixed names on port 443, and never to an internal address. It cannot be used as a proxy.
- `POST /hook/dns` of the panel needs no login but a signature with a key of its own. With a stolen key one can only move the records of
  that sender between the addresses that are written down there. Wrong signatures count towards the lock of the login.

## Servers that connect to the panel

- Both sides are checked by pinned keys in TLS 1.3, without a public authority. The certificate for servers is shown only under a random name that the
  token holds, so a scanner does not see that a panel looks after servers. Requests without a known key get no answer but a refusal.
- A token is a secret for an hour: whoever uses it first joins in place of your server. The name then shows as joined and your own join fails; revoke it and make a new token.
  Wrong tokens count towards a lock per address.
- The panel sends names of operations with checked fields, never commands. The server checks fields, permission, age and id again. A panel
  that is broken into can do what you allowed and nothing else, but with `backup` or `tunnels` that is enough to read or redirect traffic.
- The agent runs as root, because it installs releases and restarts services. Releases need the owner's signature, whoever passes them on.
- A server can only speak for itself. What it says (log, names, errors) is shown as text, with limits for size and rate.
- The key of the center is encrypted in `config.secrets.json`. With it, and with the address, somebody can take the panel's place. Keep an exported file and its password apart.

## Invites are untrusted input

An invite comes from someone else, and its values reach config files, arguments of programs and scripts. Up to v1.2.0 they were
not checked, and the `wire` of a golden-gre carrier ended up in a file run by a shell: **commands as root on the entry**. Now every
field has a list of values or a pattern, and is fuzzed. What remains: whoever gave you the invite runs the exit and can see your
traffic.

## When an invite leaks

`sudo fastlane invite revoke NAME` on the exit removes the client's key. `web-tls`, `web-wss`, `golden-gre`, `ipsec-*`, `lightway`, `xray`, `frp`
and `backhaul` have one secret for all clients; it is replaced, and the other clients need a new invite for these carriers. `vxlan`,
`gre`, `6to4` and `4in6` have no secret to revoke and can only be turned off. If the exit itself was broken into, revoking is not
enough: set it up anew.

## Availability

The watchdog restarts a service that hangs, but does not recognise one that is wrong yet alive. Someone on the path can always cut
every carrier. A flood of logins from many addresses can slow down signing in, but not the tunnels or those who are signed in.

## Out of scope

- An attacker with root on a server.
- Hiding that the two servers talk to each other.
- The security of the users' own programs, such as a v2ray panel behind the tunnel.
