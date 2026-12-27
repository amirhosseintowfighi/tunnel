package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"lane/internal/config"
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

[Install]
WantedBy=multi-user.target
`, exe, cfg, filepath.Dir(cfg), filepath.Dir(update.LibDir))
}

func installService(path string) {
	exe, _ := os.Executable()
	if p, err := filepath.Abs(path); err == nil {
		path = p // the service does not run in this directory
	}
	// systemd refuses to start a unit whose writable paths are missing
	for _, d := range []string{update.LibDir, "/etc/golden-gre"} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			ui.Fail("%v", err)
			return
		}
	}
	if err := os.WriteFile(unitPath, []byte(unitText(exe, path)), 0o644); err != nil {
		ui.Fail("cannot write unit: %v", err)
		return
	}
	for _, a := range [][]string{{"daemon-reload"}, {"enable", "fastlane"}, {"restart", "fastlane"}} {
		if out, err := exec.Command("systemctl", a...).CombinedOutput(); err != nil {
			ui.Fail("systemctl %s: %v %s", strings.Join(a, " "), err, strings.TrimSpace(string(out)))
			return
		}
	}
	ui.OK("fastlane.service installed and started (journalctl -u fastlane -f)")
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
