package panel

import (
	"errors"
	"net/http"
	"slices"
	"strings"

	"lane/internal/config"
	"lane/internal/forward"
)

const maxProfiles = 50

// SaveProfile adds a plan profile or replaces the one of the same name.
func (m *Manager) SaveProfile(p config.Profile) error {
	p.Name = strings.TrimSpace(p.Name)
	if n := len([]rune(p.Name)); n == 0 || n > 40 {
		return errors.New("give the profile a name of 40 characters at most")
	}
	if p.Days < 0 || p.Days > 3650 {
		return errors.New("days must be between 0 and 3650")
	}
	// the same limits as for a plan on a port
	if err := forward.Validate(config.Forward{Exit: "x", Ports: "1", Proto: "tcp", Plan: &config.Plan{QuotaGB: p.QuotaGB, ResetDays: p.ResetDays,
		RateMbit: p.RateMbit, MaxConns: p.MaxConns, MaxIPs: p.MaxIPs}}, nil); err != nil {
		return err
	}
	return m.Update(func(c *config.Client) error {
		list := slices.Clone(c.Profiles)
		if i := slices.IndexFunc(list, func(x config.Profile) bool { return x.Name == p.Name }); i >= 0 {
			list[i] = p
		} else if len(list) >= maxProfiles {
			return errors.New("there are too many profiles: remove one first")
		} else {
			list = append(list, p)
		}
		c.Profiles = list
		return nil
	})
}

// RemoveProfile forgets a profile; ports sold with it keep their plan.
func (m *Manager) RemoveProfile(name string) error {
	return m.Update(func(c *config.Client) error {
		list := slices.DeleteFunc(slices.Clone(c.Profiles), func(x config.Profile) bool { return x.Name == name })
		if len(list) == len(c.Profiles) {
			return errors.New("no such profile")
		}
		c.Profiles = list
		return nil
	})
}

func (s *Server) profileRoutes(api *http.ServeMux) {
	api.HandleFunc("GET /api/profiles", func(w http.ResponseWriter, r *http.Request) {
		list := s.M.Client().Profiles
		if list == nil {
			list = []config.Profile{}
		}
		jsonOut(w, 200, list)
	})
	api.HandleFunc("POST /api/profiles", func(w http.ResponseWriter, r *http.Request) {
		var p config.Profile
		if decode(w, r, &p, 2048) {
			reply(w, s.M.SaveProfile(p))
		}
	})
	api.HandleFunc("POST /api/profiles/remove", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Name string }
		if decode(w, r, &req, 1024) {
			reply(w, s.M.RemoveProfile(req.Name))
		}
	})
}
