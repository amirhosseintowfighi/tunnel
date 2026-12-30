package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"lane/internal/config"
	"lane/internal/fsafe"
	"lane/internal/ui"
	"lane/internal/update"
)

// unitText is the systemd unit. FastLane runs as root, because it makes network
// devices, routes and firewall rules; the unit takes away what it never needs.
// The network settings in /proc/sys and kernel modules must stay reachable.
func unitText(exe, cfg string) string {
	return fmt.Sprintf(`[Unit]
Description=FastLane tunnel manager
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=%s run -c %s
ExecReload=/bin/kill -HUP $MAINPID
Restart=always
RestartSec=3
# FastLane turns on the watchdog itself, see cmd/fastlane/watchdog.go
NotifyAccess=main
LimitNOFILE=65536

NoNewPrivileges=yes
CapabilityBoundingSet=CAP_NET_ADMIN CAP_NET_RAW CAP_NET_BIND_SERVICE CAP_SYS_MODULE CAP_KILL CAP_CHOWN CAP_FOWNER CAP_DAC_OVERRIDE
ProtectSystem=full
ReadWritePaths=%s %s /etc/golden-gre
ProtectHome=read-only
PrivateTmp=yes
ProtectClock=yes
ProtectHostname=yes
ProtectKernelLogs=yes
ProtectControlGroups=yes
RestrictNamespaces=yes
RestrictRealtime=yes
RestrictSUIDSGID=yes
LockPersonality=yes
SystemCallArchitectures=native
RestrictAddressFamilies=AF_UNIX AF_INET AF_INET6 AF_NETLINK AF_PACKET
KeyringMode=private
SystemCallFilter=~@clock @cpu-emulation @debug @mount @obsolete @raw-io @reboot @swap
SystemCallErrorNumber=EPERM

[Install]
WantedBy=multi-user.target
`, exe, cfg, filepath.Dir(cfg), filepath.Dir(update.LibDir))
}

func installService(path string) {
	if err := putService(path); err != nil {
		ui.Fail("%v", err)
		return
	}
	ui.OK("fastlane.service installed and started (journalctl -u fastlane -f)")
}

func putService(path string) error {
	exe, _ := os.Executable()
	if p, err := filepath.Abs(path); err == nil {
		path = p // the service does not run in this directory
	}
	// systemd refuses to start a unit whose writable paths are missing
	for _, d := range []string{update.LibDir, "/etc/golden-gre"} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	return putUnit(unitPath, unitText(exe, path))
}

// The tests have a systemctl of their own.
var (
	systemctl = func(args ...string) error {
		if out, err := exec.Command("systemctl", args...).CombinedOutput(); err != nil {
			return fmt.Errorf("systemctl %s: %v %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	healthy = func() error { return update.Healthy("fastlane", 4*time.Second, 30*time.Second) }
)

// putUnit installs the unit and starts the service. If systemd does not take it,
// or the service does not stay up with a unit that is new to this server while
// it did with the one before, the server is as it was.
func putUnit(path, text string) error {
	old, err := os.ReadFile(path)
	had := err == nil
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	wasOn, wasUp := had && systemctl("is-enabled", "--quiet", "fastlane") == nil, had && systemctl("is-active", "--quiet", "fastlane") == nil
	if err := fsafe.Write(path, []byte(text), 0o644); err != nil {
		return fmt.Errorf("cannot write unit: %w", err)
	}
	for _, a := range [][]string{{"daemon-reload"}, {"enable", "fastlane"}, {"restart", "fastlane"}} {
		if err = systemctl(a...); err != nil {
			break
		}
	}
	if err == nil {
		if err = healthy(); err == nil {
			return nil
		}
		if !wasUp || string(old) == text { // the unit is not what is wrong
			return fmt.Errorf("the service is installed, but %w: journalctl -u fastlane -n 50", err)
		}
	}
	var bad error
	undo := func(e error) { bad = errors.Join(bad, e) }
	if !wasOn {
		systemctl("disable", "fastlane")
	}
	if had {
		undo(fsafe.Write(path, old, 0o644))
	} else {
		systemctl("stop", "fastlane")
		undo(os.Remove(path))
	}
	undo(systemctl("daemon-reload"))
	if wasUp {
		undo(systemctl("restart", "fastlane"))
	}
	if bad != nil {
		return fmt.Errorf("%w; and going back failed: %v", err, bad)
	}
	return fmt.Errorf("%w (the service is as it was before)", err)
}

var unitCfg = regexp.MustCompile(`(?m)^ExecStart=.* run -c (\S+)`)

// serviceConfig is the config file the service runs with.
func serviceConfig() string {
	if b, err := os.ReadFile(unitPath); err == nil {
		if m := unitCfg.FindSubmatch(b); m != nil {
			return string(m[1])
		}
	}
	return defaultConfig
}

// plainFor writes the secrets back into the config when the program at bin is
// of a version that cannot read them from their own file (up to v1.2.0).
func plainFor(bin string, logf func(string, ...any)) error {
	out, _ := exec.Command(bin, "config-schema").Output()
	if strings.TrimSpace(string(out)) == fmt.Sprint(config.SchemaSecrets) {
		return nil
	}
	cfg := serviceConfig()
	f, err := config.Load(cfg)
	if os.IsNotExist(err) || err == nil && f.Schema < config.SchemaSecrets {
		return nil
	}
	if err != nil {
		return err
	}
	logf("that version keeps secrets in %s itself: writing them back; API tokens and recovery codes made since then stop working", cfg)
	return config.Plain(cfg)
}
