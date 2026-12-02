package api

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"serveralive"
	"serveralive/internal/agentserver"
	"serveralive/internal/auth"
	"serveralive/internal/config"
	"serveralive/internal/database"
	"serveralive/internal/hub"
	"serveralive/internal/model"
	"serveralive/internal/prober"
	"serveralive/internal/seed"
	"serveralive/internal/webui"
)

// Server serves the Web UI, REST management endpoints, and real-time browser WebSocket on UIPort (default 10100).
type Server struct {
	cfg      *config.Config
	store    *database.Store
	auth     *auth.Service
	hub      *hub.Hub
	prober   *prober.Service
	agentSrv *agentserver.Server
}

func New(
	cfg *config.Config,
	store *database.Store,
	authSvc *auth.Service,
	eventHub *hub.Hub,
	proberSvc *prober.Service,
	agentSrv *agentserver.Server,
) *Server {
	return &Server{
		cfg:      cfg,
		store:    store,
		auth:     authSvc,
		hub:      eventHub,
		prober:   proberSvc,
		agentSrv: agentSrv,
	}
}

var uiUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// Container liveness endpoint
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// Public bootstrap, onboarding, and login endpoints
	mux.HandleFunc("GET /api/v1/bootstrap", s.handleBootstrap)
	mux.HandleFunc("POST /api/v1/onboarding/complete", s.handleOnboardingComplete)
	mux.HandleFunc("POST /api/v1/auth/login", s.handleLogin)

	// Real-time WebSocket stream for browsers
	mux.HandleFunc("GET /api/v1/ws", s.requireAccess(s.handleBrowserWS))

	// Settings & Account
	mux.HandleFunc("PUT /api/v1/settings", s.requireAccess(s.handleUpdateSettings))
	mux.HandleFunc("PUT /api/v1/settings/account", s.requireAccess(s.handleUpdateAccount))

	// Groups CRUD
	mux.HandleFunc("GET /api/v1/groups", s.requireAccess(s.handleListGroups))
	mux.HandleFunc("POST /api/v1/groups", s.requireAccess(s.handleCreateGroup))
	mux.HandleFunc("PUT /api/v1/groups/{id}", s.requireAccess(s.handleUpdateGroup))
	mux.HandleFunc("DELETE /api/v1/groups/{id}", s.requireAccess(s.handleDeleteGroup))
	mux.HandleFunc("PUT /api/v1/groups-reorder", s.requireAccess(s.handleReorderGroups))

	// Nodes CRUD & Actions
	mux.HandleFunc("GET /api/v1/nodes", s.requireAccess(s.handleListNodes))
	mux.HandleFunc("POST /api/v1/nodes", s.requireAccess(s.handleCreateNode))
	mux.HandleFunc("PUT /api/v1/nodes/{id}", s.requireAccess(s.handleUpdateNode))
	mux.HandleFunc("DELETE /api/v1/nodes/{id}", s.requireAccess(s.handleDeleteNode))
	mux.HandleFunc("POST /api/v1/nodes/{id}/probe", s.requireAccess(s.handleProbeSingleNode))
	mux.HandleFunc("POST /api/v1/nodes/probe-all", s.requireAccess(s.handleProbeAllNodes))
	mux.HandleFunc("POST /api/v1/nodes/{id}/regenerate-secret", s.requireAccess(s.handleRegenerateSecret))

	// Topology Canvas & Edges
	mux.HandleFunc("PUT /api/v1/canvas/sync", s.requireAccess(s.handleSyncCanvas))
	mux.HandleFunc("POST /api/v1/edges", s.requireAccess(s.handleCreateEdge))
	mux.HandleFunc("DELETE /api/v1/edges/{id}", s.requireAccess(s.handleDeleteEdge))

	// Assets (Backgrounds & Icons) + Favicon helper
	mux.HandleFunc("GET /api/v1/assets", s.requireAccess(s.handleListAssets))
	mux.HandleFunc("POST /api/v1/assets/upload", s.requireAccess(s.handleUploadAsset))
	mux.HandleFunc("DELETE /api/v1/assets/{id}", s.requireAccess(s.handleDeleteAsset))
	mux.HandleFunc("GET /api/v1/favicon", s.requireAccess(s.handleFetchFavicon))

	// Built-in embedded images (logo.png & Background.jpg) - needed on login/onboarding screens too
	builtinSub, _ := fs.Sub(serveralive.BuiltinImages, "image")
	mux.Handle("GET /builtin-assets/", http.StripPrefix("/builtin-assets/", http.FileServer(http.FS(builtinSub))))

	// Uploaded custom backgrounds & icons (accessible for login background if custom wallpaper is set)
	uploadsDir := filepath.Join(s.store.DataDir(), "uploads")
	mux.Handle("GET /uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir(uploadsDir))))

	// Agent install script & local binary download endpoints (public so curl | sh works on target hosts)
	mux.HandleFunc("GET /api/v1/agent/install.sh", s.handleInstallScriptSh)
	mux.HandleFunc("GET /api/v1/agent/install.ps1", s.handleInstallScriptPs1)
	mux.HandleFunc("GET /api/v1/agent/download/{filename}", s.handleDownloadAgentBinary)

	// Embedded Vue SPA fallback
	distFS, err := webui.DistFS()
	if err == nil {
		mux.Handle("/", spaHandler(distFS))
	}

	return mux
}

func spaHandler(staticFS fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(staticFS))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cleanPath := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if cleanPath == "" {
			cleanPath = "index.html"
		}
		if f, err := staticFS.Open(cleanPath); err == nil {
			_ = f.Close()
			fileServer.ServeHTTP(w, r)
			return
		}
		// Fallback to index.html for Vue Router paths
		indexBytes, err := fs.ReadFile(staticFS, "index.html")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(indexBytes)
	})
}

func (s *Server) isAuthenticated(r *http.Request, cfg model.SystemSettings) bool {
	if !cfg.Initialized {
		return false
	}
	if !cfg.AuthEnabled {
		return true
	}
	tok := auth.ExtractRequestToken(r)
	_, err := s.auth.VerifyToken(tok)
	return err == nil
}

func (s *Server) requireAccess(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cfg, err := s.store.GetSystemSettings()
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "failed to read settings")
			return
		}
		if !cfg.Initialized {
			writeJSONError(w, http.StatusForbidden, "application not initialized")
			return
		}
		if !s.isAuthenticated(r, cfg) {
			writeJSONError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		next(w, r)
	}
}

// --- Bootstrap, Onboarding & Auth ---

func (s *Server) handleBootstrap(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.store.GetSystemSettings()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	publicMeta := map[string]any{
		"app_name":      cfg.AppName,
		"language":      cfg.Language,
		"auth_enabled":  cfg.AuthEnabled,
		"theme_mode":    cfg.ThemeMode,
		"theme_palette": cfg.ThemePalette,
		"bg_type":       cfg.BgType,
		"bg_value":      cfg.BgValue,
		"bg_blur":       cfg.BgBlur,
		"bg_overlay":    cfg.BgOverlay,
	}

	if !cfg.Initialized {
		writeJSON(w, http.StatusOK, map[string]any{
			"initialized":   false,
			"authenticated": false,
			"public":        publicMeta,
		})
		return
	}

	if !s.isAuthenticated(r, cfg) {
		writeJSON(w, http.StatusOK, map[string]any{
			"initialized":   true,
			"authenticated": false,
			"public":        publicMeta,
		})
		return
	}

	_ = seed.EnsureInitialData(s.store)

	groups, _ := s.store.ListGroups()
	nodes, _ := s.store.ListNodes()
	edges, _ := s.store.ListEdges()
	assets, _ := s.store.ListAssets("")

	writeJSON(w, http.StatusOK, map[string]any{
		"initialized":   true,
		"authenticated": true,
		"agent_port":    s.cfg.AgentPort,
		"public":        publicMeta,
		"settings":      cfg,
		"groups":        groups,
		"nodes":         nodes,
		"edges":         edges,
		"assets":        assets,
		"live_hosts":    s.agentSrv.SnapshotLiveHosts(),
	})
}

type onboardingRequest struct {
	AppName         string `json:"app_name"`
	Language        string `json:"language"`
	SkipAuth        bool   `json:"skip_auth"`
	Username        string `json:"username"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
}

func (s *Server) handleOnboardingComplete(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.store.GetSystemSettings()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if cfg.Initialized {
		writeJSONError(w, http.StatusBadRequest, "already initialized")
		return
	}

	var req onboardingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	appName := strings.TrimSpace(req.AppName)
	if appName == "" {
		appName = "ServerAlive"
	}
	cfg.AppName = appName
	if req.Language == "zh-CN" || req.Language == "zh-TW" || req.Language == "en-US" {
		cfg.Language = req.Language
	}

	var issuedToken string
	if req.SkipAuth {
		cfg.AuthEnabled = false
	} else {
		username := strings.TrimSpace(req.Username)
		if username == "" {
			writeJSONError(w, http.StatusBadRequest, "username is required")
			return
		}
		if len(req.Password) < 4 {
			writeJSONError(w, http.StatusBadRequest, "password must be at least 4 characters")
			return
		}
		if req.Password != req.ConfirmPassword {
			writeJSONError(w, http.StatusBadRequest, "passwords do not match")
			return
		}
		hash, err := auth.HashPassword(req.Password)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "failed to hash password")
			return
		}
		if err := s.store.SetPasswordHash(hash); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "failed to save password")
			return
		}
		cfg.AuthEnabled = true
		cfg.AdminUsername = username
		issuedToken, _ = s.auth.IssueToken(username)
	}

	cfg.Initialized = true
	if err := s.store.SaveSystemSettings(cfg); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to save settings")
		return
	}

	if err := seed.EnsureInitialData(s.store); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to seed starter topology: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":    true,
		"token": issuedToken,
	})
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if ip == "" {
		ip = r.RemoteAddr
	}
	if !s.auth.CheckRateLimit(ip) {
		writeJSONError(w, http.StatusTooManyRequests, "too many login attempts, please try again later")
		return
	}

	cfg, err := s.store.GetSystemSettings()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !cfg.AuthEnabled {
		tok, _ := s.auth.IssueToken(cfg.AdminUsername)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "token": tok})
		return
	}

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	hash, _ := s.store.GetPasswordHash()
	if strings.TrimSpace(req.Username) != cfg.AdminUsername || !auth.CheckPassword(hash, req.Password) {
		s.auth.RecordFailure(ip)
		writeJSONError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}

	s.auth.ClearFailures(ip)
	tok, err := s.auth.IssueToken(cfg.AdminUsername)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to issue token")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":    true,
		"token": tok,
	})
}

func (s *Server) handleBrowserWS(w http.ResponseWriter, r *http.Request) {
	conn, err := uiUpgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	s.hub.AddClient(conn)
}

// --- Settings & Account ---

func (s *Server) handleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	current, err := s.store.GetSystemSettings()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var incoming model.SystemSettings
	if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid settings payload")
		return
	}

	// Preserve initialization & auth state
	incoming.Initialized = true
	incoming.AuthEnabled = current.AuthEnabled
	incoming.AdminUsername = current.AdminUsername
	if strings.TrimSpace(incoming.AppName) == "" {
		incoming.AppName = current.AppName
	}
	if incoming.DefaultProbeIntervalSec <= 0 {
		incoming.DefaultProbeIntervalSec = 3600
	}

	if err := s.store.SaveSystemSettings(incoming); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, incoming)
}

type updateAccountRequest struct {
	AppName                 string `json:"app_name"`
	DefaultProbeIntervalSec int    `json:"default_probe_interval_sec"`
	AuthEnabled             bool   `json:"auth_enabled"`
	Username                string `json:"username"`
	NewPassword             string `json:"new_password"`
	ConfirmPassword         string `json:"confirm_password"`
}

func (s *Server) handleUpdateAccount(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.store.GetSystemSettings()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var req updateAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid payload")
		return
	}

	if strings.TrimSpace(req.AppName) != "" {
		cfg.AppName = strings.TrimSpace(req.AppName)
	}
	if req.DefaultProbeIntervalSec > 0 {
		cfg.DefaultProbeIntervalSec = req.DefaultProbeIntervalSec
	}

	var issuedToken string
	if req.AuthEnabled {
		username := strings.TrimSpace(req.Username)
		if username == "" {
			writeJSONError(w, http.StatusBadRequest, "username cannot be empty")
			return
		}
		existingHash, _ := s.store.GetPasswordHash()
		if req.NewPassword != "" || existingHash == "" {
			if len(req.NewPassword) < 4 {
				writeJSONError(w, http.StatusBadRequest, "password must be at least 4 characters")
				return
			}
			if req.NewPassword != req.ConfirmPassword {
				writeJSONError(w, http.StatusBadRequest, "passwords do not match")
				return
			}
			newHash, err := auth.HashPassword(req.NewPassword)
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "failed to hash password")
				return
			}
			if err := s.store.SetPasswordHash(newHash); err != nil {
				writeJSONError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}
		cfg.AuthEnabled = true
		cfg.AdminUsername = username
		issuedToken, _ = s.auth.IssueToken(username)
	} else {
		cfg.AuthEnabled = false
	}

	if err := s.store.SaveSystemSettings(cfg); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"settings": cfg,
		"token":    issuedToken,
	})
}

// --- Groups ---

func (s *Server) handleListGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := s.store.ListGroups()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, groups)
}

func (s *Server) handleCreateGroup(w http.ResponseWriter, r *http.Request) {
	var g model.Group
	if err := json.NewDecoder(r.Body).Decode(&g); err != nil || strings.TrimSpace(g.Name) == "" {
		writeJSONError(w, http.StatusBadRequest, "group name is required")
		return
	}
	created, err := s.store.CreateGroup(g)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleUpdateGroup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var g model.Group
	if err := json.NewDecoder(r.Body).Decode(&g); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid payload")
		return
	}
	g.ID = id
	if err := s.store.UpdateGroup(g); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, g)
}

func (s *Server) handleDeleteGroup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.DeleteGroup(id); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleReorderGroups(w http.ResponseWriter, r *http.Request) {
	var groups []model.Group
	if err := json.NewDecoder(r.Body).Decode(&groups); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid payload")
		return
	}
	for idx, g := range groups {
		g.SortOrder = idx + 1
		_ = s.store.UpdateGroup(g)
	}
	updated, _ := s.store.ListGroups()
	writeJSON(w, http.StatusOK, updated)
}

// --- Nodes & Probing ---

func (s *Server) handleListNodes(w http.ResponseWriter, r *http.Request) {
	nodes, err := s.store.ListNodes()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, nodes)
}

func (s *Server) handleCreateNode(w http.ResponseWriter, r *http.Request) {
	var n model.Node
	if err := json.NewDecoder(r.Body).Decode(&n); err != nil || strings.TrimSpace(n.Name) == "" {
		writeJSONError(w, http.StatusBadRequest, "node name is required")
		return
	}
	created, err := s.store.CreateNode(n)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if created.ProbeEnabled {
		go func(id string) {
			_, _ = s.prober.ProbeNodeNow(context.Background(), id)
		}(created.ID)
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleUpdateNode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var n model.Node
	if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid payload")
		return
	}
	n.ID = id
	updated, err := s.store.UpdateNode(n)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if updated.ProbeEnabled {
		go func(nodeID string) {
			_, _ = s.prober.ProbeNodeNow(context.Background(), nodeID)
		}(updated.ID)
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleDeleteNode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.DeleteNode(id); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleProbeSingleNode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	res, err := s.prober.ProbeNodeNow(r.Context(), id)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleProbeAllNodes(w http.ResponseWriter, r *http.Request) {
	s.prober.ProbeAllNow(context.Background())
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleRegenerateSecret(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	existing, err := s.store.GetNode(id)
	if err != nil || existing == nil {
		writeJSONError(w, http.StatusNotFound, "node not found")
		return
	}
	existing.AgentSecret = database.GenerateSecret()
	updated, err := s.store.UpdateNode(*existing)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// --- Canvas & Edges ---

type canvasSyncRequest struct {
	Positions []database.NodeLayoutPatch `json:"positions"`
	Edges     []model.Edge               `json:"edges"`
}

func (s *Server) handleSyncCanvas(w http.ResponseWriter, r *http.Request) {
	var req canvasSyncRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if err := s.store.SyncCanvasLayout(req.Positions, req.Edges); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleCreateEdge(w http.ResponseWriter, r *http.Request) {
	var e model.Edge
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid payload")
		return
	}
	created, err := s.store.CreateEdge(e)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleDeleteEdge(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.DeleteEdge(id); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// --- Assets & Favicon ---

func (s *Server) handleListAssets(w http.ResponseWriter, r *http.Request) {
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	assets, err := s.store.ListAssets(category)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, assets)
}

var allowedAssetExts = map[string]bool{
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".webp": true,
	".gif":  true,
	".svg":  true,
	".ico":  true,
}

func (s *Server) handleUploadAsset(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(20 << 20); err != nil {
		writeJSONError(w, http.StatusBadRequest, "file too large (max 20MB)")
		return
	}

	category := strings.TrimSpace(r.FormValue("category"))
	if category != "background" && category != "icon" {
		writeJSONError(w, http.StatusBadRequest, "category must be 'background' or 'icon'")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "missing file field")
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !allowedAssetExts[ext] {
		writeJSONError(w, http.StatusBadRequest, "unsupported image format")
		return
	}

	subFolder := "icons"
	if category == "background" {
		subFolder = "backgrounds"
	}

	filename := uuid.NewString() + ext
	relDisk := filepath.Join("uploads", subFolder, filename)
	fullDisk := filepath.Join(s.store.DataDir(), relDisk)

	dst, err := os.Create(fullDisk)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to create file")
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to write file")
		return
	}

	displayName := strings.TrimSpace(r.FormValue("name"))
	if displayName == "" {
		displayName = strings.TrimSuffix(header.Filename, filepath.Ext(header.Filename))
	}

	created, err := s.store.CreateAsset(model.Asset{
		Category:  category,
		Name:      displayName,
		URLPath:   "/uploads/" + subFolder + "/" + filename,
		DiskPath:  relDisk,
		IsBuiltin: false,
	})
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleDeleteAsset(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	asset, err := s.store.GetAsset(id)
	if err != nil || asset == nil {
		writeJSONError(w, http.StatusNotFound, "asset not found")
		return
	}
	if asset.IsBuiltin {
		writeJSONError(w, http.StatusBadRequest, "built-in assets cannot be deleted")
		return
	}
	if asset.DiskPath != "" {
		_ = os.Remove(filepath.Join(s.store.DataDir(), asset.DiskPath))
	}
	if err := s.store.DeleteAsset(id); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleFetchFavicon(w http.ResponseWriter, r *http.Request) {
	rawURL := strings.TrimSpace(r.URL.Query().Get("url"))
	if rawURL == "" {
		writeJSONError(w, http.StatusBadRequest, "missing url parameter")
		return
	}
	if !strings.HasPrefix(strings.ToLower(rawURL), "http://") && !strings.HasPrefix(strings.ToLower(rawURL), "https://") {
		rawURL = "http://" + rawURL
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Host == "" {
		writeJSONError(w, http.StatusBadRequest, "invalid url")
		return
	}

	favURL := fmt.Sprintf("%s://%s/favicon.ico", parsed.Scheme, parsed.Host)
	client := &http.Client{
		Timeout: 6 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec
		},
	}
	resp, err := client.Get(favURL)
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 400 {
			filename := uuid.NewString() + ".ico"
			relDisk := filepath.Join("uploads", "icons", filename)
			fullDisk := filepath.Join(s.store.DataDir(), relDisk)
			if out, createErr := os.Create(fullDisk); createErr == nil {
				_, _ = io.CopyN(out, resp.Body, 2<<20)
				_ = out.Close()
				asset, _ := s.store.CreateAsset(model.Asset{
					Category: "icon",
					Name:     parsed.Hostname(),
					URLPath:  "/uploads/icons/" + filename,
					DiskPath: relDisk,
				})
				writeJSON(w, http.StatusOK, map[string]any{"icon_url": asset.URLPath, "asset": asset})
				return
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{"icon_url": favURL})
}

// --- Agent Install Script & Binary Download Endpoints ---

func (s *Server) handleInstallScriptSh(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	scriptPath := filepath.Join("scripts", "install-agent.sh")
	if b, err := os.ReadFile(scriptPath); err == nil {
		_, _ = w.Write(b)
		return
	}
	_, _ = w.Write([]byte("#!/bin/sh\necho 'Please use the ServerAlive agent binary with -s <host:port> -k <secret>'\n"))
}

func (s *Server) handleInstallScriptPs1(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	scriptPath := filepath.Join("scripts", "install-agent.ps1")
	if b, err := os.ReadFile(scriptPath); err == nil {
		_, _ = w.Write(b)
		return
	}
	_, _ = w.Write([]byte("Write-Host 'Please run serveralive-agent.exe -s <host:port> -k <secret>'\n"))
}

func (s *Server) handleDownloadAgentBinary(w http.ResponseWriter, r *http.Request) {
	filename := filepath.Base(r.PathValue("filename"))
	if filename == "" || strings.Contains(filename, "..") {
		http.NotFound(w, r)
		return
	}
	candidate := filepath.Join("dist", "agents", filename)
	if _, err := os.Stat(candidate); err != nil {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, candidate)
}

// --- Helpers ---

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{
		"error": msg,
	})
}
