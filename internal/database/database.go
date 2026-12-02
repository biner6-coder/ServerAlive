package database

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"

	"serveralive/internal/model"
)

// Store wraps the SQLite database connection and provides domain data access.
type Store struct {
	db      *sql.DB
	dataDir string
}

// Open initializes the data directories, opens SQLite in WAL mode, and runs schema migrations.
func Open(dataDir string) (*Store, error) {
	dirs := []string{
		dataDir,
		filepath.Join(dataDir, "uploads", "backgrounds"),
		filepath.Join(dataDir, "uploads", "icons"),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0755); err != nil {
			return nil, fmt.Errorf("create data directory %s: %w", d, err)
		}
	}

	dbPath := filepath.Join(dataDir, "serveralive.db")
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)", filepath.ToSlash(dbPath))
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	s := &Store{db: db, dataDir: dataDir}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) DataDir() string {
	return s.dataDir
}

func (s *Store) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS sys_settings (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS groups (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	icon TEXT NOT NULL DEFAULT 'folder',
	sort_order INTEGER NOT NULL DEFAULT 0,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS nodes (
	id TEXT PRIMARY KEY,
	node_type TEXT NOT NULL,
	group_id TEXT NOT NULL DEFAULT '',
	name TEXT NOT NULL,
	icon TEXT NOT NULL DEFAULT '',
	remark TEXT NOT NULL DEFAULT '',
	pos_x REAL NOT NULL DEFAULT 0,
	pos_y REAL NOT NULL DEFAULT 0,
	width REAL NOT NULL DEFAULT 220,
	height REAL NOT NULL DEFAULT 90,
	sort_order INTEGER NOT NULL DEFAULT 0,
	lan_url TEXT NOT NULL DEFAULT '',
	wan_url TEXT NOT NULL DEFAULT '',
	open_method TEXT NOT NULL DEFAULT '_blank',
	probe_enabled INTEGER NOT NULL DEFAULT 0,
	probe_target TEXT NOT NULL DEFAULT 'lan',
	probe_interval_sec INTEGER NOT NULL DEFAULT 3600,
	skip_tls_verify INTEGER NOT NULL DEFAULT 1,
	status TEXT NOT NULL DEFAULT 'unknown',
	last_latency_ms INTEGER NOT NULL DEFAULT 0,
	last_check_at DATETIME,
	last_error TEXT NOT NULL DEFAULT '',
	agent_secret TEXT NOT NULL DEFAULT '',
	host_meta_json TEXT NOT NULL DEFAULT '{}',
	extra_json TEXT NOT NULL DEFAULT '{}',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS edges (
	id TEXT PRIMARY KEY,
	source_id TEXT NOT NULL,
	target_id TEXT NOT NULL,
	source_handle TEXT NOT NULL DEFAULT '',
	target_handle TEXT NOT NULL DEFAULT '',
	edge_type TEXT NOT NULL DEFAULT 'unifi',
	animated INTEGER NOT NULL DEFAULT 1,
	label TEXT NOT NULL DEFAULT '',
	FOREIGN KEY(source_id) REFERENCES nodes(id) ON DELETE CASCADE,
	FOREIGN KEY(target_id) REFERENCES nodes(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS assets (
	id TEXT PRIMARY KEY,
	category TEXT NOT NULL,
	name TEXT NOT NULL,
	url_path TEXT NOT NULL,
	disk_path TEXT NOT NULL DEFAULT '',
	is_builtin INTEGER NOT NULL DEFAULT 0,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	_, err := s.db.Exec(schema)
	if err != nil {
		return fmt.Errorf("migrate schema: %w", err)
	}

	// Ensure JWT signing secret exists in sys_settings
	if secret, _ := s.GetRawSetting("jwt_secret"); secret == "" {
		buf := make([]byte, 32)
		_, _ = rand.Read(buf)
		_ = s.SetRawSetting("jwt_secret", hex.EncodeToString(buf))
	}

	return nil
}

// GetRawSetting fetches a single key from sys_settings.
func (s *Store) GetRawSetting(key string) (string, error) {
	var val string
	err := s.db.QueryRow(`SELECT value FROM sys_settings WHERE key = ?`, key).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return val, err
}

// SetRawSetting upserts a single key into sys_settings.
func (s *Store) SetRawSetting(key, value string) error {
	_, err := s.db.Exec(`
		INSERT INTO sys_settings (key, value, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = CURRENT_TIMESTAMP
	`, key, value)
	return err
}

func (s *Store) GetPasswordHash() (string, error) {
	return s.GetRawSetting("admin_password_hash")
}

func (s *Store) SetPasswordHash(hash string) error {
	return s.SetRawSetting("admin_password_hash", hash)
}

// DefaultSystemSettings returns out-of-the-box system preferences.
func DefaultSystemSettings() model.SystemSettings {
	return model.SystemSettings{
		Initialized:             false,
		AppName:                 "ServerAlive",
		Language:                "zh-CN",
		AuthEnabled:             false,
		AdminUsername:           "admin",
		ThemeMode:               "dark",
		ThemePalette:            "emerald",
		DefaultView:             "canvas",
		NetworkMode:             "lan",
		ToolbarDock:             "left",
		CanvasLocked:            false,
		BgType:                  "image",
		BgValue:                 "/builtin-assets/Background.jpg",
		BgBlur:                  6,
		BgOverlay:               45,
		DefaultProbeIntervalSec: 3600,
		Clock: model.ClockConfig{
			Enabled:     true,
			Timezone:    "local",
			Use24Hour:   true,
			ShowSeconds: true,
			ShowDate:    true,
			Style:       "capsule",
			Position:    "top-center",
		},
	}
}

// GetSystemSettings reads all structured settings with sensible defaults.
func (s *Store) GetSystemSettings() (model.SystemSettings, error) {
	cfg := DefaultSystemSettings()
	rows, err := s.db.Query(`SELECT key, value FROM sys_settings`)
	if err != nil {
		return cfg, err
	}
	defer rows.Close()

	kv := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err == nil {
			kv[k] = v
		}
	}

	if v, ok := kv["initialized"]; ok {
		cfg.Initialized = v == "true"
	}
	if v, ok := kv["app_name"]; ok && v != "" {
		cfg.AppName = v
	}
	if v, ok := kv["language"]; ok && v != "" {
		cfg.Language = v
	}
	if v, ok := kv["auth_enabled"]; ok {
		cfg.AuthEnabled = v == "true"
	}
	if v, ok := kv["admin_username"]; ok && v != "" {
		cfg.AdminUsername = v
	}
	if v, ok := kv["theme_mode"]; ok && v != "" {
		cfg.ThemeMode = v
	}
	if v, ok := kv["theme_palette"]; ok && v != "" {
		cfg.ThemePalette = v
	}
	if v, ok := kv["default_view"]; ok && v != "" {
		cfg.DefaultView = v
	}
	if v, ok := kv["network_mode"]; ok && v != "" {
		cfg.NetworkMode = v
	}
	if v, ok := kv["toolbar_dock"]; ok && v != "" {
		cfg.ToolbarDock = v
	}
	if v, ok := kv["canvas_locked"]; ok {
		cfg.CanvasLocked = v == "true"
	}
	if v, ok := kv["bg_type"]; ok && v != "" {
		cfg.BgType = v
	}
	if v, ok := kv["bg_value"]; ok && v != "" {
		cfg.BgValue = v
	}
	if v, ok := kv["bg_blur"]; ok {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.BgBlur = n
		}
	}
	if v, ok := kv["bg_overlay"]; ok {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.BgOverlay = n
		}
	}
	if v, ok := kv["default_probe_interval_sec"]; ok {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.DefaultProbeIntervalSec = n
		}
	}
	if v, ok := kv["clock_json"]; ok && v != "" {
		_ = json.Unmarshal([]byte(v), &cfg.Clock)
	}

	return cfg, nil
}

// SaveSystemSettings persists SystemSettings into sys_settings inside a transaction.
func (s *Store) SaveSystemSettings(cfg model.SystemSettings) error {
	clockBytes, _ := json.Marshal(cfg.Clock)
	pairs := map[string]string{
		"initialized":                strconv.FormatBool(cfg.Initialized),
		"app_name":                   cfg.AppName,
		"language":                   cfg.Language,
		"auth_enabled":               strconv.FormatBool(cfg.AuthEnabled),
		"admin_username":             cfg.AdminUsername,
		"theme_mode":                 cfg.ThemeMode,
		"theme_palette":              cfg.ThemePalette,
		"default_view":               cfg.DefaultView,
		"network_mode":               cfg.NetworkMode,
		"toolbar_dock":               cfg.ToolbarDock,
		"canvas_locked":              strconv.FormatBool(cfg.CanvasLocked),
		"bg_type":                    cfg.BgType,
		"bg_value":                   cfg.BgValue,
		"bg_blur":                    strconv.Itoa(cfg.BgBlur),
		"bg_overlay":                 strconv.Itoa(cfg.BgOverlay),
		"default_probe_interval_sec": strconv.Itoa(cfg.DefaultProbeIntervalSec),
		"clock_json":                 string(clockBytes),
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO sys_settings (key, value, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = CURRENT_TIMESTAMP
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for k, v := range pairs {
		if _, err := stmt.Exec(k, v); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// --- Groups CRUD ---

func (s *Store) ListGroups() ([]model.Group, error) {
	rows, err := s.db.Query(`SELECT id, name, icon, sort_order, created_at FROM groups ORDER BY sort_order ASC, created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]model.Group, 0)
	for rows.Next() {
		var g model.Group
		if err := rows.Scan(&g.ID, &g.Name, &g.Icon, &g.SortOrder, &g.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, nil
}

func (s *Store) CreateGroup(g model.Group) (model.Group, error) {
	if g.ID == "" {
		g.ID = uuid.NewString()
	}
	if g.Icon == "" {
		g.Icon = "folder"
	}
	g.CreatedAt = time.Now()
	_, err := s.db.Exec(`INSERT INTO groups (id, name, icon, sort_order, created_at) VALUES (?, ?, ?, ?, ?)`,
		g.ID, g.Name, g.Icon, g.SortOrder, g.CreatedAt)
	return g, err
}

func (s *Store) UpdateGroup(g model.Group) error {
	_, err := s.db.Exec(`UPDATE groups SET name = ?, icon = ?, sort_order = ? WHERE id = ?`,
		g.Name, g.Icon, g.SortOrder, g.ID)
	return err
}

func (s *Store) DeleteGroup(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`UPDATE nodes SET group_id = '' WHERE group_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM groups WHERE id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// --- Nodes CRUD ---

func GenerateSecret() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func scanNode(scanner interface {
	Scan(dest ...any) error
}) (model.Node, error) {
	var n model.Node
	var probeEnabled, skipTLS int
	var lastCheck sql.NullTime
	err := scanner.Scan(
		&n.ID, &n.NodeType, &n.GroupID, &n.Name, &n.Icon, &n.Remark,
		&n.PosX, &n.PosY, &n.Width, &n.Height, &n.SortOrder,
		&n.LanURL, &n.WanURL, &n.OpenMethod, &probeEnabled, &n.ProbeTarget,
		&n.ProbeIntervalSec, &skipTLS, &n.Status, &n.LastLatencyMs,
		&lastCheck, &n.LastError, &n.AgentSecret, &n.HostMetaJSON, &n.ExtraJSON,
		&n.CreatedAt, &n.UpdatedAt,
	)
	if err != nil {
		return n, err
	}
	n.ProbeEnabled = probeEnabled != 0
	n.SkipTLSVerify = skipTLS != 0
	if lastCheck.Valid {
		t := lastCheck.Time
		n.LastCheckAt = &t
	}
	return n, nil
}

const nodeColumns = `
	id, node_type, group_id, name, icon, remark,
	pos_x, pos_y, width, height, sort_order,
	lan_url, wan_url, open_method, probe_enabled, probe_target,
	probe_interval_sec, skip_tls_verify, status, last_latency_ms,
	last_check_at, last_error, agent_secret, host_meta_json, extra_json,
	created_at, updated_at
`

func (s *Store) ListNodes() ([]model.Node, error) {
	rows, err := s.db.Query(`SELECT ` + nodeColumns + ` FROM nodes ORDER BY sort_order ASC, created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]model.Node, 0)
	for rows.Next() {
		n, err := scanNode(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

func (s *Store) GetNode(id string) (*model.Node, error) {
	row := s.db.QueryRow(`SELECT `+nodeColumns+` FROM nodes WHERE id = ?`, id)
	n, err := scanNode(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (s *Store) GetHostNodeBySecret(secret string) (*model.Node, error) {
	if secret == "" {
		return nil, nil
	}
	row := s.db.QueryRow(`SELECT `+nodeColumns+` FROM nodes WHERE node_type = 'host' AND agent_secret = ?`, secret)
	n, err := scanNode(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func normalizeNodeDefaults(n *model.Node) {
	if n.ID == "" {
		n.ID = uuid.NewString()
	}
	if n.OpenMethod == "" {
		n.OpenMethod = "_blank"
	}
	if n.ProbeTarget == "" {
		n.ProbeTarget = "lan"
	}
	if n.ProbeIntervalSec <= 0 {
		n.ProbeIntervalSec = 3600
	}
	if n.Width <= 0 {
		n.Width = 220
	}
	if n.Height <= 0 {
		n.Height = 90
	}
	if n.Status == "" {
		if n.NodeType == model.NodeTypeHost {
			n.Status = model.StatusOffline
		} else if n.ProbeEnabled {
			n.Status = model.StatusUnknown
		} else {
			n.Status = model.StatusOnline
		}
	}
	if n.NodeType == model.NodeTypeHost && n.AgentSecret == "" {
		n.AgentSecret = GenerateSecret()
	}
	if n.HostMetaJSON == "" {
		n.HostMetaJSON = "{}"
	}
	if n.ExtraJSON == "" {
		n.ExtraJSON = "{}"
	}
}

func (s *Store) CreateNode(n model.Node) (model.Node, error) {
	normalizeNodeDefaults(&n)
	now := time.Now()
	n.CreatedAt = now
	n.UpdatedAt = now

	probeInt := 0
	if n.ProbeEnabled {
		probeInt = 1
	}
	skipInt := 0
	if n.SkipTLSVerify {
		skipInt = 1
	}

	_, err := s.db.Exec(`
		INSERT INTO nodes (
			id, node_type, group_id, name, icon, remark,
			pos_x, pos_y, width, height, sort_order,
			lan_url, wan_url, open_method, probe_enabled, probe_target,
			probe_interval_sec, skip_tls_verify, status, last_latency_ms,
			last_check_at, last_error, agent_secret, host_meta_json, extra_json,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		n.ID, n.NodeType, n.GroupID, n.Name, n.Icon, n.Remark,
		n.PosX, n.PosY, n.Width, n.Height, n.SortOrder,
		n.LanURL, n.WanURL, n.OpenMethod, probeInt, n.ProbeTarget,
		n.ProbeIntervalSec, skipInt, n.Status, n.LastLatencyMs,
		n.LastCheckAt, n.LastError, n.AgentSecret, n.HostMetaJSON, n.ExtraJSON,
		n.CreatedAt, n.UpdatedAt,
	)
	return n, err
}

func (s *Store) UpdateNode(n model.Node) (model.Node, error) {
	existing, err := s.GetNode(n.ID)
	if err != nil {
		return n, err
	}
	if existing == nil {
		return n, errors.New("node not found")
	}

	if n.AgentSecret == "" {
		n.AgentSecret = existing.AgentSecret
	}
	if n.NodeType == model.NodeTypeHost && n.AgentSecret == "" {
		n.AgentSecret = GenerateSecret()
	}
	if n.HostMetaJSON == "" {
		n.HostMetaJSON = existing.HostMetaJSON
	}
	if n.ExtraJSON == "" {
		n.ExtraJSON = existing.ExtraJSON
	}
	if n.Status == "" {
		n.Status = existing.Status
	}
	if n.ProbeIntervalSec <= 0 {
		n.ProbeIntervalSec = 3600
	}
	if n.OpenMethod == "" {
		n.OpenMethod = "_blank"
	}
	if n.ProbeTarget == "" {
		n.ProbeTarget = "lan"
	}
	n.LastLatencyMs = existing.LastLatencyMs
	n.LastCheckAt = existing.LastCheckAt
	n.LastError = existing.LastError
	n.CreatedAt = existing.CreatedAt
	n.UpdatedAt = time.Now()

	probeInt := 0
	if n.ProbeEnabled {
		probeInt = 1
	}
	skipInt := 0
	if n.SkipTLSVerify {
		skipInt = 1
	}

	_, err = s.db.Exec(`
		UPDATE nodes SET
			node_type = ?, group_id = ?, name = ?, icon = ?, remark = ?,
			pos_x = ?, pos_y = ?, width = ?, height = ?, sort_order = ?,
			lan_url = ?, wan_url = ?, open_method = ?, probe_enabled = ?, probe_target = ?,
			probe_interval_sec = ?, skip_tls_verify = ?, status = ?, agent_secret = ?,
			host_meta_json = ?, extra_json = ?, updated_at = ?
		WHERE id = ?
	`,
		n.NodeType, n.GroupID, n.Name, n.Icon, n.Remark,
		n.PosX, n.PosY, n.Width, n.Height, n.SortOrder,
		n.LanURL, n.WanURL, n.OpenMethod, probeInt, n.ProbeTarget,
		n.ProbeIntervalSec, skipInt, n.Status, n.AgentSecret,
		n.HostMetaJSON, n.ExtraJSON, n.UpdatedAt, n.ID,
	)
	return n, err
}

// NodeLayoutPatch represents position/dimension changes on the canvas.
type NodeLayoutPatch struct {
	ID     string  `json:"id"`
	PosX   float64 `json:"pos_x"`
	PosY   float64 `json:"pos_y"`
	Width  float64 `json:"width,omitempty"`
	Height float64 `json:"height,omitempty"`
}

func (s *Store) BatchUpdateNodePositions(patches []NodeLayoutPatch) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		UPDATE nodes SET
			pos_x = ?,
			pos_y = ?,
			width = CASE WHEN ? > 0 THEN ? ELSE width END,
			height = CASE WHEN ? > 0 THEN ? ELSE height END,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, p := range patches {
		if _, err := stmt.Exec(p.PosX, p.PosY, p.Width, p.Width, p.Height, p.Height, p.ID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) UpdateNodeProbeResult(id string, status model.NodeStatus, latencyMs int64, errMsg string, checkedAt time.Time) error {
	_, err := s.db.Exec(`
		UPDATE nodes SET status = ?, last_latency_ms = ?, last_error = ?, last_check_at = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, status, latencyMs, errMsg, checkedAt, id)
	return err
}

func (s *Store) UpdateHostStatusAndMeta(id string, status model.NodeStatus, metaJSON string, seenAt *time.Time) error {
	if metaJSON != "" {
		_, err := s.db.Exec(`
			UPDATE nodes SET status = ?, host_meta_json = ?, last_check_at = COALESCE(?, last_check_at), updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, status, metaJSON, seenAt, id)
		return err
	}
	_, err := s.db.Exec(`
		UPDATE nodes SET status = ?, last_check_at = COALESCE(?, last_check_at), updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, status, seenAt, id)
	return err
}

func (s *Store) DeleteNode(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM edges WHERE source_id = ? OR target_id = ?`, id, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM nodes WHERE id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// --- Edges CRUD ---

func (s *Store) ListEdges() ([]model.Edge, error) {
	rows, err := s.db.Query(`SELECT id, source_id, target_id, source_handle, target_handle, edge_type, animated, label FROM edges`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]model.Edge, 0)
	for rows.Next() {
		var e model.Edge
		var anim int
		if err := rows.Scan(&e.ID, &e.SourceID, &e.TargetID, &e.SourceHandle, &e.TargetHandle, &e.EdgeType, &anim, &e.Label); err != nil {
			return nil, err
		}
		e.Animated = anim != 0
		out = append(out, e)
	}
	return out, nil
}

func (s *Store) CreateEdge(e model.Edge) (model.Edge, error) {
	if e.ID == "" {
		e.ID = uuid.NewString()
	}
	if e.EdgeType == "" {
		e.EdgeType = "unifi"
	}
	anim := 0
	if e.Animated {
		anim = 1
	}
	_, err := s.db.Exec(`
		INSERT INTO edges (id, source_id, target_id, source_handle, target_handle, edge_type, animated, label)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, e.ID, e.SourceID, e.TargetID, e.SourceHandle, e.TargetHandle, e.EdgeType, anim, e.Label)
	return e, err
}

func (s *Store) DeleteEdge(id string) error {
	_, err := s.db.Exec(`DELETE FROM edges WHERE id = ?`, id)
	return err
}

// SyncCanvasLayout persists node positions and full edge list (used by Undo/Redo & canvas sync).
func (s *Store) SyncCanvasLayout(patches []NodeLayoutPatch, edges []model.Edge) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if len(patches) > 0 {
		stmt, err := tx.Prepare(`
			UPDATE nodes SET
				pos_x = ?,
				pos_y = ?,
				width = CASE WHEN ? > 0 THEN ? ELSE width END,
				height = CASE WHEN ? > 0 THEN ? ELSE height END,
				updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`)
		if err != nil {
			return err
		}
		for _, p := range patches {
			if _, err := stmt.Exec(p.PosX, p.PosY, p.Width, p.Width, p.Height, p.Height, p.ID); err != nil {
				stmt.Close()
				return err
			}
		}
		stmt.Close()
	}

	if edges != nil {
		if _, err := tx.Exec(`DELETE FROM edges`); err != nil {
			return err
		}
		edgeStmt, err := tx.Prepare(`
			INSERT INTO edges (id, source_id, target_id, source_handle, target_handle, edge_type, animated, label)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`)
		if err != nil {
			return err
		}
		for _, e := range edges {
			if e.ID == "" {
				e.ID = uuid.NewString()
			}
			if e.EdgeType == "" {
				e.EdgeType = "unifi"
			}
			anim := 0
			if e.Animated {
				anim = 1
			}
			// Ignore dangling edges if node was deleted concurrently
			_, _ = edgeStmt.Exec(e.ID, e.SourceID, e.TargetID, e.SourceHandle, e.TargetHandle, e.EdgeType, anim, e.Label)
		}
		edgeStmt.Close()
	}

	return tx.Commit()
}

// --- Assets CRUD ---

func (s *Store) ListAssets(category string) ([]model.Asset, error) {
	query := `SELECT id, category, name, url_path, disk_path, is_builtin, created_at FROM assets`
	var args []any
	if category != "" {
		query += ` WHERE category = ?`
		args = append(args, category)
	}
	query += ` ORDER BY is_builtin DESC, created_at DESC`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]model.Asset, 0)
	for rows.Next() {
		var a model.Asset
		var builtin int
		if err := rows.Scan(&a.ID, &a.Category, &a.Name, &a.URLPath, &a.DiskPath, &builtin, &a.CreatedAt); err != nil {
			return nil, err
		}
		a.IsBuiltin = builtin != 0
		out = append(out, a)
	}
	return out, nil
}

func (s *Store) GetAsset(id string) (*model.Asset, error) {
	var a model.Asset
	var builtin int
	err := s.db.QueryRow(`SELECT id, category, name, url_path, disk_path, is_builtin, created_at FROM assets WHERE id = ?`, id).
		Scan(&a.ID, &a.Category, &a.Name, &a.URLPath, &a.DiskPath, &builtin, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	a.IsBuiltin = builtin != 0
	return &a, nil
}

func (s *Store) CreateAsset(a model.Asset) (model.Asset, error) {
	if a.ID == "" {
		a.ID = uuid.NewString()
	}
	a.CreatedAt = time.Now()
	builtin := 0
	if a.IsBuiltin {
		builtin = 1
	}
	_, err := s.db.Exec(`
		INSERT INTO assets (id, category, name, url_path, disk_path, is_builtin, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, a.ID, a.Category, a.Name, a.URLPath, a.DiskPath, builtin, a.CreatedAt)
	return a, err
}

func (s *Store) DeleteAsset(id string) error {
	_, err := s.db.Exec(`DELETE FROM assets WHERE id = ? AND is_builtin = 0`, id)
	return err
}
