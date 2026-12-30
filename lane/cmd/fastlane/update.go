package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"lane/internal/safehttp"

	"lane/internal/update"
)

// cmdUpdate installs the latest (or a given) release, restarts the service,
// and puts the old version back if the new one does not stay up.
func cmdUpdate(args []string) {
	fs := flag.NewFlagSet("update", flag.ExitOnError)
	ver := fs.String("version", "", "release to install, like v1.1.0 (default: the latest)")
	yes := fs.Bool("y", false, "do not ask")
	force := fs.Bool("force", false, "install even if it is the version running now")
	logPath := fs.String("log", "", "also append progress to this file")
	file := fs.String("file", "", "install this release archive instead of downloading one (SHA256SUMS and SHA256SUMS.sig must lie next to it)")
	rollback := fs.Bool("rollback", false, "put back the version kept by the last update")
	fs.Parse(args)

	var lf io.Writer = io.Discard
	if *logPath != "" {
		if f, err := os.OpenFile(*logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
			defer f.Close()
			lf = f
		}
	}
	logf := func(f string, a ...any) {
		line := time.Now().Format("15:04:05 ") + fmt.Sprintf(f, a...)
		fmt.Println(line)
		fmt.Fprintln(lf, line)
	}
	fail := func(f string, a ...any) {
		logf("FAILED: "+f, a...)
		os.Exit(1)
	}
	if os.Geteuid() != 0 {
		fail("run as root")
	}
	bin, err := os.Executable()
	if err != nil {
		fail("%v", err)
	}
	if p, err := filepath.EvalSymlinks(bin); err == nil {
		bin = p
	}
	// A service that runs but does not start at boot is a service all the same.
	service := systemctl("is-enabled", "--quiet", "fastlane") == nil || systemctl("is-active", "--quiet", "fastlane") == nil

	if *rollback {
		undo := func() error {
			for _, p := range append([]string{bin}, globPrev(update.LibDir)...) {
				if _, err := os.Stat(p + ".prev"); err == nil {
					if err := os.Rename(p+".prev", p); err != nil {
						return err
					}
				}
			}
			return nil
		}
		prev, err := update.CheckPrev(bin)
		if err != nil {
			fail("%v", err)
		}
		if service {
			exec.Command("systemctl", "stop", "fastlane").Run() // it may write the config
		}
		if err := plainFor(bin+".prev", logf); err != nil {
			fail("%v", err)
		}
		if err := undo(); err != nil {
			fail("%v", err)
		}
		logf("earlier version %s back in place", prev)
		if service {
			exec.Command("systemctl", "restart", "fastlane").Run()
			logf("service restarted")
		}
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()
	c := &http.Client{Timeout: 50 * time.Minute, CheckRedirect: safehttp.Redirects(5)} // the link may be slow
	if *file == "" && *ver == "" {
		v, err := latest(ctx, c)
		if err != nil {
			fail("cannot find the latest release: %v", err)
		}
		*ver = v
	}
	if !update.Signed() {
		logf("note: this build knows no release key, so releases are checked against SHA256SUMS only")
	}
	var dir string
	if *file != "" {
		if dir, *ver, err = update.Open(*file, logf); err != nil {
			fail("%v", err)
		}
		defer os.RemoveAll(dir)
	}
	if *ver == version && !*force {
		logf("already running %s", version)
		return
	}
	logf("updating %s -> %s", version, *ver)
	if !*yes && !confirm(fmt.Sprintf("Install %s and restart FastLane?", *ver)) {
		return
	}
	if dir == "" {
		if dir, err = update.Fetch(ctx, c, *ver, logf); err != nil {
			fail("%v", err)
		}
		defer os.RemoveAll(dir)
	}
	if err := update.Check(dir, *ver); err != nil {
		fail("%v", err)
	}
	if out, _ := exec.Command(filepath.Join(dir, "fastlane"), "config-schema").Output(); len(out) == 0 && service {
		exec.Command("systemctl", "stop", "fastlane").Run() // going back to a version up to v1.2.0
	}
	if err := plainFor(filepath.Join(dir, "fastlane"), logf); err != nil {
		fail("%v", err)
	}
	undo, err := update.Swap(dir, bin, update.LibDir)
	if err != nil {
		fail("installing: %v", err)
	}
	if err := update.Docs(dir, update.DocDir); err != nil {
		logf("the licence texts were not updated: %v", err)
	}
	logf("installed %s (the old files are kept as *.prev)", *ver)
	if !service {
		logf("done; restart FastLane to use it")
		return
	}
	logf("restarting the service")
	exec.Command("systemctl", "restart", "fastlane").Run()
	if err := update.Healthy("fastlane", 15*time.Second, 75*time.Second); err != nil {
		logf("%v; rolling back to %s", err, version)
		if uerr := undo(); uerr != nil {
			fail("rollback: %v", uerr)
		}
		exec.Command("systemctl", "restart", "fastlane").Run()
		if err := update.Healthy("fastlane", 5*time.Second, 40*time.Second); err != nil {
			fail("%s does not stay running either; see journalctl -u fastlane", version)
		}
		fail("%s did not stay running, so %s is back in place", *ver, version)
	}
	logf("DONE: %s is running", *ver)
}

func globPrev(dir string) []string {
	m, _ := filepath.Glob(filepath.Join(dir, "*.prev"))
	for i := range m {
		m[i] = strings.TrimSuffix(m[i], ".prev")
	}
	return m
}

func latest(ctx context.Context, c *http.Client) (string, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/repos/"+update.Repo+"/releases/latest", nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	r, err := c.Do(req)
	if err != nil {
		return "", err
	}
	defer r.Body.Close()
	var j struct {
		Tag string `json:"tag_name"`
	}
	if r.StatusCode != 200 || json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&j) != nil || j.Tag == "" {
		return "", fmt.Errorf("GitHub answered %d", r.StatusCode)
	}
	return j.Tag, nil
}

func confirm(q string) bool {
	fmt.Print(q + " [y/N] ")
	var a string
	fmt.Scanln(&a)
	return strings.EqualFold(strings.TrimSpace(a), "y")
}
