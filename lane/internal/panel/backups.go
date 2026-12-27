package panel

// Scheduled backups of the configuration: kept on disk with a retention
// count, encrypted with a password (AES-256-GCM, key from scrypt), and
// optionally sent to Telegram. A backup holds every key and password of this
// server, so none is made without encryption.

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/scrypt"

	"lane/internal/config"
	"lane/internal/notify"
)

type encBackup struct {
	Enc   int    `json:"fastlane_backup_enc"`
	KDF   string `json:"kdf"`
	N     int    `json:"n"`
	R     int    `json:"r"`
	P     int    `json:"p"`
	Salt  []byte `json:"salt"`
	Nonce []byte `json:"nonce"`
	Data  []byte `json:"data"`
}

func encryptBackup(plain []byte, pass string) ([]byte, error) {
	e := encBackup{Enc: 1, KDF: "scrypt", N: 1 << 15, R: 8, P: 1, Salt: make([]byte, 16), Nonce: make([]byte, 12)}
	rand.Read(e.Salt)
	rand.Read(e.Nonce)
	key, err := scrypt.Key([]byte(pass), e.Salt, e.N, e.R, e.P, 32)
	if err != nil {
		return nil, err
	}
	blk, _ := aes.NewCipher(key)
	g, _ := cipher.NewGCM(blk)
	e.Data = g.Seal(nil, e.Nonce, plain, []byte("fastlane-backup-1"))
	return json.MarshalIndent(e, "", " ")
}

func decryptBackup(b []byte, pass string) ([]byte, error) {
	var e encBackup
	if json.Unmarshal(b, &e) != nil || e.Enc != 1 || e.KDF != "scrypt" {
		return nil, errors.New("not an encrypted FastLane backup")
	}
	if e.N < 1<<10 || e.N > 1<<20 || e.R < 1 || e.R > 32 || e.P < 1 || e.P > 4 || len(e.Nonce) != 12 {
		return nil, errors.New("bad backup header")
	}
	key, err := scrypt.Key([]byte(pass), e.Salt, e.N, e.R, e.P, 32)
	if err != nil {
		return nil, err
	}
	blk, _ := aes.NewCipher(key)
	g, _ := cipher.NewGCM(blk)
	plain, err := g.Open(nil, e.Nonce, e.Data, []byte("fastlane-backup-1"))
	if err != nil {
		return nil, errors.New("wrong backup password")
	}
	return plain, nil
}

func isEncrypted(b []byte) bool {
	return bytes.Contains(b[:min(len(b), 200)], []byte(`"fastlane_backup_enc"`))
}

// backupJSON is the plain backup of the current configuration.
func (s *Server) backupJSON() []byte {
	b, _ := json.MarshalIndent(map[string]any{"fastlane_backup": 1, "created": time.Now().Unix(), "version": s.Version, "config": s.M.File()}, "", " ")
	return b
}

func (s *Server) backupDir() string { return filepath.Join(s.M.dataDir, "backups") }

var backupName = regexp.MustCompile(`^fastlane-backup-\d{8}-\d{6}\.json(\.enc)?$`)

type backupFile struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	Time int64  `json:"time"`
}

func (s *Server) backupFiles() []backupFile {
	ents, _ := os.ReadDir(s.backupDir())
	var out []backupFile
	for _, e := range ents {
		if !backupName.MatchString(e.Name()) {
			continue
		}
		if fi, err := e.Info(); err == nil {
			out = append(out, backupFile{e.Name(), fi.Size(), fi.ModTime().Unix()})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name > out[j].Name })
	return out
}

var errNoBackupPass = errors.New("set a backup password first: a backup holds every key and password of this server")

// sealOldBackups encrypts the plain backups that versions up to v1.2.0 made.
func (s *Server) sealOldBackups(pass string) error {
	for _, f := range s.backupFiles() {
		if strings.HasSuffix(f.Name, ".enc") {
			continue
		}
		p := filepath.Join(s.backupDir(), f.Name)
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if b, err = encryptBackup(b, pass); err != nil {
			return err
		}
		if err := os.WriteFile(p+".enc", b, 0o600); err != nil {
			return err
		}
		t := time.Unix(f.Time, 0)
		os.Chtimes(p+".enc", t, t)
		if err := os.Remove(p); err != nil {
			return err
		}
	}
	return nil
}

// makeBackup writes one backup now, prunes old ones and sends it to Telegram if asked.
func (s *Server) makeBackup(why string) (backupFile, error) {
	cfg := s.panelCfg().Backup
	if cfg == nil {
		cfg = &config.Backup{}
	}
	if cfg.Pass == "" {
		return backupFile{}, errNoBackupPass
	}
	name := "fastlane-backup-" + time.Now().Format("20060102-150405") + ".json.enc"
	data, err := encryptBackup(s.backupJSON(), cfg.Pass)
	if err != nil {
		return backupFile{}, err
	}
	if err := os.MkdirAll(s.backupDir(), 0o700); err != nil {
		return backupFile{}, err
	}
	p := filepath.Join(s.backupDir(), name)
	if err := os.WriteFile(p, data, 0o600); err != nil {
		return backupFile{}, err
	}
	keep := cfg.Keep
	if keep <= 0 {
		keep = 7
	}
	for i, f := range s.backupFiles() {
		if i >= keep {
			os.Remove(filepath.Join(s.backupDir(), f.Name))
		}
	}
	s.M.logf("[panel] backup %s saved (%s)", name, why)
	if cfg.Telegram && s.bot != nil {
		go func() {
			if err := s.bot.sendBackup(name, data); err != nil {
				s.M.logf("[panel] backup to telegram: %v", err)
			}
		}()
	}
	return backupFile{name, int64(len(data)), time.Now().Unix()}, nil
}

func (s *Server) backupLoop(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	var warned time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		cfg := s.panelCfg().Backup
		if cfg == nil || cfg.EveryHours <= 0 {
			continue
		}
		if cfg.Pass == "" { // set up with a version up to v1.2.0
			if time.Since(warned) > 24*time.Hour {
				warned = time.Now()
				s.M.logf("[panel] no scheduled backups: %v (Settings, Backup)", errNoBackupPass)
				s.M.Note.Send(notify.Event{Kind: "backup", Text: "Scheduled backups are paused: set a backup password in the panel (Settings, Backup)",
					TextFa: "پشتیبان خودکار متوقف است: در پنل (تنظیمات، پشتیبان) یک رمز برای پشتیبان بگذارید"})
			}
			continue
		}
		var last int64
		if fs := s.backupFiles(); len(fs) > 0 {
			last = fs[0].Time
		}
		if time.Since(time.Unix(last, 0)) >= time.Duration(cfg.EveryHours)*time.Hour {
			if _, err := s.makeBackup("scheduled"); err != nil {
				s.M.logf("[panel] scheduled backup: %v", err)
			}
		}
	}
}

// sendBackup sends a backup file to the notification chat and paired admins.
func (b *tgBot) sendBackup(name string, data []byte) error {
	t := b.s.panelCfg().Telegram
	if t == nil || t.BotToken == "" {
		return errors.New("telegram is not set up")
	}
	chats := []string{}
	if t.ChatID != "" {
		chats = append(chats, t.ChatID)
	}
	for _, u := range t.Users {
		if u.Role == "admin" && !u.Muted {
			chats = append(chats, strconv.FormatInt(u.ID, 10))
		}
	}
	var first error
	seen := map[string]bool{}
	for _, chat := range chats {
		if seen[chat] {
			continue
		}
		seen[chat] = true
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		mw.WriteField("chat_id", chat)
		mw.WriteField("caption", "🗄 FastLane backup "+name)
		fw, _ := mw.CreateFormFile("document", name)
		fw.Write(data)
		mw.Close()
		req, _ := http.NewRequest("POST", b.base+"/bot"+t.BotToken+"/sendDocument", bytes.NewReader(body.Bytes()))
		req.Header.Set("Content-Type", mw.FormDataContentType())
		res, err := b.client.Do(req)
		if err != nil {
			if first == nil {
				first = errors.New(strings.ReplaceAll(err.Error(), t.BotToken, "***"))
			}
			continue
		}
		var j struct {
			OK          bool   `json:"ok"`
			Description string `json:"description"`
		}
		json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&j)
		res.Body.Close()
		if !j.OK && first == nil {
			first = fmt.Errorf("telegram: %s", j.Description)
		}
	}
	return first
}

func keepOr7(n int) int {
	if n <= 0 {
		return 7
	}
	return n
}

func (s *Server) backupRoutes(api *http.ServeMux) {
	api.HandleFunc("GET /api/backups", func(w http.ResponseWriter, r *http.Request) {
		cfg := s.panelCfg().Backup
		if cfg == nil {
			cfg = &config.Backup{}
		}
		files := s.backupFiles()
		if files == nil {
			files = []backupFile{}
		}
		jsonOut(w, 200, map[string]any{"every_hours": cfg.EveryHours, "keep": keepOr7(cfg.Keep), "has_pass": cfg.Pass != "", "telegram": cfg.Telegram, "files": files})
	})
	api.HandleFunc("POST /api/backups/settings", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			EveryHours int    `json:"every_hours"`
			Keep       int    `json:"keep"`
			Pass       string `json:"pass"`
			ClearPass  bool   `json:"clear_pass"`
			Telegram   bool   `json:"telegram"`
		}
		if !decode(w, r, &req, 4096) {
			return
		}
		if req.EveryHours < 0 || req.EveryHours > 24*30 || req.Keep < 0 || req.Keep > 365 {
			errOut(w, 400, errors.New("every 0 to 720 hours, keep 0 to 365 files"))
			return
		}
		if req.Pass != "" && len(req.Pass) < 8 {
			errOut(w, 400, errors.New("backup password: 8 characters at least"))
			return
		}
		var pass string
		err := s.editPanel(func(p *config.Panel) error {
			b := &config.Backup{}
			if p.Backup != nil {
				*b = *p.Backup
			}
			b.EveryHours, b.Keep, b.Telegram = req.EveryHours, req.Keep, req.Telegram
			if req.ClearPass {
				b.Pass = ""
			} else if req.Pass != "" {
				b.Pass = req.Pass
			}
			if b.Pass == "" && (b.EveryHours > 0 || b.Telegram) {
				return errNoBackupPass
			}
			p.Backup, pass = b, b.Pass
			return nil
		})
		if err == nil && pass != "" {
			err = s.sealOldBackups(pass)
		}
		reply(w, err)
	})
	api.HandleFunc("POST /api/backups/now", func(w http.ResponseWriter, r *http.Request) {
		f, err := s.makeBackup("by hand")
		if err != nil {
			errOut(w, 400, err)
			return
		}
		jsonOut(w, 200, f)
	})
	// a backup to download, encrypted with the password in the request or the stored one
	download := func(w http.ResponseWriter, pass string) {
		if pass == "" {
			if b := s.panelCfg().Backup; b != nil {
				pass = b.Pass
			}
		}
		if len(pass) < 8 {
			errOut(w, 400, errors.New("give a password of 8 characters at least for the backup: it holds every key and password of this server"))
			return
		}
		b, err := encryptBackup(s.backupJSON(), pass)
		if err != nil {
			errOut(w, 500, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", "attachment; filename=fastlane-backup-"+time.Now().Format("20060102-150405")+".json.enc")
		w.Write(b)
	}
	api.HandleFunc("GET /api/backup", func(w http.ResponseWriter, r *http.Request) { download(w, "") })
	api.HandleFunc("POST /api/backup", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Pass string }
		if decode(w, r, &req, 4096) {
			download(w, req.Pass)
		}
	})
	api.HandleFunc("GET /api/backups/file", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if !backupName.MatchString(name) {
			errOut(w, 400, errors.New("bad name"))
			return
		}
		b, err := os.ReadFile(filepath.Join(s.backupDir(), name))
		if err != nil {
			errOut(w, 404, errors.New("no such backup"))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", "attachment; filename="+name)
		w.Write(b)
	})
	api.HandleFunc("POST /api/backups/remove", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Name string }
		if !decode(w, r, &req, 1024) {
			return
		}
		if !backupName.MatchString(req.Name) {
			errOut(w, 400, errors.New("bad name"))
			return
		}
		reply(w, os.Remove(filepath.Join(s.backupDir(), req.Name)))
	})
}
