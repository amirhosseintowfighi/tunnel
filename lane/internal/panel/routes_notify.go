package panel

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"lane/internal/config"
	"lane/internal/notify"
)

// telegramRoutes serves the Telegram bot.
func (s *Server) telegramRoutes(api *http.ServeMux) {
	m := s.M
	api.HandleFunc("GET /api/telegram", func(w http.ResponseWriter, r *http.Request) {
		t := s.panelCfg().Telegram
		if t == nil {
			t = &config.Telegram{}
		}
		users := t.Users
		if users == nil {
			users = []config.TGUser{}
		}
		out := map[string]any{"chat_id": t.ChatID, "lang": or(t.Lang, "fa"), "has_token": t.BotToken != "", "bot": t.Bot, "route": or(t.Route, "auto"), "users": users}
		if s.bot != nil {
			out["status"] = s.bot.status()
		}
		jsonOut(w, 200, out)
	})
	api.HandleFunc("POST /api/telegram", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Token string `json:"bot_token"`
			Chat  string `json:"chat_id"`
			Lang  string
			Off   bool
			Bot   bool
			Route string
		}
		if !decode(w, r, &req, 4096) {
			return
		}
		err := s.editPanel(func(p *config.Panel) error {
			if req.Off {
				p.Telegram = nil
				return nil
			}
			tok := strings.TrimSpace(req.Token)
			if tok == "" && p.Telegram != nil {
				tok = p.Telegram.BotToken
			}
			if !strings.Contains(tok, ":") || (strings.TrimSpace(req.Chat) == "" && !req.Bot) {
				return errors.New("bot token (from @BotFather) and chat id are needed")
			}
			if req.Route != "" && req.Route != "auto" && req.Route != "direct" && req.Route != "tunnel" {
				return errors.New("route: auto, direct or tunnel")
			}
			var users []config.TGUser
			if p.Telegram != nil {
				users = p.Telegram.Users
			}
			p.Telegram = &config.Telegram{BotToken: tok, ChatID: strings.TrimSpace(req.Chat), Lang: or(req.Lang, "fa"), Bot: req.Bot, Route: req.Route, Users: users}
			return nil
		})
		if err == nil {
			m.configureNotify()
		}
		reply(w, err)
	})
	api.HandleFunc("POST /api/telegram/pair", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Role string }
		if !decode(w, r, &req, 1024) {
			return
		}
		t := s.panelCfg().Telegram
		if t == nil || !t.Bot || s.bot == nil {
			errOut(w, 400, errors.New("turn the bot on first"))
			return
		}
		if req.Role != "admin" && req.Role != "viewer" {
			errOut(w, 400, errors.New("role must be admin or viewer"))
			return
		}
		code := s.bot.newCode(req.Role)
		out := map[string]any{"code": code, "expires": time.Now().Add(15 * time.Minute).Unix()}
		if u := s.bot.status()["username"].(string); u != "" {
			out["link"] = "https://t.me/" + u + "?start=" + code
		}
		jsonOut(w, 200, out)
	})
	api.HandleFunc("POST /api/telegram/users/remove", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ ID int64 }
		if !decode(w, r, &req, 1024) {
			return
		}
		err := s.editPanel(func(p *config.Panel) error {
			if p.Telegram == nil {
				return errors.New("telegram is not set up")
			}
			for i, u := range p.Telegram.Users {
				if u.ID == req.ID {
					p.Telegram.Users = append(p.Telegram.Users[:i], p.Telegram.Users[i+1:]...)
					return nil
				}
			}
			return errors.New("no such Telegram account")
		})
		if err == nil {
			m.configureNotify()
		}
		reply(w, err)
	})
	api.HandleFunc("POST /api/telegram/test", func(w http.ResponseWriter, r *http.Request) {
		t := s.panelCfg().Telegram
		if t == nil {
			errOut(w, 400, errors.New("telegram is not set up"))
			return
		}
		nt := notify.Telegram{Token: t.BotToken, Chat: t.ChatID, Lang: t.Lang}
		if t.Bot {
			for _, u := range t.Users {
				if !u.Muted {
					nt.Extra = append(nt.Extra, strconv.FormatInt(u.ID, 10))
				}
			}
		}
		if nt.Chat == "" && len(nt.Extra) == 0 {
			errOut(w, 400, errors.New("no chat to send to: set a chat id or pair an account"))
			return
		}
		reply(w, m.Note.TestTelegram(nt))
	})
}
