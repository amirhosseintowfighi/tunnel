package main

import (
	"os"
	"strings"
	"time"

	"lane/internal/backup"
	"lane/internal/config"
	"lane/internal/ops"
	"lane/internal/ui"
)

// backupPass takes the password from a file or asks for it. It is never an
// argument: every user of the server could read it in the process list.
func backupPass(file string, twice bool) string {
	if file != "" {
		b, err := os.ReadFile(file)
		if err != nil {
			die("%v", err)
		}
		return strings.TrimRight(string(b), "\r\n")
	}
	p := ui.AskSecret("Backup password")
	if twice && ui.AskSecret("The same password again") != p {
		die("the two passwords differ")
	}
	return p
}

// cmdBackup writes an encrypted copy of the configuration.
func cmdBackup(args []string) {
	fs, cp := cfgFlag("backup", args)
	out := fs.String("o", "", "file to write (default: fastlane-backup-DATE.json.enc in this directory)")
	pf := fs.String("pass-file", "", "read the password from this file instead of asking")
	fs.Parse(args)
	f, err := config.Load(*cp)
	if err != nil {
		die("%v", err)
	}
	pass := backupPass(*pf, true)
	if len(pass) < backup.MinPass {
		die("use at least %d characters: a backup holds every key and password of this server", backup.MinPass)
	}
	b, err := backup.Encrypt(backup.Plain(*f, version), pass)
	if err != nil {
		die("%v", err)
	}
	name := *out
	if name == "" {
		name = "fastlane-backup-" + time.Now().Format("20060102-150405") + ".json.enc"
	}
	w, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		die("%v", err)
	}
	_, err = w.Write(b)
	if e := w.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(name)
		die("%v", err)
	}
	ui.OK("%s: the configuration of this %s server, encrypted", name, f.Role)
	ui.Info("without the password nobody can open it, you included; to go back to it: fastlane restore %s", name)
}

// cmdRestore puts the configuration from a backup in place.
func cmdRestore(args []string) {
	names, args := leading(args)
	fs, cp := cfgFlag("restore", args)
	pf := fs.String("pass-file", "", "read the password from this file instead of asking")
	yes := fs.Bool("y", false, "don't ask")
	fs.Parse(args)
	if names = append(names, fs.Args()...); len(names) != 1 {
		die("usage: fastlane restore FILE [-c config] [-pass-file FILE] [-y]")
	}
	raw, err := os.ReadFile(names[0])
	if err != nil {
		die("%v", err)
	}
	pass := ""
	if backup.IsEncrypted(raw) {
		pass = backupPass(*pf, false)
	}
	cur, err := config.Load(*cp)
	if err != nil && !os.IsNotExist(err) {
		ui.Warn("the current config cannot be read (%v)", err)
	}
	schema := config.SchemaSecrets
	if cur != nil {
		schema = cur.Schema
	}
	f, err := backup.Open(raw, pass, schema)
	if err != nil {
		die("%v", err)
	}
	if f.Role == "entry" {
		ui.Info("an entry with %d exits and %d forwarded ports", len(f.Client.Exits), len(f.Client.Forwards))
	} else {
		ui.Info("exit %s with %d carriers and %d clients", f.Server.Host, len(f.Server.Carriers), len(f.Server.Clients))
	}
	if cur != nil && cur.Role != f.Role {
		ui.Warn("this server is an %s now; the backup is of an %s", cur.Role, f.Role)
	}
	if !*yes && !ui.Confirm("Replace the configuration of this server with it?", false) {
		ui.Info("nothing changed")
		return
	}
	if cur != nil {
		backupConfig(*cp)
	}
	if err := os.MkdirAll(dirOf(*cp), 0o755); err != nil {
		die("%v", err)
	}
	if err := f.Save(*cp); err != nil {
		die("%v", err)
	}
	ui.OK("restored")
	if ops.IsRoot() {
		apply("restart", *cp)
	}
}
