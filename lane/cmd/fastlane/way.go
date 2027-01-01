package main

import (
	"fmt"
	"maps"
	"slices"

	"lane/internal/carrier"
	"lane/internal/config"
	"lane/internal/ui"
)

var pathNames = []string{"auto", config.WayLink, config.WayPublic}

func pathOf(s string) (string, error) {
	switch s {
	case "", "auto":
		return config.WayAuto, nil
	case config.WayLink, config.WayPublic:
		return s, nil
	}
	return "", fmt.Errorf("unknown path %q: auto, gre or public", s)
}

// setWay changes the ways of a list of carriers; link "off" ends one.
func setWay(ways map[string]config.Way, l []config.Carrier, engine, link, path string) (map[string]config.Way, error) {
	p, err := pathOf(path)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(l, func(c config.Carrier) bool { return c.Name == engine })
	if i < 0 {
		return nil, fmt.Errorf("no carrier %q", engine)
	}
	out := maps.Clone(ways)
	if out == nil {
		out = map[string]config.Way{}
	}
	if link == "off" {
		delete(out, engine)
		return out, nil
	}
	w := config.Way{Over: link, Path: p}
	if err := l[i].CanRide(); err != nil {
		return nil, err
	}
	if carrier.LinkOf(l, w) == nil {
		return nil, fmt.Errorf("there is no link %q here; the kinds are link-gre, link-6to4, link-4in6 and link-wss", link)
	}
	out[engine] = w
	return out, config.CheckWays(out, l)
}

// cmdWay: fastlane carriers way ENGINE LINK|off [auto|gre|public]
func cmdWay(f *config.File, path, only string, names []string) {
	if len(names) < 2 || len(names) > 3 {
		die("usage: fastlane carriers way ENGINE LINK|off [auto|gre|public] [-exit NAME] [-c config]")
	}
	names = append(names, "")
	done := 0
	if s := f.Server; s != nil {
		var l []config.Carrier
		for _, c := range s.Carriers {
			l = append(l, c.Carrier)
		}
		ways, err := setWay(s.Ways, l, names[0], names[1], names[2])
		if err != nil {
			die("%v", err)
		}
		s.Ways = ways
		ui.Info("this goes into new invites; an entry that is set up already decides itself, there or in its panel")
		done++
	}
	if f.Client != nil {
		for i := range f.Client.Exits {
			e := &f.Client.Exits[i]
			if only != "" && e.Name != only || only == "" && !slices.ContainsFunc(e.Carriers, func(c config.Carrier) bool { return c.Name == names[0] }) {
				continue
			}
			ways, err := setWay(e.Ways, e.Carriers, names[0], names[1], names[2])
			if err != nil {
				die("exit %s: %v", e.Name, err)
			}
			e.Ways = ways
			done++
		}
	}
	if done == 0 {
		die("no carrier %q", names[0])
	}
	if err := f.Save(path); err != nil {
		die("%v", err)
	}
	ui.OK("saved")
	if f.Client != nil {
		applyConfig(f, path)
	}
}

// askWays sends the engines of a new exit through its links, if it has any.
func askWays(l []config.Carrier) map[string]config.Way {
	var links, engines []string
	for _, c := range l {
		if c.IsLink() {
			links = append(links, c.Name)
		} else if config.CanReverse(c.Proto) {
			if err := c.CanRide(); err != nil {
				ui.Warn("%v", err)
				continue
			}
			engines = append(engines, c.Name)
		}
	}
	if len(links) == 0 {
		return nil
	}
	for _, lang := range []string{"en", "fa"} {
		ui.Warn("%s", config.LinkText(lang))
	}
	if len(engines) == 0 {
		ui.Warn("there is no frp, backhaul or xray that could use %v: nothing goes through it until you add one", links)
		return nil
	}
	ways := map[string]config.Way{}
	for _, n := range engines {
		w := config.Way{Over: links[0]}
		if len(links) > 1 {
			w.Over = links[ui.Choose("Which link should "+n+" use?", links, 0)]
		}
		i := ui.Choose("Path of "+n, []string{
			"auto: the link while it works, otherwise the public address of the exit",
			"gre: always the link",
			"public: always the public address (the link stays ready)",
		}, 0)
		w.Path, _ = pathOf(pathNames[i])
		ways[n] = w
	}
	return ways
}
