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
