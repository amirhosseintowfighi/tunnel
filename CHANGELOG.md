# Changelog

## Unreleased

Security release. Read [docs/migration.md](docs/migration.md) before updating from v1.2.0 or older.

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

### Added
- `fastlane update -file ARCHIVE` and `install.sh ARCHIVE`: install without reaching GitHub.
- `fastlane terminal`, `fastlane addon`, `fastlane restore-config`.
- Releases can be signed (ECDSA P-256): as soon as the release key is in the repository, the installer and the updater
  refuse a release without a valid signature. Releases carry SBOMs and build provenance.

### Fixed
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
