package panel

import (
	"fmt"
	"maps"
	"slices"

	"lane/internal/carrier"
	"lane/internal/config"
)

// SetWay chooses how an engine reaches the exit: over a link, or straight if
// over is "". Nothing changes on the exit, and an engine that had the choice
// before goes on running.
func (m *Manager) SetWay(exit, name string, w config.Way, by string) error {
	e, err := m.editExit(exit, func(e *config.Exit) error {
		i := slices.IndexFunc(e.Carriers, func(c config.Carrier) bool { return c.Name == name })
		if i < 0 {
			return fmt.Errorf("no carrier %q", name)
		}
		ways := maps.Clone(e.Ways)
		if ways == nil {
			ways = map[string]config.Way{}
		}
		if w.Over == "" {
			delete(ways, name)
		} else {
			if ways[name] = w; carrier.LinkOf(e.Carriers, w) == nil {
				return fmt.Errorf("there is no link %q: add one first", w.Over)
			}
			if err := config.CheckWays(ways, e.Carriers); err != nil {
				return err
			}
		}
		e.Ways = ways
		return nil
	})
	if err != nil {
		return err
	}
	to := "directly"
	if w.Over != "" {
		to = fmt.Sprintf("over %s (%s)", w.Over, or(w.Path, "auto"))
	}
	m.logf("[panel] exit %s: %s goes %s (%s)", exit, name, to, by)
	if s, err := m.Sup(exit); err == nil {
		s.SetWay(name, e.Ways)
	}
	return nil
}
