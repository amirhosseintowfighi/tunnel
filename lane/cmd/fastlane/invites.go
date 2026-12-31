package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"lane/internal/config"
	"lane/internal/ui"
	"lane/internal/xray"
)

func dirOf(p string) string { return filepath.Dir(p) }

// leading splits the words before the first flag from the rest.
func leading(args []string) (words, rest []string) {
	for len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		words, args = append(words, args[0]), args[1:]
	}
	return words, args
}

// findClient looks a client up by name, or by "#2" where names repeat (versions
// up to v1.2.0 allowed that).
func findClient(s *config.Server, who string) (int, error) {
	if n, err := strconv.Atoi(strings.TrimPrefix(who, "#")); err == nil && strings.HasPrefix(who, "#") {
		if n < 1 || n > len(s.Clients) {
			return 0, fmt.Errorf("there is no client %s", who)
		}
		return n - 1, nil
	}
	at := -1
	for i, c := range s.Clients {
		if c.Name != who {
			continue
		}
		if at >= 0 {
			return 0, fmt.Errorf("several clients are called %q: use the number, see fastlane invite list", who)
		}
		at = i
	}
	if at < 0 {
		return 0, fmt.Errorf("there is no client %q: see fastlane invite list", who)
	}
	return at, nil
}

// revoke removes client i. Most carriers know every client by its own key, so
// removing it is enough. The others have one secret for all clients: those get
// a new one, and their names are returned, because the clients that stay need a
// new invite for them. open are carriers without any secret.
func revoke(s *config.Server, i int) (renewed, open []string, err error) {
	s.History = nil // it holds the old secrets: going back would let the client in again
	for k := range s.Carriers {
		c := &s.Carriers[k]
		switch c.Proto {
		case "web":
			c.Secret = randHex(16)
		case "golden-gre", "ipsec":
			c.Secret = randHex(32)
		case "lightway":
			c.LWPass = randHex(16)
		case "frp", "backhaul":
			c.Token = randHex(18)
			c.Wrapped = c.Proto == "backhaul" // everybody gets a new invite anyway
		case "xray":
			if c.Xray == nil {
				continue
			}
			key, err := xray.GenKeys(c.Xray.SNI)
			if err != nil {
				return nil, nil, err
			}
			x := *c.Xray
			x.UUID = key.UUID
			if c.Reversed() { // here the clients have the private key, too
				x.PublicKey, x.PrivateKey, x.ShortID = key.PublicKey, key.PrivateKey, key.ShortID
				c.Token = randHex(18)
			}
			c.Xray = &x
		case "vxlan", "gre", "6to4", "4in6":
			open = append(open, c.Name)
			continue
		default:
			continue
		}
		renewed = append(renewed, c.Name)
	}
	s.Clients = slices.Delete(slices.Clone(s.Clients), i, i+1)
	return renewed, open, nil
}

// cmdInvite adds, lists, shows and revokes the clients of an exit.
func cmdInvite(args []string) {
	words, rest := leading(args)
	fs, cp := cfgFlag("invite", rest)
	asJSON := fs.Bool("json", false, "(list) print JSON")
	yes := fs.Bool("y", false, "(revoke) don't ask")
	fs.Parse(rest)
	words = append(words, fs.Args()...)
	cmd, name := "add", ""
	switch {
	case len(words) == 1 && words[0] == "list":
		cmd = "list"
	case len(words) == 2 && (words[0] == "show" || words[0] == "revoke" || words[0] == "add"):
		cmd, name = words[0], words[1]
	case len(words) == 1 && !slices.Contains([]string{"show", "revoke", "add"}, words[0]):
		name = words[0]
	default:
		die("usage: fastlane invite NAME | list [-json] | show NAME | revoke NAME [-y]   [-c config]")
	}
	f, err := config.Load(*cp)
	if err != nil || f.Server == nil {
		die("this must run on an exit: %v", err)
	}
	s := f.Server
	switch cmd {
	case "list":
		listClients(s, *asJSON)
	case "show":
		i, err := findClient(s, name)
		if err != nil {
			die("%v", err)
		}
		printInvite(s, s.Clients[i])
	case "add":
		addClient(f, *cp, name)
	case "revoke":
		i, err := findClient(s, name)
		if err != nil {
			die("%v", err)
		}
		revokeClient(f, *cp, i, *yes)
	}
}

func listClients(s *config.Server, asJSON bool) {
	type client struct {
		N        int    `json:"n"`
		Name     string `json:"name"`
		PublicIP string `json:"public_ip,omitempty"`
	}
	list := []client{}
	rows := [][]string{{"#", "client", "public address"}}
	for i, c := range s.Clients {
		list = append(list, client{i + 1, c.Name, c.PublicIP})
		ip := c.PublicIP
		if ip == "" {
			ip = "-"
		}
		rows = append(rows, []string{fmt.Sprint(i + 1), c.Name, ip})
	}
	if asJSON {
		json.NewEncoder(os.Stdout).Encode(list)
		return
	}
	ui.Table(rows)
}

func addClient(f *config.File, path, name string) {
	s := f.Server
	if strings.HasPrefix(name, "#") || slices.ContainsFunc(s.Clients, func(c config.Identity) bool { return c.Name == name }) {
		die("choose another name: %q is used already or starts with #", name)
	}
	id, err := newIdentity(name)
	if err != nil {
		die("%v", err)
	}
	if len(s.Clients) > 0 {
		id.PublicIP, id.PublicIP6 = s.Clients[0].PublicIP, s.Clients[0].PublicIP6
	}
	s.Clients = append(s.Clients, id)
	if err := f.Save(path); err != nil {
		die("%v", err)
	}
	applyConfig(f, path)
	printInvite(s, id)
}

func revokeClient(f *config.File, path string, i int, yes bool) {
	s := f.Server
	name := s.Clients[i].Name
	renewed, open, err := revoke(s, i)
	if err != nil {
		die("%v", err)
	}
	ui.Warn("client %q will not be able to connect any more", name)
	if len(renewed) > 0 && len(s.Clients) > 0 {
		ui.Warn("%s: these carriers have one secret for all clients, so it is replaced. The %d remaining clients need a new invite to go on using them; their other carriers keep working.", strings.Join(renewed, ", "), len(s.Clients))
	}
	if len(open) > 0 {
		ui.Warn("%s: these carriers have no secret at all, only an address. They still accept packets from the entry's address; if that server is not yours any more, turn them off: fastlane carriers revoke %s", strings.Join(open, ", "), strings.Join(open, " "))
	}
	if !yes && !ui.Confirm("Revoke it?", false) {
		ui.Info("nothing changed")
		return
	}
	if err := f.Save(path); err != nil {
		die("%v", err)
	}
	ui.OK("%s is revoked", name)
	applyConfig(f, path)
	if len(renewed) > 0 {
		for _, c := range s.Clients {
			ui.Info("new invite for %s: fastlane invite show %s   (in its panel: exit, Manage, Replace invite)", c.Name, c.Name)
		}
	}
}
