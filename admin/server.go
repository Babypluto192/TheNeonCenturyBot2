package admin

import (
	"TheNeonCenturyBot2/config"
	"TheNeonCenturyBot2/storage"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"gorm.io/gorm"
)

type Server struct {
	db          *gorm.DB
	bot         *BotController
	auth        *AuthManager
	addr        string
	logFilePath string
}

func NewServer(db *gorm.DB, bot *BotController, addr, logFilePath string) *Server {
	return &Server{
		db:          db,
		bot:         bot,
		auth:        NewAuthManager(bot),
		addr:        addr,
		logFilePath: logFilePath,
	}
}

func (s *Server) Start() {
	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("admin/static"))
	mux.Handle("GET /", fs)

	mux.HandleFunc("GET /auth/login", s.auth.HandleLogin)
	mux.HandleFunc("POST /auth/logout", s.auth.HandleLogout)
	mux.HandleFunc("GET /auth/callback", s.auth.HandleCallback)
	mux.HandleFunc("GET /api/me", s.handleMe)

	mux.HandleFunc("GET /api/config", s.auth.RequireAuth(s.handleGetConfig))
	mux.HandleFunc("PUT /api/config", s.auth.RequireAuth(s.handleSaveConfig))
	mux.HandleFunc("POST /api/bot/reload-lore", s.auth.RequireAuth(s.handleReloadLore))
	mux.HandleFunc("POST /api/bot/sync-commands", s.auth.RequireAuth(s.handleSyncCommands))

	mux.HandleFunc("GET /api/bot/status", s.auth.RequireAuth(s.handleBotStatus))
	mux.HandleFunc("POST /api/bot/start", s.auth.RequireAuth(s.handleBotStart))
	mux.HandleFunc("POST /api/bot/stop", s.auth.RequireAuth(s.handleBotStop))
	mux.HandleFunc("POST /api/bot/restart", s.auth.RequireAuth(s.handleBotRestart))

	mux.HandleFunc("GET /api/db/users", s.auth.RequireAuth(s.handleGetUsers))
	mux.HandleFunc("GET /api/db/channels", s.auth.RequireAuth(s.handleGetChannels))

	mux.HandleFunc("GET /api/logs", s.auth.RequireAuth(s.handleGetLogFile))
	mux.HandleFunc("GET /api/logs/download", s.auth.RequireAuth(s.handleDownloadLogFile))

	log.Println("Listening on " + s.addr)
	go func() {
		if err := http.ListenAndServe(s.addr, mux); err != nil {
			log.Println("Error starting server:", err)
		}
	}()
}

func writeJson(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	u, err := s.auth.CurrentUser(r)
	if err != nil {
		writeJson(w, http.StatusUnauthorized, map[string]any{"authenticated": false})
		return
	}
	writeJson(w, http.StatusOK, map[string]any{"authenticated": true, "user": u})
}

func (s *Server) handleBotStatus(w http.ResponseWriter, r *http.Request) {
	writeJson(w, http.StatusOK, s.bot.Status())
}

func (s *Server) handleBotStart(w http.ResponseWriter, r *http.Request) {
	if err := s.bot.Start(); err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJson(w, http.StatusOK, s.bot.Status())
}

func (s *Server) handleBotStop(w http.ResponseWriter, r *http.Request) {
	if err := s.bot.Stop(); err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJson(w, http.StatusOK, s.bot.Status())
}

func (s *Server) handleBotRestart(w http.ResponseWriter, r *http.Request) {
	if err := s.bot.Restart(); err != nil {
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJson(w, http.StatusOK, s.bot.Status())
}

func (s *Server) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	writeJson(w, http.StatusOK, config.Get())
}

func (s *Server) handleSaveConfig(w http.ResponseWriter, r *http.Request) {
	oldCfg := config.Get()

	var newCfg config.Config
	if err := json.NewDecoder(r.Body).Decode(&newCfg); err != nil {
		writeJson(w, http.StatusBadRequest, map[string]any{"error": "Something went wrong: " + err.Error()})
		return
	}

	if err := config.Save(newCfg); err != nil {
		writeJson(w, http.StatusInternalServerError, map[string]any{"error": "Something went wrong: " + err.Error()})
		return
	}

	reloaded := []string{"config.json is saved"}
	d := s.bot.Session()

	if d != nil && (oldCfg.CommandPrefix != newCfg.CommandPrefix || oldCfg.CommandHelp != newCfg.CommandHelp || oldCfg.BotStatusString != newCfg.BotStatusString) {
		if err := d.UpdateCustomStatus(newCfg.BotStatusString); err != nil {
			log.Println("HotReload status error:", err)
		} else {
			reloaded = append(reloaded, "Discord status")
		}
	}

	if d != nil && commandsChanged(oldCfg, newCfg) {
		if err := s.syncSlashedCommands(newCfg); err != nil {
			log.Println("Error syncing slashed commands:", err)
		} else {
			reloaded = append(reloaded, "Slash commands")
		}
	}

	log.Printf("Config updated & hot reloaded bot: %v\n", reloaded)
	writeJson(w, http.StatusOK, map[string]any{"reloaded": reloaded})
}

func commandsChanged(a, b config.Config) bool {
	return a.CommandHelp != b.CommandHelp ||
		a.CommandAllowChannelNew != b.CommandAllowChannelNew ||
		a.CommandDisallowChannelNew != b.CommandDisallowChannelNew ||
		a.CommandBanUser != b.CommandBanUser ||
		a.CommandUnbanUser != b.CommandUnbanUser ||
		a.CommandAsk != b.CommandAsk ||
		a.CommandSpeak != b.CommandSpeak ||
		a.CommandPardonUser != b.CommandPardonUser ||
		a.CommandFilterToggle != b.CommandFilterToggle ||
		a.CommandDevChannelToggle != b.CommandDevChannelToggle ||
		a.CommandReloadLore != b.CommandReloadLore ||
		a.CommandGetUserReputation != b.CommandGetUserReputation ||
		a.CommandGetUserBanCount != b.CommandGetUserBanCount ||
		a.CommandGetUserBanDuration != b.CommandGetUserBanDuration ||
		a.CommandSuperUserToggle != b.CommandSuperUserToggle ||
		a.CommandSendGetRoleMessage != b.CommandSendGetRoleMessage
}

func (s *Server) syncSlashedCommands(cfg config.Config) error {
	d := s.bot.Session()
	if d == nil {
		return errors.New("bot is offline")
	}
	_, err := d.ApplicationCommandBulkOverwrite(d.State.User.ID, "", config.BuildSlashCommands(cfg))
	return err
}

func (s *Server) handleReloadLore(w http.ResponseWriter, r *http.Request) {
	config.ResetDocumentCache()
	doc, err := config.GetCachedDocument()
	if err != nil {
		writeJson(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	log.Printf("Lore updated document: %d chars", len(doc))
	writeJson(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (s *Server) handleSyncCommands(w http.ResponseWriter, r *http.Request) {
	if err := s.syncSlashedCommands(config.Get()); err != nil {
		writeJson(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	log.Printf("Syncing slash commands")
	writeJson(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (s *Server) handleGetUsers(w http.ResponseWriter, r *http.Request) {
	var users []storage.User
	if err := s.db.Find(&users).Error; err != nil {
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJson(w, http.StatusOK, users)
}

func (s *Server) handleGetChannels(w http.ResponseWriter, r *http.Request) {
	var channels []storage.AllowedChannels
	if err := s.db.Find(&channels).Error; err != nil {
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJson(w, http.StatusOK, channels)
}

func (s *Server) handleGetLogFile(w http.ResponseWriter, r *http.Request) {
	limit := 500
	if q := r.URL.Query().Get("lines"); q != "" {
		if parsed, err := strconv.Atoi(q); err == nil && parsed > 0 && parsed <= 5000 {
			limit = parsed
		}
	}

	lines, size, err := ReadTailLines(s.logFilePath, limit)
	if err != nil {
		writeJson(w, http.StatusOK, map[string]any{
			"file":  s.logFilePath,
			"size":  0,
			"lines": []string{"[Error reading log file: " + err.Error() + "]"},
		})
		return
	}

	writeJson(w, http.StatusOK, map[string]any{
		"file":  s.logFilePath,
		"size":  size,
		"lines": lines,
	})
}

func (s *Server) handleDownloadLogFile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Disposition", `attachment; filename="bot_logs.txt"`)
	http.ServeFile(w, r, s.logFilePath)
}
