# Risky carriers and acceptable use (AUP)

[فارسی](../carriers.md)

Most carriers are encrypted and authenticate the other server. The six below stay off until the administrator of **both**
servers accepts their warning.

| Carrier | Risk | When it fits |
|---|---|---|
| `vxlan`, `gre`, `6to4`, `4in6` | **No encryption.** Anyone on the path can read the traffic and inject packets | only if the traffic inside is encrypted itself (VLESS+Reality, WireGuard) |
| `fastlane-raw` | hand-made TCP packets without a real connection. A data centre's abuse detection may take them for a scan or an attack | after reading the AUP of both providers |
| `fastlane-spoof` | **a forged source address.** Forbidden nearly everywhere; it can cost you the server or the account, and is illegal in some countries | only with the permission of both providers and with addresses you are entitled to use |

`frp` and `backhaul` carriers made with v1.2.0 or older belong to this group, too, until they are sealed.

## Approve and revoke

```bash
sudo fastlane carriers
```
```bash
sudo fastlane carriers approve vxlan
```
```bash
sudo fastlane carriers revoke vxlan
```

- Each server has its own approval. An invite cannot accept anything for you, nor can an API token.
- In the panel: the details of an exit, next to the carrier.
- `fastlane probe` skips these carriers without `-allow-risky`.
- The panel's activity log shows who approved what and when.

## ICMP and DNS

These carriers are encrypted and need no approval, but a lot of ping or DNS traffic can draw a provider's attention, too. If
you get a complaint, choose another carrier. Following the law and the provider's rules is up to the administrator.

## CDN

`xray` with `ws`, `httpupgrade`, `xhttp` or `grpc` can go through a CDN. It needs no approval, but many CDNs forbid traffic that is
not a web site, on their free plan or altogether, and may close the domain or the account. Read their terms, and use a domain that
you can afford to lose.

## Links

`link-gre`, `link-6to4`, `link-4in6` and `link-wss` need no approval: no user's traffic goes through them directly, only `frp`, `backhaul` and
`xray`, which encrypt it themselves ([details](phase6.md#h19-what-was-built)). But GRE and protocol 41 are plainly visible, and some providers
forbid or block IP tunnels. Read the AUP of both first.

## IPsec

`ipsec-udp`, `ipsec-esp`, `ipsec-fou` and `ipsec-moi` are encrypted and need no approval. The kernel encrypts and forwards the
packets; FastLane agrees on the keys and sets the kernel up.

| | On the wire | Behind a NAT |
|---|---|---|
| `ipsec-udp` | ESP in UDP | yes (tested) |
| `ipsec-esp` | IP protocol 50 | depends on the NAT; not tested |
| `ipsec-fou` | ESP in GRE in UDP, port + 1 | no |
| `ipsec-moi` | ESP in MPLS, IP protocol 137 | no |

- **Keys.** Every session has new random keys and SPIs, from a Noise handshake that both sides can only do with the shared
  secret of the invite. They change every hour; the old ones can be received for another 20 seconds, so nothing is lost.
- **Setup is all or nothing.** If a step fails, the steps before it are undone and the log names the one that failed.
- **It is visible.** The handshake and ESP look like what they are. For a filter that lets only DNS or ICMP pass, use the
  carriers made for that.
- **One IPIP tunnel** between the same two servers is all the kernel allows. If you have one of your own, `ipsec-moi` cannot run.
- `ipsec-moi` sets three sysctls and leaves them set when it stops: `net.mpls.platform_labels`, `net.ipv4.conf.lo.rp_filter=2`
  and `net.mpls.conf.<its device>.input`.
- An exit that was set up before has no such carriers. To get them, set the exit up again and give the entry the new invite.

By hand, to see what is there (this prints the keys, do not share it): `ip xfrm state`; without keys: `ip xfrm policy`.
