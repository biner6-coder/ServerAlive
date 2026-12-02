package model

import "time"

// NodeType enumerates supported canvas/panel element categories.
type NodeType string

const (
	NodeTypeDevice     NodeType = "device"      // Optical modem, router, switch, TV, PC, etc.
	NodeTypeHost       NodeType = "host"        // Agent-monitored host (Linux/Windows/macOS/NAS)
	NodeTypeService    NodeType = "service"     // Web UI service checked directly by Server
	NodeTypeGroupFrame NodeType = "group_frame" // Obsidian/draw.io style visual group container
	NodeTypeNote       NodeType = "note"        // Sticky note / remark card on the canvas
)

// NodeStatus represents green/red/neutral health indicator states.
type NodeStatus string

const (
	StatusOnline  NodeStatus = "online"  // Green indicator
	StatusOffline NodeStatus = "offline" // Red indicator
	StatusUnknown NodeStatus = "unknown" // Neutral/unchecked indicator
)

// Group organizes services and nodes (Sun-Panel v1 style).
type Group struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Icon      string    `json:"icon"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
}

// Node represents any item placed on the topology canvas and/or group card view.
type Node struct {
	ID               string     `json:"id"`
	NodeType         NodeType   `json:"node_type"`
	GroupID          string     `json:"group_id"`
	Name             string     `json:"name"`
	Icon             string     `json:"icon"`
	Remark           string     `json:"remark"`
	PosX             float64    `json:"pos_x"`
	PosY             float64    `json:"pos_y"`
	Width            float64    `json:"width"`
	Height           float64    `json:"height"`
	SortOrder        int        `json:"sort_order"`
	LanURL           string     `json:"lan_url"`
	WanURL           string     `json:"wan_url"`
	OpenMethod       string     `json:"open_method"`        // "_blank" or "_self"
	ProbeEnabled     bool       `json:"probe_enabled"`      // Server HTTP probe toggle
	ProbeTarget      string     `json:"probe_target"`       // "lan", "wan", or "both"
	ProbeIntervalSec int        `json:"probe_interval_sec"` // Default 3600 (1 hour)
	SkipTLSVerify    bool       `json:"skip_tls_verify"`
	Status           NodeStatus `json:"status"`
	LastLatencyMs    int64      `json:"last_latency_ms"`
	LastCheckAt      *time.Time `json:"last_check_at"`
	LastError        string     `json:"last_error"`
	AgentSecret      string     `json:"agent_secret,omitempty"` // Masked or included for authenticated admin
	HostMetaJSON     string     `json:"host_meta_json"`
	ExtraJSON        string     `json:"extra_json"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// Edge represents a topology link between two canvas nodes.
type Edge struct {
	ID           string `json:"id"`
	SourceID     string `json:"source_id"`
	TargetID     string `json:"target_id"`
	SourceHandle string `json:"source_handle"`
	TargetHandle string `json:"target_handle"`
	EdgeType     string `json:"edge_type"` // "unifi", "smoothstep", "straight"
	Animated     bool   `json:"animated"`
	Label        string `json:"label"`
}

// Asset represents a builtin or user-uploaded background image or custom icon.
type Asset struct {
	ID        string    `json:"id"`
	Category  string    `json:"category"` // "background" or "icon"
	Name      string    `json:"name"`
	URLPath   string    `json:"url_path"`
	DiskPath  string    `json:"disk_path"`
	IsBuiltin bool      `json:"is_builtin"`
	CreatedAt time.Time `json:"created_at"`
}

// ClockConfig controls the customizable clock widget on the homepage.
type ClockConfig struct {
	Enabled     bool   `json:"enabled"`
	Timezone    string `json:"timezone"`     // e.g. "Asia/Shanghai" or "local"
	Use24Hour   bool   `json:"use_24_hour"`  // true = 24h, false = 12h
	ShowSeconds bool   `json:"show_seconds"` // Display seconds
	ShowDate    bool   `json:"show_date"`    // Display date and weekday
	Style       string `json:"style"`        // "minimal", "flip", "analog", "capsule"
	Position    string `json:"position"`     // "top-center", "top-left", "top-right", "bottom-left", "bottom-right"
}

// SystemSettings aggregates user-configurable preferences stored in sys_settings.
type SystemSettings struct {
	Initialized             bool        `json:"initialized"`
	AppName                 string      `json:"app_name"`
	Language                string      `json:"language"` // "zh-CN", "zh-TW", "en-US"
	AuthEnabled             bool        `json:"auth_enabled"`
	AdminUsername           string      `json:"admin_username"`
	ThemeMode               string      `json:"theme_mode"`    // "dark", "light", "system"
	ThemePalette            string      `json:"theme_palette"` // "emerald", "unifi", "violet", "amber", "slate"
	DefaultView             string      `json:"default_view"`  // "canvas" or "cards"
	NetworkMode             string      `json:"network_mode"`  // "lan" or "wan"
	ToolbarDock             string      `json:"toolbar_dock"`  // "left", "right", "floating"
	CanvasLocked            bool        `json:"canvas_locked"`
	BgType                  string      `json:"bg_type"`    // "image" or "solid"
	BgValue                 string      `json:"bg_value"`   // URL path or CSS color
	BgBlur                  int         `json:"bg_blur"`    // 0 ~ 24 px
	BgOverlay               int         `json:"bg_overlay"` // 0 ~ 85 %
	DefaultProbeIntervalSec int         `json:"default_probe_interval_sec"`
	Clock                   ClockConfig `json:"clock"`
}
