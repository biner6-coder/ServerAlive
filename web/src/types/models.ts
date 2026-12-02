export type NodeType = 'device' | 'host' | 'service' | 'group_frame' | 'note'
export type NodeStatus = 'online' | 'offline' | 'unknown'
export type SupportedLocale = 'zh-CN' | 'zh-TW' | 'en-US'
export type ThemeMode = 'dark' | 'light' | 'system'
export type ThemePalette = 'emerald' | 'unifi' | 'violet' | 'amber' | 'slate'
export type ToolbarDock = 'left' | 'right' | 'floating'

export interface ClockConfig {
  enabled: boolean
  timezone: string
  use_24_hour: boolean
  show_seconds: boolean
  show_date: boolean
  style: 'minimal' | 'flip' | 'capsule' | 'analog'
  position: 'top-center' | 'top-left' | 'top-right' | 'bottom-left' | 'bottom-right'
}

export interface SystemSettings {
  initialized: boolean
  app_name: string
  language: SupportedLocale
  auth_enabled: boolean
  admin_username: string
  theme_mode: ThemeMode
  theme_palette: ThemePalette
  default_view: 'canvas' | 'cards'
  network_mode: 'lan' | 'wan'
  toolbar_dock: ToolbarDock
  canvas_locked: boolean
  bg_type: 'image' | 'solid'
  bg_value: string
  bg_blur: number
  bg_overlay: number
  default_probe_interval_sec: number
  clock: ClockConfig
}

export interface PublicMeta {
  app_name: string
  language: SupportedLocale
  auth_enabled: boolean
  theme_mode: ThemeMode
  theme_palette: ThemePalette
  bg_type: 'image' | 'solid'
  bg_value: string
  bg_blur: number
  bg_overlay: number
}

export interface Group {
  id: string
  name: string
  icon: string
  sort_order: number
  created_at?: string
}

export interface NodeItem {
  id: string
  node_type: NodeType
  group_id: string
  name: string
  icon: string
  remark: string
  pos_x: number
  pos_y: number
  width: number
  height: number
  sort_order: number
  lan_url: string
  wan_url: string
  open_method: '_blank' | '_self'
  probe_enabled: boolean
  probe_target: 'lan' | 'wan' | 'both'
  probe_interval_sec: number
  skip_tls_verify: boolean
  status: NodeStatus
  last_latency_ms: number
  last_check_at: string | null
  last_error: string
  agent_secret?: string
  host_meta_json: string
  extra_json: string
}

export interface EdgeItem {
  id: string
  source_id: string
  target_id: string
  source_handle: string
  target_handle: string
  edge_type: string
  animated: boolean
  label: string
}

export interface AssetItem {
  id: string
  category: 'background' | 'icon'
  name: string
  url_path: string
  disk_path: string
  is_builtin: boolean
  created_at: string
}

export interface AgentHandshake {
  hostname: string
  os: string
  platform: string
  arch: string
  cpu_model: string
  cpu_cores: number
  mem_total_bytes: number
  agent_version: string
}

export interface HostMetrics {
  timestamp: number
  cpu_percent: number
  mem_used_bytes: number
  mem_total_bytes: number
  mem_percent: number
  net_rx_speed_bps: number
  net_tx_speed_bps: number
  net_rx_total_bytes: number
  net_tx_total_bytes: number
  uptime_seconds: number
}

export interface LiveHostPayload {
  node_id: string
  status: NodeStatus
  handshake?: AgentHandshake
  metrics?: HostMetrics
  seen_at: string
}

export interface BootstrapResponse {
  initialized: boolean
  authenticated: boolean
  agent_port?: number
  public: PublicMeta
  settings?: SystemSettings
  groups?: Group[]
  nodes?: NodeItem[]
  edges?: EdgeItem[]
  assets?: AssetItem[]
  live_hosts?: Record<string, LiveHostPayload>
}
