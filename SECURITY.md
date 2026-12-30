# Security

[فارسی](SECURITY.fa.md)

## Reporting a problem
Please do not open a public issue. Use *Security → Report a vulnerability* on GitHub
(https://github.com/amirhosseintowfighi/tunnel/security/advisories/new). Say which version, what an attacker needs, and
how to reproduce it. Do not send invites, keys or a real `config.json`.

## Supported versions
Only the latest release gets fixes. **v1.2.0 and older let a crafted invite run commands as root on the
entry server**, and contain other known vulnerabilities; see [CHANGELOG.md](CHANGELOG.md).

## Checking a release
```bash
sha256sum -c --ignore-missing SHA256SUMS
gh attestation verify install.sh --repo amirhosseintowfighi/tunnel
gh attestation verify fastlane-vX.Y.Z-linux-amd64.tar.gz --repo amirhosseintowfighi/tunnel
```
`SHA256SUMS` covers `install.sh` and the SBOMs too. Releases with a `SHA256SUMS.sig` are signed with the key in `lane/internal/update/release.pub`:
```bash
openssl base64 -d -A -in SHA256SUMS.sig -out sig && openssl dgst -sha256 -verify release.pub -signature sig SHA256SUMS
```
Releases before v1.3.0 are not signed; the checksum is all they have.

## What to expect
What FastLane protects against, and what not: [docs/en/threat-model.md](docs/en/threat-model.md). In short:
- whoever is root on a server has every key on it;
- `vxlan`, `gre`, `6to4` and `4in6` are **not encrypted**, nor is a `backhaul` carrier made with v1.2.0 or older until it
  is sealed; carriers like these run only once you approved them;
- FastLane sends no telemetry. It contacts GitHub (updates, add-ons) and the services you set up yourself.
