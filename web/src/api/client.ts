import type {
  AssetItem,
  BootstrapResponse,
  EdgeItem,
  Group,
  NodeItem,
  SystemSettings,
} from '@/types/models'
import { IS_DEMO_MODE } from '@/utils/format'
import { demoApi, getDemoToken, setDemoToken } from './demoMock'

const TOKEN_KEY = 'sa_auth_token'

export function getStoredToken(): string {
  if (IS_DEMO_MODE) return getDemoToken()
  return localStorage.getItem(TOKEN_KEY) || ''
}

export function setStoredToken(token: string) {
  if (IS_DEMO_MODE) {
    setDemoToken(token)
    return
  }
  if (token) {
    localStorage.setItem(TOKEN_KEY, token)
  } else {
    localStorage.removeItem(TOKEN_KEY)
  }
}

async function request<T>(url: string, options: RequestInit = {}): Promise<T> {
  const token = getStoredToken()
  const headers = new Headers(options.headers || {})
  if (token) {
    headers.set('Authorization', `Bearer ${token}`)
  }
  if (!(options.body instanceof FormData) && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }

  const resp = await fetch(url, {
    ...options,
    headers,
  })

  const data = await resp.json().catch(() => ({}))
  if (!resp.ok) {
    throw new Error(data?.error || `HTTP ${resp.status}`)
  }
  return data as T
}

const httpApi = {
  bootstrap: () => request<BootstrapResponse>('/api/v1/bootstrap'),

  completeOnboarding: (payload: {
    app_name: string
    language: string
    skip_auth: boolean
    username?: string
    password?: string
    confirm_password?: string
  }) =>
    request<{ ok: boolean; token: string }>('/api/v1/onboarding/complete', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  login: (username: string, password: string) =>
    request<{ ok: boolean; token: string }>('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    }),

  updateSettings: (settings: SystemSettings) =>
    request<SystemSettings>('/api/v1/settings', {
      method: 'PUT',
      body: JSON.stringify(settings),
    }),

  updateAccount: (payload: {
    app_name: string
    default_probe_interval_sec: number
    auth_enabled: boolean
    username: string
    new_password?: string
    confirm_password?: string
  }) =>
    request<{ settings: SystemSettings; token: string }>('/api/v1/settings/account', {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),

  // Groups
  listGroups: () => request<Group[]>('/api/v1/groups'),
  createGroup: (group: Partial<Group>) =>
    request<Group>('/api/v1/groups', { method: 'POST', body: JSON.stringify(group) }),
  updateGroup: (id: string, group: Partial<Group>) =>
    request<Group>(`/api/v1/groups/${id}`, { method: 'PUT', body: JSON.stringify(group) }),
  deleteGroup: (id: string) =>
    request<{ ok: boolean }>(`/api/v1/groups/${id}`, { method: 'DELETE' }),
  reorderGroups: (groups: Group[]) =>
    request<Group[]>('/api/v1/groups-reorder', { method: 'PUT', body: JSON.stringify(groups) }),

  // Nodes
  listNodes: () => request<NodeItem[]>('/api/v1/nodes'),
  createNode: (node: Partial<NodeItem>) =>
    request<NodeItem>('/api/v1/nodes', { method: 'POST', body: JSON.stringify(node) }),
  updateNode: (id: string, node: Partial<NodeItem>) =>
    request<NodeItem>(`/api/v1/nodes/${id}`, { method: 'PUT', body: JSON.stringify(node) }),
  deleteNode: (id: string) =>
    request<{ ok: boolean }>(`/api/v1/nodes/${id}`, { method: 'DELETE' }),
  probeNode: (id: string) =>
    request<{
      node_id: string
      status: 'online' | 'offline' | 'unknown'
      last_latency_ms: number
      last_check_at: string
      last_error: string
    }>(`/api/v1/nodes/${id}/probe`, { method: 'POST' }),
  probeAllNodes: () => request<{ ok: boolean }>('/api/v1/nodes/probe-all', { method: 'POST' }),
  regenerateSecret: (id: string) =>
    request<NodeItem>(`/api/v1/nodes/${id}/regenerate-secret`, { method: 'POST' }),

  // Canvas & Edges
  syncCanvas: (
    positions: Array<{ id: string; pos_x: number; pos_y: number; width?: number; height?: number }>,
    edges: EdgeItem[],
  ) =>
    request<{ ok: boolean }>('/api/v1/canvas/sync', {
      method: 'PUT',
      body: JSON.stringify({ positions, edges }),
    }),
  createEdge: (edge: Partial<EdgeItem>) =>
    request<EdgeItem>('/api/v1/edges', { method: 'POST', body: JSON.stringify(edge) }),
  deleteEdge: (id: string) =>
    request<{ ok: boolean }>(`/api/v1/edges/${id}`, { method: 'DELETE' }),

  // Assets
  listAssets: (category = '') =>
    request<AssetItem[]>(`/api/v1/assets${category ? `?category=${category}` : ''}`),
  uploadAsset: (category: 'background' | 'icon', file: File, name = '') => {
    const fd = new FormData()
    fd.append('category', category)
    fd.append('file', file)
    if (name) fd.append('name', name)
    return request<AssetItem>('/api/v1/assets/upload', {
      method: 'POST',
      body: fd,
    })
  },
  deleteAsset: (id: string) =>
    request<{ ok: boolean }>(`/api/v1/assets/${id}`, { method: 'DELETE' }),
  fetchFavicon: (targetUrl: string) =>
    request<{ icon_url: string; asset?: AssetItem }>(
      `/api/v1/favicon?url=${encodeURIComponent(targetUrl)}`,
    ),
}

export const api = IS_DEMO_MODE ? demoApi : httpApi
