import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { api, getStoredToken, setStoredToken } from '@/api/client'
import { buildSimulatedNasMetrics } from '@/api/demoMock'
import { setAppLocale } from '@/i18n'
import { IS_DEMO_MODE } from '@/utils/format'
import type {
  AssetItem,
  EdgeItem,
  Group,
  LiveHostPayload,
  NodeItem,
  PublicMeta,
  SupportedLocale,
  SystemSettings,
  ThemeMode,
  ThemePalette,
} from '@/types/models'

interface CanvasSnapshot {
  positions: Record<string, { pos_x: number; pos_y: number; width: number; height: number }>
  edges: EdgeItem[]
}

const defaultSettings: SystemSettings = {
  initialized: false,
  app_name: 'ServerAlive',
  language: 'zh-CN',
  auth_enabled: false,
  admin_username: 'admin',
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

export const useAppStore = defineStore('app', () => {
  const ready = ref(false)
  const initialized = ref(false)
  const authenticated = ref(false)
  const agentPort = ref(10101)

  const publicMeta = ref<PublicMeta>({
    app_name: 'ServerAlive',
    language: 'zh-CN',
    auth_enabled: false,
    theme_mode: 'dark',
    theme_palette: 'emerald',
    bg_type: 'image',
    bg_value: '/builtin-assets/Background.jpg',
    bg_blur: 6,
    bg_overlay: 45,
  })

  const settings = ref<SystemSettings>({ ...defaultSettings })
  const groups = ref<Group[]>([])
  const nodes = ref<NodeItem[]>([])
  const edges = ref<EdgeItem[]>([])
  const assets = ref<AssetItem[]>([])
  const liveHosts = ref<Record<string, LiveHostPayload>>({})

  const activeView = ref<'canvas' | 'cards'>('canvas')
  const selectedGroupId = ref<string>('all')

  // Undo / Redo Snapshot Stack for Canvas Layout
  const undoStack = ref<CanvasSnapshot[]>([])
  const redoStack = ref<CanvasSnapshot[]>([])
  const canUndo = computed(() => undoStack.value.length > 0)
  const canRedo = computed(() => redoStack.value.length > 0)

  let ws: WebSocket | null = null
  let wsReconnectTimer: ReturnType<typeof setTimeout> | null = null
  let demoSimTimer: ReturnType<typeof setInterval> | null = null
  let syncDebounceTimer: ReturnType<typeof setTimeout> | null = null

  function applyVisualPreferences(
    mode: ThemeMode,
    palette: ThemePalette,
    appName: string,
    locale: SupportedLocale,
  ) {
    const root = document.documentElement
    const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches
    const isDark = mode === 'dark' || (mode === 'system' && prefersDark)
    root.classList.toggle('dark', isDark)
    root.setAttribute('data-palette', palette || 'emerald')
    document.title = appName || 'ServerAlive'
    setAppLocale(locale || 'zh-CN')
  }

  async function loadBootstrap() {
    try {
      const data = await api.bootstrap()
      initialized.value = data.initialized
      authenticated.value = data.authenticated
      if (data.public) {
        publicMeta.value = data.public
      }

      if (data.initialized && data.authenticated && data.settings) {
        agentPort.value = data.agent_port || 10101
        settings.value = data.settings
        groups.value = data.groups || []
        nodes.value = data.nodes || []
        edges.value = data.edges || []
        assets.value = data.assets || []
        liveHosts.value = data.live_hosts || {}
        activeView.value = data.settings.default_view || 'canvas'

        applyVisualPreferences(
          data.settings.theme_mode,
          data.settings.theme_palette,
          data.settings.app_name,
          data.settings.language,
        )
        connectWebSocket()
      } else {
        disconnectWebSocket()
        applyVisualPreferences(
          publicMeta.value.theme_mode,
          publicMeta.value.theme_palette,
          publicMeta.value.app_name,
          publicMeta.value.language,
        )
      }
    } finally {
      ready.value = true
    }
  }

  function connectWebSocket() {
    disconnectWebSocket()
    if (IS_DEMO_MODE) {
      demoSimTimer = setInterval(() => {
        const nasPayload = buildSimulatedNasMetrics()
        liveHosts.value = {
          ...liveHosts.value,
          [nasPayload.node_id]: nasPayload,
        }
      }, 2800)
      return
    }
    const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const tok = getStoredToken()
    const wsUrl = `${proto}//${window.location.host}/api/v1/ws${tok ? `?token=${encodeURIComponent(tok)}` : ''}`

    ws = new WebSocket(wsUrl)
    ws.onmessage = (ev) => {
      try {
        const msg = JSON.parse(ev.data)
        if (msg.type === 'host_metrics' && msg.payload) {
          const p = msg.payload as LiveHostPayload
          liveHosts.value = {
            ...liveHosts.value,
            [p.node_id]: p,
          }
          const target = nodes.value.find((n) => n.id === p.node_id)
          if (target) {
            target.status = p.status
            target.last_check_at = p.seen_at
          }
        } else if (msg.type === 'node_status' && msg.payload) {
          const p = msg.payload as {
            node_id: string
            status: 'online' | 'offline' | 'unknown'
            last_latency_ms: number
            last_check_at: string
            last_error: string
          }
          const target = nodes.value.find((n) => n.id === p.node_id)
          if (target) {
            target.status = p.status
            target.last_latency_ms = p.last_latency_ms
            target.last_check_at = p.last_check_at
            target.last_error = p.last_error
          }
        }
      } catch {
        // Ignore malformed WS message
      }
    }
    ws.onclose = () => {
      if (authenticated.value) {
        wsReconnectTimer = setTimeout(() => connectWebSocket(), 3000)
      }
    }
  }

  function disconnectWebSocket() {
    if (demoSimTimer) {
      clearInterval(demoSimTimer)
      demoSimTimer = null
    }
    if (wsReconnectTimer) {
      clearTimeout(wsReconnectTimer)
      wsReconnectTimer = null
    }
    if (ws) {
      ws.onclose = null
      ws.close()
      ws = null
    }
  }

  async function saveSettings(partial: Partial<SystemSettings>) {
    const merged: SystemSettings = {
      ...settings.value,
      ...partial,
      clock: {
        ...settings.value.clock,
        ...(partial.clock || {}),
      },
    }
    settings.value = merged
    publicMeta.value = {
      app_name: merged.app_name,
      language: merged.language,
      auth_enabled: merged.auth_enabled,
      theme_mode: merged.theme_mode,
      theme_palette: merged.theme_palette,
      bg_type: merged.bg_type,
      bg_value: merged.bg_value,
      bg_blur: merged.bg_blur,
      bg_overlay: merged.bg_overlay,
    }
    applyVisualPreferences(
      merged.theme_mode,
      merged.theme_palette,
      merged.app_name,
      merged.language,
    )
    await api.updateSettings(merged)
  }

  function logout() {
    setStoredToken('')
    disconnectWebSocket()
    authenticated.value = false
  }

  // --- Canvas Snapshot History (Undo / Redo) ---

  function captureSnapshot(): CanvasSnapshot {
    const posMap: CanvasSnapshot['positions'] = {}
    for (const n of nodes.value) {
      posMap[n.id] = {
        pos_x: n.pos_x,
        pos_y: n.pos_y,
        width: n.width,
        height: n.height,
      }
    }
    return {
      positions: posMap,
      edges: edges.value.map((e) => ({ ...e })),
    }
  }

  function recordHistoryBeforeChange() {
    undoStack.value.push(captureSnapshot())
    if (undoStack.value.length > 50) {
      undoStack.value.shift()
    }
    redoStack.value = []
  }

  function applySnapshot(snap: CanvasSnapshot) {
    for (const n of nodes.value) {
      const p = snap.positions[n.id]
      if (p) {
        n.pos_x = p.pos_x
        n.pos_y = p.pos_y
        n.width = p.width
        n.height = p.height
      }
    }
    edges.value = snap.edges.map((e) => ({ ...e }))
    scheduleCanvasSync()
  }

  function undoCanvas() {
    if (!undoStack.value.length) return
    const prev = undoStack.value.pop()!
    redoStack.value.push(captureSnapshot())
    applySnapshot(prev)
  }

  function redoCanvas() {
    if (!redoStack.value.length) return
    const next = redoStack.value.pop()!
    undoStack.value.push(captureSnapshot())
    applySnapshot(next)
  }

  function scheduleCanvasSync() {
    if (syncDebounceTimer) {
      clearTimeout(syncDebounceTimer)
    }
    syncDebounceTimer = setTimeout(async () => {
      const positions = nodes.value.map((n) => ({
        id: n.id,
        pos_x: Math.round(n.pos_x),
        pos_y: Math.round(n.pos_y),
        width: Math.round(n.width),
        height: Math.round(n.height),
      }))
      try {
        await api.syncCanvas(positions, edges.value)
      } catch (err) {
        console.error('Failed to sync canvas:', err)
      }
    }, 400)
  }

  function resolveOpenUrl(node: NodeItem): string {
    const lan = (node.lan_url || '').trim()
    const wan = (node.wan_url || '').trim()
    if (settings.value.network_mode === 'wan') {
      return wan || lan
    }
    return lan || wan
  }

  function openNodeUrl(node: NodeItem) {
    let targetUrl = resolveOpenUrl(node)
    if (!targetUrl) return
    if (!/^https?:\/\//i.test(targetUrl)) {
      targetUrl = 'http://' + targetUrl
    }
    if (node.open_method === '_self') {
      window.location.href = targetUrl
    } else {
      window.open(targetUrl, '_blank', 'noopener,noreferrer')
    }
  }

  return {
    ready,
    initialized,
    authenticated,
    agentPort,
    publicMeta,
    settings,
    groups,
    nodes,
    edges,
    assets,
    liveHosts,
    activeView,
    selectedGroupId,
    canUndo,
    canRedo,
    loadBootstrap,
    saveSettings,
    logout,
    recordHistoryBeforeChange,
    undoCanvas,
    redoCanvas,
    scheduleCanvasSync,
    resolveOpenUrl,
    openNodeUrl,
  }
})
