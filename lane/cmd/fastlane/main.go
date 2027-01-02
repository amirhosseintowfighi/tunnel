// FastLane: multi-carrier tunnel manager.
//
//	fastlane            interactive setup wizard
//	fastlane run        run the configured exit server or entry supervisor
//	fastlane probe      measure every carrier once (use --invite on a test machine)
//	fastlane status     show what the supervisor is doing
//	fastlane invite     create another client invite on an exit
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"lane/internal/config"
	"lane/internal/ui"
)

// version is set at release build time (-X main.version=...).
var version = "dev"

const defaultConfig = "/etc/fastlane/config.json"
const statusDir = "/run/fastlane"

func usage() {
	fmt.Print(`FastLane - multi-carrier tunnel manager

  fastlane [setup]                      interactive wizard (exit server / entry / tester)
  fastlane run    [-c config]           run exit server or entry supervisor (systemd uses this)
  fastlane probe  [-c config | --invite FL2:... ] [--isp NAME] [--out report.json] [-allow-risky]
  fastlane status [-json]               show active carrier, speeds, switches
  fastlane doctor [-json] [-c config]   check this server and say what is wrong; changes nothing
  fastlane repair [-y] [-only NAME,...] [-dry-run]   repair what the doctor finds and can be repaired safely; asks first
  fastlane invite NAME [-c config]      (exit) add another client, print its invite
  fastlane invite list [-json] | show NAME | revoke NAME   (exit) the clients; a revoked one cannot connect any more
  fastlane backup [-o FILE] [-pass-file FILE]   save the configuration, encrypted with a password
  fastlane restore FILE [-pass-file FILE] [-y]  put it back (the current one is kept: restore-config)
  fastlane service [-c config]          install + start the systemd unit
  fastlane panel-passwd [-c config]     (entry) set / reset the web panel password
  fastlane update [-version vX.Y.Z] [-y]  install a release (signature and SHA256SUMS checked); rolls back if it does not stay up
  fastlane update -file fastlane-vX.Y.Z-linux-ARCH.tar.gz   the same from a copied file (SHA256SUMS[.sig] next to it)
  fastlane update -rollback             put back the version kept by the last update
  fastlane terminal on [-for 24h]|off   (entry) allow the panel's web terminal, a root shell (default: off)
  fastlane carriers [-c config]         list the carriers and which of them need an approval
  fastlane carriers approve|revoke NAME... [-exit NAME]   accept the warning of a risky carrier, or turn it off
  fastlane carriers way ENGINE LINK|off [auto|gre|public] [-exit NAME]   (entry) send frp, backhaul or xray through a link
  fastlane carriers seal NAME           protect an frp or backhaul carrier made by an earlier version (run it on both servers)
  fastlane dns [-n 10]                  (entry) the records of the DNS failover, their targets and what changed
  fastlane real-ip [on|off] [-c config]   (exit) let the services here see the clients' own addresses (default: off)
  fastlane manage [on|off] [-c config]    (exit) let the entry's panel change the tunnels of this exit (default: off)
  fastlane node join|status|allow|move|leave   let another panel look after this server; it connects there by itself, no SSH
  fastlane addon list|fetch|install FILE   programs of the xray, frp and backhaul carriers
  fastlane restore-config [-c config]   go back to the config that setup replaced
  fastlane spoof-scan send|recv ...     find source addresses the path lets through (for the spoof carrier)
  fastlane sni-scan [hosts...] [-f file] [-ok]  test hosts for use as the xray carrier's Reality SNI
  fastlane uninstall [-y] [-keep-config]  remove FastLane from this server
  fastlane version
`)
}

func main() {
	cmd := "setup"
	args := os.Args[1:]
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}
	log.SetFlags(log.Ltime)
	log.SetOutput(config.RedactWriter(os.Stderr))
	switch cmd {
	case "setup":
		wizard(args)
	case "run":
		cmdRun(args)
	case "probe":
		cmdProbe(args)
	case "status":
		cmdStatus(args)
	case "doctor":
		cmdDoctor(args)
	case "repair":
		cmdRepair(args)
	case "backup":
		cmdBackup(args)
	case "restore":
		cmdRestore(args)
	case "invite":
		cmdInvite(args)
	case "panel-passwd":
		cmdPanelPasswd(args)
	case "service":
		cmdService(args)
	case "uninstall":
		cmdUninstall(args)
	case "update":
		cmdUpdate(args)
	case "terminal":
		cmdTerminal(args)
	case "addon":
		cmdAddon(args)
	case "real-ip":
		cmdRealIP(args)
	case "manage":
		cmdManage(args)
	case "node":
		cmdNode(args)
	case "carriers":
		cmdCarriers(args)
	case "dns":
		cmdDNS(args)
	case "restore-config":
		cmdRestoreConfig(args)
	case "config-schema": // asked by the updater, see plainFor
		fmt.Println(config.SchemaSecrets)
	case "spoof-scan":
		cmdSpoofScan(args)
	case "sni-scan":
		cmdSNIScan(args)
	case "version", "--version":
		fmt.Println("fastlane", version)
	case "help", "-h", "--help":
		usage()
	default:
		usage()
		os.Exit(2)
	}
}

func sigctx() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

func die(f string, a ...any) {
	ui.Fail(f, a...)
	os.Exit(1)
}
