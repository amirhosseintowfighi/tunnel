# Troubleshooting

[فارسی](../troubleshooting.md)

Run this first, on both servers. It says what is wrong and what to do; it prints no keys or passwords:

```bash
sudo fastlane doctor
```

Then the carriers on the entry, and the log:

```bash
sudo fastlane status
```
```bash
journalctl -u fastlane -n 100 --no-pager
```

## No carrier connects

1. `fastlane doctor` on the **exit**: does the service run, do the ports answer?
2. Does the firewall of the exit's provider (in the provider's own panel) let the ports in? doctor cannot see that from inside.
3. In the panel of the entry: *Add exit, Test first*, or `sudo fastlane probe`. Read the reasons.
4. Is the same invite in use on another server? An invite is for one server; `sudo fastlane invite NAME` makes another.

## Messages

| Message | Meaning and remedy |
|---|---|
| `server returned decoy (bad secret?)` | the exit does not know this invite any more. Get a new one and use *Replace invite* in the panel |
| `Alert Fatal: BadCertificate` | the same, for the fastlane carriers |
| `invite is incomplete` | the text `FL2:...` was not copied whole |
| `no carrier of the new invite came up; the old one is back` | the new invite did not work and the old one is in use again; nothing is broken |
| `... was not switched to` | the carrier you chose was measured and does not work; the traffic did not move |
| `broke several times in a row` | the carrier is shaky and set aside for now; turn it off if it stays so |
| `watchdog: ... systemd restarts the service` | a part of the service hangs; report the log lines before it |
| `port 443 is in use` | another program has the port; the line names it |
| `this kernel has no ... module` | the kernel cannot do this carrier; choose another |
| `the unit is of an older version` | `sudo fastlane service` |

## It is slow

- In the panel: *Speed test, Compare all tunnels*. If all are slow, it is the path or the server, not a carrier.
- In the panel: *Diagnose* shows loss, the largest packet, and the clock difference.
- Is one CPU core near 100%? Choose a lighter carrier (table in [validation.md](../validation.md)).

## Back to a state that worked

| Problem | Command |
|---|---|
| the new version misbehaves | `sudo fastlane update -rollback` |
| setup spoiled the config | `sudo fastlane restore-config` |
| from a backup | `sudo fastlane restore FILE` |
| panel password forgotten | `sudo fastlane panel-passwd`, then `sudo systemctl restart fastlane` |

Before any large change: `sudo fastlane backup -o fastlane.backup`, and copy the file to another machine.

## Reporting a problem

The output of `fastlane version` and `fastlane doctor` and the last log lines are enough. Never send an invite, `config.json` or
`config.secrets.*`. Report security problems in private: [SECURITY.md](../../SECURITY.md).
