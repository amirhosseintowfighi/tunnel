# Security

## Reporting a problem
Please do not open a public issue. Use *Security → Report a vulnerability* on GitHub
(https://github.com/amirhosseintowfighi/tunnel/security/advisories/new). Say which version, what an attacker needs, and
how to reproduce it. Do not send invites, keys or a real `config.json`.

## Supported versions
Only the latest release gets fixes. v1.2.0 and older contain known vulnerabilities; see [CHANGELOG.md](CHANGELOG.md).

## Checking a release
```bash
sha256sum -c --ignore-missing SHA256SUMS
gh attestation verify fastlane-vX.Y.Z-linux-amd64.tar.gz --repo amirhosseintowfighi/tunnel
```
Releases with a `SHA256SUMS.sig` are signed with the key in `lane/internal/update/release.pub`:
```bash
openssl base64 -d -A -in SHA256SUMS.sig -out sig && openssl dgst -sha256 -verify release.pub -signature sig SHA256SUMS
```
While that file holds no key, releases are not signed and the checksum is all there is.

## What to expect
What FastLane protects against, and what not: [docs/threat-model.md](docs/threat-model.md) (Persian). In short:
- whoever is root on a server has every key on it;
- `vxlan`, `gre`, `6to4` and `4in6` are **not encrypted**;
- FastLane sends no telemetry. It contacts GitHub (updates, add-ons) and the services you set up yourself.
