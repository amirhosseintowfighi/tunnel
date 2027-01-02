# Moving from v1.2.0 to the next version

[فارسی](../migration.md)

Tunnels and invites stay the same; the entry and the exit can be updated one after the other.

## Steps

1. On each server:

```bash
sudo fastlane update
```

2. When `fastlane status` and the panel look right, install the new, confined systemd unit (this restarts the service):

```bash
sudo fastlane service
```

3. In the panel, set a password under *Settings, Backup*. Scheduled backups pause without one. It also encrypts the plain
   backups that are still on the server. Files you downloaded earlier, or that went to Telegram, stay plain: delete them.

4. If you need the web terminal, turn on two-step sign-in and run on the entry:

```bash
sudo fastlane terminal on
```

5. Decide about the risky carriers. Those in use go on, with a warning until you confirm. On both servers:

```bash
sudo fastlane carriers
```

Then `sudo fastlane carriers approve vxlan` or `revoke vxlan`. The panel can do it too. See [carriers.md](carriers.md).

6. If you use `frp` or `backhaul`, turn on their encryption. **Update both servers first**, then run this on both. The carrier
   is down between the two commands, and the traffic uses the others:

```bash
sudo fastlane carriers seal backhaul
```

7. Check both servers:

```bash
sudo fastlane doctor
```

## What changes by itself

- About 10 minutes after the new version started, keys and passwords move from `config.json` to `config.secrets.json`
  (encrypted), with the key in `config.secrets.key`. The delay is on purpose: if the update undoes itself, the old version
  can still read the config.
- The stored hash of an API token gets stronger when the token is first used after that. The token stays the same.
- xray, frp and backhaul are downloaded again if you had copied them by hand. If GitHub is blocked, see
  `fastlane addon list` for addresses and checksums, fetch the file elsewhere, copy it over and run
  `sudo fastlane addon install FILE`.
- The Noise carriers change their key every 3 to 6 minutes, also with an exit that is still old.
- After `fastlane service`, systemd restarts the service if it hangs for 3 minutes.
- A carrier that breaks three times in 10 minutes is set aside for a while.

## What does not fit older versions

- A new invite with `frp` or `backhaul` does not work for those two carriers on an entry with v1.2.0; the others do.
- `fastlane probe` skips risky carriers without `-allow-risky`.

## Your own scripts

- `GET /api/backup` no longer gives plain JSON. `POST /api/backup` with `{"pass":"..."}` gives an encrypted file.
- `POST /api/servers` first answers 409 with `pin` for a self-signed certificate; compare it and send it back as `pin`.
- `POST /api/terminal` can only turn it off.
- A script that reads secrets from `config.json` finds `secret:...` after the migration. Writing a plain value there still
  works; FastLane moves it the next time it saves.
- `fastlane invite NAME` refuses a name that is taken; `fastlane invite show NAME` prints its invite again.
- `fastlane status -json` and `fastlane doctor -json` are meant for scripts.

## Going back

```bash
sudo fastlane update -rollback
```

This first writes the secrets back into `config.json`. API tokens used or made since the migration, and new recovery codes, do
not work in v1.2.0. **Copying the old program into place by hand is not enough**: v1.2.0 cannot read separate secrets.

## From v1.4.0 to the next version

Update the exits first, then the entry. All tunnels go on. If you have a `backhaul` tunnel, run this on **both** servers after
that, and restart FastLane there. The tunnel is down between the two, and the traffic uses the others:

```bash
sudo fastlane carriers seal backhaul
```
```bash
sudo systemctl restart fastlane
```

A new invite with `backhaul` does not work for that carrier on an entry with v1.4.0; the others do. Reversed carriers and
the new transports need this version on both servers, and so do links. Before you go back to v1.4.0, remove them: that version does not know them.

**DNS failover.** An old `dns` setting goes on as it is, with two differences: a server counts as down after 3 failures instead of 2, and
the API is also tried through the exit. The configuration file does not change until you save something on the page *DNS*. From then on the
setting is under `dns_plan`, which v1.4.0 does not know: after going back there is no DNS failover until you enter it again.

**Servers without SSH.** v1.4.0 has no agent. Before you go back to it, run `sudo fastlane node leave` on each server, or `fastlane-node.service` keeps
failing (the tunnels work). If the panel itself goes back, save the *Key of the center* first: v1.4.0 drops it the first time it saves settings.
