import type {
  AssetItem,
  BootstrapResponse,
  EdgeItem,
  Group,
  LiveHostPayload,
  NodeItem,
  SystemSettings,
} from '@/types/models'

// Ephemeral in-memory state ONLY. Nothing is saved to server or persistent storage;
// reloading or closing the browser tab completely discards all visitor changes.

let demoSessionToken = ''
let demoUsername = 'demo'
let demoPassword = 'demo1234'

function createInitialSettings(): SystemSettings {
  return {
    initialized: true,
    app_name: 'ServerAlive Demo',
    language: 'zh-CN',
    auth_enabled: true,
    admin_username: 'demo',
    theme_mode: 'dark',
    theme_palette: 'emerald',
    default_view: 'canvas',
    network_mode: 'lan',
    toolbar_dock: 'left',
    canvas_locked: false,
    bg_type: 'image',
    bg_value: '/builtin-assets/Background.jpg',
    bg_blur: 6,
    bg_overlay: 45,
    default_probe_interval_sec: 3600,
    clock: {
      enabled: true,
      timezone: 'local',
      use_24_hour: true,
      show_seconds: true,
      show_date: true,
      style: 'capsule',
      position: 'top-center',
    },
  }
}

function createStarterGroups(): Group[] {
  return [
    { id: 'grp-infra', name: '家庭网络与硬件', icon: 'router', sort_order: 1 },
    { id: 'grp-media', name: '影音与阅读', icon: 'film', sort_order: 2 },
    { id: 'grp-ops', name: '下载与容器运维', icon: 'container', sort_order: 3 },
  ]
}

function createStarterNodes(): NodeItem[] {
  const nowIso = new Date().toISOString()
  return [
    {
      id: 'node-modem',
      node_type: 'device',
      group_id: 'grp-infra',
      name: '光猫 (Optical Modem)',
      icon: 'builtin:modem',
      remark: '运营商千兆入户光猫，桥接模式连接主路由 WAN 口',
      pos_x: 70,
      pos_y: 270,
      width: 248,
      height: 90,
      sort_order: 1,
      lan_url: 'https://example.com',
      wan_url: '',
      open_method: '_blank',
      probe_enabled: false,
      probe_target: 'lan',
      probe_interval_sec: 3600,
      skip_tls_verify: true,
      status: 'online',
      last_latency_ms: 4,
      last_check_at: nowIso,
      last_error: '',
      host_meta_json: '{}',
      extra_json: '{}',
    },
    {
      id: 'node-router',
      node_type: 'device',
      group_id: 'grp-infra',
      name: '主路由 (Main Router)',
      icon: 'builtin:router',
      remark: '全屋核心网关，负责 PPPoE 拨号、DHCP 分配与 2.5G 局域网交换',
      pos_x: 380,
      pos_y: 270,
      width: 248,
      height: 90,
      sort_order: 2,
      lan_url: 'https://example.com',
      wan_url: '',
      open_method: '_blank',
      probe_enabled: false,
      probe_target: 'lan',
      probe_interval_sec: 3600,
      skip_tls_verify: true,
      status: 'online',
      last_latency_ms: 2,
      last_check_at: nowIso,
      last_error: '',
      host_meta_json: '{}',
      extra_json: '{}',
    },
    {
      id: 'node-tv',
      node_type: 'device',
      group_id: 'grp-infra',
      name: '客厅电视 (Smart TV)',
      icon: 'builtin:tv',
      remark: '客厅 4K 智能电视，局域网直连 Jellyfin 播放蓝光原盘',
      pos_x: 720,
      pos_y: 80,
      width: 248,
      height: 90,
      sort_order: 3,
      lan_url: '',
      wan_url: '',
      open_method: '_blank',
      probe_enabled: false,
      probe_target: 'lan',
      probe_interval_sec: 3600,
      skip_tls_verify: true,
      status: 'online',
      last_latency_ms: 0,
      last_check_at: nowIso,
      last_error: '',
      host_meta_json: '{}',
      extra_json: '{}',
    },
    {
      id: 'node-pc',
      node_type: 'host',
      group_id: 'grp-infra',
      name: '主力电脑 (Desktop PC)',
      icon: 'builtin:pc',
      remark: '书房台式机（演示离线红灯状态，可右键编辑或删除体验）',
      pos_x: 720,
      pos_y: 255,
      width: 248,
      height: 110,
      sort_order: 4,
      lan_url: '',
      wan_url: '',
      open_method: '_blank',
      probe_enabled: false,
      probe_target: 'lan',
      probe_interval_sec: 3600,
      skip_tls_verify: true,
      status: 'offline',
      last_latency_ms: 0,
      last_check_at: nowIso,
      last_error: '',
      agent_secret: 'demo-pc-secret-token-8f92a1',
      host_meta_json: '{}',
      extra_json: '{}',
    },
    {
      id: 'node-nas',
      node_type: 'host',
      group_id: 'grp-infra',
      name: '家用 NAS 服务器',
      icon: 'builtin:nas',
      remark: '7×24h 家庭存储与 Docker 宿主机（点击右侧 ▼ 查看模拟的开机时长与累计流量）',
      pos_x: 720,
      pos_y: 465,
      width: 248,
      height: 110,
      sort_order: 5,
      lan_url: 'https://github.com/biner6-coder/ServerAlive',
      wan_url: 'https://github.com/biner6-coder/ServerAlive',
      open_method: '_blank',
      probe_enabled: false,
      probe_target: 'lan',
      probe_interval_sec: 3600,
      skip_tls_verify: true,
      status: 'online',
      last_latency_ms: 3,
      last_check_at: nowIso,
      last_error: '',
      agent_secret: 'demo-nas-secret-token-3c71e0',
      host_meta_json: '{}',
      extra_json: '{}',
    },
    {
      id: 'node-jellyfin',
      node_type: 'service',
      group_id: 'grp-media',
      name: 'Jellyfin 影音中心',
      icon: 'builtin:jellyfin',
      remark: '家庭私人流媒体影院 | 默认端口 8096（绿灯在线示例）',
      pos_x: 1085,
      pos_y: 300,
      width: 248,
      height: 90,
      sort_order: 1,
      lan_url: 'https://jellyfin.org',
      wan_url: 'https://jellyfin.org',
      open_method: '_blank',
      probe_enabled: true,
      probe_target: 'lan',
      probe_interval_sec: 3600,
      skip_tls_verify: true,
      status: 'online',
      last_latency_ms: 18,
      last_check_at: nowIso,
      last_error: '',
      host_meta_json: '{}',
      extra_json: '{}',
    },
    {
      id: 'node-komga',
      node_type: 'service',
      group_id: 'grp-media',
      name: 'Komga 漫画书库',
      icon: 'builtin:komga',
      remark: '自建漫画与电子书阅读服务 | 默认端口 25600',
      pos_x: 1085,
      pos_y: 430,
      width: 248,
      height: 90,
      sort_order: 2,
      lan_url: 'https://komga.org',
      wan_url: 'https://komga.org',
      open_method: '_blank',
      probe_enabled: true,
      probe_target: 'lan',
      probe_interval_sec: 3600,
      skip_tls_verify: true,
      status: 'online',
      last_latency_ms: 24,
      last_check_at: nowIso,
      last_error: '',
      host_meta_json: '{}',
      extra_json: '{}',
    },
    {
      id: 'node-qbittorrent',
      node_type: 'service',
      group_id: 'grp-ops',
      name: 'qBittorrent',
      icon: 'builtin:qbittorrent',
      remark: 'BT / PT 高速下载器 Web UI | 默认端口 8080',
      pos_x: 1085,
      pos_y: 560,
      width: 248,
      height: 90,
      sort_order: 1,
      lan_url: 'https://www.qbittorrent.org',
      wan_url: 'https://www.qbittorrent.org',
      open_method: '_blank',
      probe_enabled: true,
      probe_target: 'lan',
      probe_interval_sec: 3600,
      skip_tls_verify: true,
      status: 'online',
      last_latency_ms: 12,
      last_check_at: nowIso,
      last_error: '',
      host_meta_json: '{}',
      extra_json: '{}',
    },
    {
      id: 'node-portainer',
      node_type: 'service',
      group_id: 'grp-ops',
      name: 'Portainer',
      icon: 'builtin:portainer',
      remark: 'Docker 容器可视化管理面板 | 默认端口 9000',
      pos_x: 1085,
      pos_y: 690,
      width: 248,
      height: 90,
      sort_order: 2,
      lan_url: 'https://www.portainer.io',
      wan_url: 'https://www.portainer.io',
      open_method: '_blank',
      probe_enabled: true,
      probe_target: 'lan',
      probe_interval_sec: 3600,
      skip_tls_verify: true,
      status: 'online',
      last_latency_ms: 15,
      last_check_at: nowIso,
      last_error: '',
      host_meta_json: '{}',
      extra_json: '{}',
    },
  ]
}

function createStarterEdges(): EdgeItem[] {
  return [
    { id: 'edge-modem-router', source_id: 'node-modem', target_id: 'node-router', source_handle: 'right', target_handle: 'left', edge_type: 'unifi', animated: true, label: 'WAN 1GbE' },
    { id: 'edge-router-tv', source_id: 'node-router', target_id: 'node-tv', source_handle: 'right', target_handle: 'left', edge_type: 'unifi', animated: true, label: 'Wi-Fi 6' },
    { id: 'edge-router-pc', source_id: 'node-router', target_id: 'node-pc', source_handle: 'right', target_handle: 'left', edge_type: 'unifi', animated: true, label: '2.5GbE' },
    { id: 'edge-router-nas', source_id: 'node-router', target_id: 'node-nas', source_handle: 'right', target_handle: 'left', edge_type: 'unifi', animated: true, label: '2.5GbE' },
    { id: 'edge-nas-jf', source_id: 'node-nas', target_id: 'node-jellyfin', source_handle: 'right', target_handle: 'left', edge_type: 'unifi', animated: true, label: ':8096' },
    { id: 'edge-nas-kg', source_id: 'node-nas', target_id: 'node-komga', source_handle: 'right', target_handle: 'left', edge_type: 'unifi', animated: true, label: ':25600' },
    { id: 'edge-nas-qb', source_id: 'node-nas', target_id: 'node-qbittorrent', source_handle: 'right', target_handle: 'left', edge_type: 'unifi', animated: true, label: ':8080' },
    { id: 'edge-nas-pt', source_id: 'node-nas', target_id: 'node-portainer', source_handle: 'right', target_handle: 'left', edge_type: 'unifi', animated: true, label: ':9000' },
  ]
}

function createStarterAssets(): AssetItem[] {
  const nowIso = new Date().toISOString()
  return [
    {
      id: 'builtin-bg-default',
      category: 'background',
      name: '极光弥散渐变 (默认)',
      url_path: '/builtin-assets/Background.jpg',
      disk_path: '',
      is_builtin: true,
      created_at: nowIso,
    },
    {
      id: 'builtin-icon-logo',
      category: 'icon',
      name: 'ServerAlive Logo',
      url_path: '/builtin-assets/logo.png',
      disk_path: '',
      is_builtin: true,
      created_at: nowIso,
    },
  ]
}

let stateSettings = createInitialSettings()
let stateGroups = createStarterGroups()
let stateNodes = createStarterNodes()
let stateEdges = createStarterEdges()
let stateAssets = createStarterAssets()

let simRxTotal = 148_291_042_112
let simTxTotal = 42_918_204_512
let simUptime = 1_576_800 // ~18 days 6 hours

export function buildSimulatedNasMetrics(): LiveHostPayload {
  const cpu = Number((14 + Math.random() * 18).toFixed(1))
  const memTotal = 17_179_869_184 // 16 GB
  const memUsed = Math.round(memTotal * (0.41 + Math.random() * 0.04))
  const rxSpeed = Math.round(380_000 + Math.random() * 2_400_000)
  const txSpeed = Math.round(95_000 + Math.random() * 620_000)
  simRxTotal += rxSpeed * 3
  simTxTotal += txSpeed * 3
  simUptime += 3

  return {
    node_id: 'node-nas',
    status: 'online',
    seen_at: new Date().toISOString(),
    metrics: {
      timestamp: Math.floor(Date.now() / 1000),
      cpu_percent: cpu,
      mem_used_bytes: memUsed,
      mem_total_bytes: memTotal,
      mem_percent: Number(((memUsed / memTotal) * 100).toFixed(1)),
      net_rx_speed_bps: rxSpeed,
      net_tx_speed_bps: txSpeed,
      net_rx_total_bytes: simRxTotal,
      net_tx_total_bytes: simTxTotal,
      uptime_seconds: simUptime,
    },
  }
}

export function getDemoToken(): string {
  return demoSessionToken
}

export function setDemoToken(tok: string) {
  demoSessionToken = tok
}

// Switch demo back to uninitialized Onboarding Wizard so visitors can experience first-run setup too!
export function triggerDemoOnboardingMode() {
  demoSessionToken = ''
  stateSettings.initialized = false
}

export const demoApi = {
  async bootstrap(): Promise<BootstrapResponse> {
    const publicMeta = {
      app_name: stateSettings.app_name,
      language: stateSettings.language,
      auth_enabled: stateSettings.auth_enabled,
      theme_mode: stateSettings.theme_mode,
      theme_palette: stateSettings.theme_palette,
      bg_type: stateSettings.bg_type,
      bg_value: stateSettings.bg_value,
      bg_blur: stateSettings.bg_blur,
      bg_overlay: stateSettings.bg_overlay,
    }

    if (!stateSettings.initialized) {
      return {
        initialized: false,
        authenticated: false,
        public: publicMeta,
      }
    }

    const isAuthed = !stateSettings.auth_enabled || Boolean(demoSessionToken)
    if (!isAuthed) {
      return {
        initialized: true,
        authenticated: false,
        public: publicMeta,
      }
    }

    return {
      initialized: true,
      authenticated: true,
      agent_port: 10101,
      public: publicMeta,
      settings: { ...stateSettings, clock: { ...stateSettings.clock } },
      groups: stateGroups.map((g) => ({ ...g })),
      nodes: stateNodes.map((n) => ({ ...n })),
      edges: stateEdges.map((e) => ({ ...e })),
      assets: stateAssets.map((a) => ({ ...a })),
      live_hosts: {
        'node-nas': buildSimulatedNasMetrics(),
      },
    }
  },

  async completeOnboarding(payload: {
    app_name: string
    language: string
    skip_auth: boolean
    username?: string
    password?: string
    confirm_password?: string
  }) {
    stateSettings.app_name = payload.app_name || 'ServerAlive Demo'
    if (payload.language === 'zh-CN' || payload.language === 'zh-TW' || payload.language === 'en-US') {
      stateSettings.language = payload.language
    }
    if (payload.skip_auth) {
      stateSettings.auth_enabled = false
      demoSessionToken = ''
    } else {
      if (!payload.username?.trim()) throw new Error('Username required')
      if (!payload.password || payload.password !== payload.confirm_password) {
        throw new Error('Passwords do not match')
      }
      demoUsername = payload.username.trim()
      demoPassword = payload.password
      stateSettings.admin_username = demoUsername
      stateSettings.auth_enabled = true
      demoSessionToken = 'demo-jwt-token-' + Date.now()
    }
    stateSettings.initialized = true
    return { ok: true, token: demoSessionToken }
  },

  async login(username: string, password: string) {
    if (username === demoUsername && password === demoPassword) {
      demoSessionToken = 'demo-jwt-token-' + Date.now()
      return { ok: true, token: demoSessionToken }
    }
    throw new Error('Invalid username or password')
  },

  async updateSettings(incoming: SystemSettings) {
    stateSettings = {
      ...incoming,
      initialized: true,
      auth_enabled: stateSettings.auth_enabled,
      admin_username: stateSettings.admin_username,
      clock: { ...incoming.clock },
    }
    return stateSettings
  },

  async updateAccount(payload: {
    app_name: string
    default_probe_interval_sec: number
    auth_enabled: boolean
    username: string
    new_password?: string
    confirm_password?: string
  }) {
    stateSettings.app_name = payload.app_name || stateSettings.app_name
    stateSettings.default_probe_interval_sec = payload.default_probe_interval_sec || 3600
    stateSettings.auth_enabled = payload.auth_enabled
    if (payload.auth_enabled) {
      demoUsername = payload.username || demoUsername
      stateSettings.admin_username = demoUsername
      if (payload.new_password) {
        if (payload.new_password !== payload.confirm_password) {
          throw new Error('Passwords do not match')
        }
        demoPassword = payload.new_password
      }
      demoSessionToken = 'demo-jwt-token-' + Date.now()
    } else {
      demoSessionToken = ''
    }
    return { settings: { ...stateSettings }, token: demoSessionToken }
  },

  async listGroups() {
    return stateGroups.map((g) => ({ ...g }))
  },

  async createGroup(group: Partial<Group>) {
    const created: Group = {
      id: 'grp-' + Math.random().toString(36).slice(2, 9),
      name: group.name || 'New Group',
      icon: group.icon || 'folder',
      sort_order: stateGroups.length + 1,
    }
    stateGroups.push(created)
    return created
  },

  async updateGroup(id: string, group: Partial<Group>) {
    const idx = stateGroups.findIndex((g) => g.id === id)
    if (idx >= 0) {
      stateGroups[idx] = { ...stateGroups[idx]!, ...group, id }
      return stateGroups[idx]!
    }
    throw new Error('Group not found')
  },

  async deleteGroup(id: string) {
    stateGroups = stateGroups.filter((g) => g.id !== id)
    for (const n of stateNodes) {
      if (n.group_id === id) n.group_id = ''
    }
    return { ok: true }
  },

  async reorderGroups(groups: Group[]) {
    stateGroups = groups.map((g, idx) => ({ ...g, sort_order: idx + 1 }))
    return stateGroups
  },

  async listNodes() {
    return stateNodes.map((n) => ({ ...n }))
  },

  async createNode(node: Partial<NodeItem>) {
    const nowIso = new Date().toISOString()
    const created: NodeItem = {
      id: 'node-' + Math.random().toString(36).slice(2, 9),
      node_type: node.node_type || 'service',
      group_id: node.group_id || '',
      name: node.name || 'New Node',
      icon: node.icon || 'builtin:globe',
      remark: node.remark || '',
      pos_x: node.pos_x ?? 460,
      pos_y: node.pos_y ?? 260,
      width: node.width || 320,
      height: node.height || 200,
      sort_order: stateNodes.length + 1,
      lan_url: node.lan_url || '',
      wan_url: node.wan_url || '',
      open_method: node.open_method || '_blank',
      probe_enabled: Boolean(node.probe_enabled),
      probe_target: node.probe_target || 'lan',
      probe_interval_sec: node.probe_interval_sec || 3600,
      skip_tls_verify: node.skip_tls_verify ?? true,
      status: node.node_type === 'host' ? 'offline' : 'online',
      last_latency_ms: node.probe_enabled ? Math.floor(8 + Math.random() * 25) : 0,
      last_check_at: nowIso,
      last_error: '',
      agent_secret: node.node_type === 'host' ? 'demo-secret-' + Math.random().toString(36).slice(2, 10) : '',
      host_meta_json: '{}',
      extra_json: '{}',
    }
    stateNodes.push(created)
    return created
  },

  async updateNode(id: string, node: Partial<NodeItem>) {
    const idx = stateNodes.findIndex((n) => n.id === id)
    if (idx < 0) throw new Error('Node not found')
    stateNodes[idx] = {
      ...stateNodes[idx]!,
      ...node,
      id,
      last_latency_ms: node.probe_enabled ? Math.floor(8 + Math.random() * 25) : stateNodes[idx]!.last_latency_ms,
      last_check_at: new Date().toISOString(),
    }
    return stateNodes[idx]!
  },

  async deleteNode(id: string) {
    stateNodes = stateNodes.filter((n) => n.id !== id)
    stateEdges = stateEdges.filter((e) => e.source_id !== id && e.target_id !== id)
    return { ok: true }
  },

  async probeNode(id: string) {
    const target = stateNodes.find((n) => n.id === id)
    const latency = Math.floor(6 + Math.random() * 28)
    const nowIso = new Date().toISOString()
    if (target) {
      target.status = 'online'
      target.last_latency_ms = latency
      target.last_check_at = nowIso
      target.last_error = ''
    }
    return {
      node_id: id,
      status: 'online' as const,
      last_latency_ms: latency,
      last_check_at: nowIso,
      last_error: '',
    }
  },

  async probeAllNodes() {
    const nowIso = new Date().toISOString()
    for (const n of stateNodes) {
      if (n.probe_enabled) {
        n.status = 'online'
        n.last_latency_ms = Math.floor(6 + Math.random() * 28)
        n.last_check_at = nowIso
      }
    }
    return { ok: true }
  },

  async regenerateSecret(id: string) {
    const target = stateNodes.find((n) => n.id === id)
    if (!target) throw new Error('Node not found')
    target.agent_secret = 'demo-secret-' + Math.random().toString(36).slice(2, 12)
    return { ...target }
  },

  async syncCanvas(
    positions: Array<{ id: string; pos_x: number; pos_y: number; width?: number; height?: number }>,
    edges: EdgeItem[],
  ) {
    for (const p of positions) {
      const target = stateNodes.find((n) => n.id === p.id)
      if (target) {
        target.pos_x = p.pos_x
        target.pos_y = p.pos_y
        if (p.width) target.width = p.width
        if (p.height) target.height = p.height
      }
    }
    stateEdges = edges.map((e) => ({ ...e }))
    return { ok: true }
  },

  async createEdge(edge: Partial<EdgeItem>) {
    const created: EdgeItem = {
      id: 'edge-' + Math.random().toString(36).slice(2, 9),
      source_id: edge.source_id || '',
      target_id: edge.target_id || '',
      source_handle: edge.source_handle || 'right',
      target_handle: edge.target_handle || 'left',
      edge_type: edge.edge_type || 'unifi',
      animated: edge.animated ?? true,
      label: edge.label || '',
    }
    stateEdges.push(created)
    return created
  },

  async deleteEdge(id: string) {
    stateEdges = stateEdges.filter((e) => e.id !== id)
    return { ok: true }
  },

  async listAssets(category = '') {
    return stateAssets.filter((a) => !category || a.category === category)
  },

  async uploadAsset(category: 'background' | 'icon', file: File, name = '') {
    const blobUrl = URL.createObjectURL(file)
    const created: AssetItem = {
      id: 'demo-asset-' + Math.random().toString(36).slice(2, 9),
      category,
      name: name || file.name.replace(/\.[^.]+$/, ''),
      url_path: blobUrl,
      disk_path: '',
      is_builtin: false,
      created_at: new Date().toISOString(),
    }
    stateAssets.unshift(created)
    return created
  },

  async deleteAsset(id: string) {
    const found = stateAssets.find((a) => a.id === id)
    if (found && found.url_path.startsWith('blob:')) {
      URL.revokeObjectURL(found.url_path)
    }
    stateAssets = stateAssets.filter((a) => a.id !== id || a.is_builtin)
    return { ok: true }
  },

  async fetchFavicon(targetUrl: string): Promise<{ icon_url: string; asset?: AssetItem }> {
    try {
      const u = new URL(targetUrl.startsWith('http') ? targetUrl : `https://${targetUrl}`)
      return { icon_url: `https://www.google.com/s2/favicons?domain=${u.hostname}&sz=64` }
    } catch {
      return { icon_url: 'builtin:globe' }
    }
  },
}
