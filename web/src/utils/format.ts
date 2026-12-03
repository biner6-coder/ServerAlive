export const IS_DEMO_MODE = import.meta.env.VITE_DEMO_MODE === 'true'

export function assetUrl(path?: string): string {
  if (!path) return ''
  if (path.startsWith('/builtin-assets/')) {
    const base = import.meta.env.BASE_URL || '/'
    return `${base.replace(/\/$/, '')}${path}`
  }
  return path
}

export function formatBytes(bytes?: number): string {
  if (!bytes || bytes <= 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let val = bytes
  let idx = 0
  while (val >= 1024 && idx < units.length - 1) {
    val /= 1024
    idx++
  }
  return `${val.toFixed(idx > 1 ? 1 : 0)} ${units[idx]}`
}

export function formatSpeedBps(bytesPerSec?: number): string {
  if (!bytesPerSec || bytesPerSec <= 0) return '0 KB/s'
  if (bytesPerSec < 1024) return `${bytesPerSec} B/s`
  const kb = bytesPerSec / 1024
  if (kb < 1024) return `${kb.toFixed(1)} KB/s`
  const mb = kb / 1024
  if (mb < 1024) return `${mb.toFixed(2)} MB/s`
  return `${(mb / 1024).toFixed(2)} GB/s`
}

export function formatUptime(
  seconds?: number,
  labels = { d: '天', h: '小时', m: '分钟' },
): string {
  if (!seconds || seconds <= 0) return '--'
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor((seconds % 86400) / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  const parts: string[] = []
  if (days > 0) parts.push(`${days}${labels.d}`)
  if (hours > 0 || days > 0) parts.push(`${hours}${labels.h}`)
  parts.push(`${minutes}${labels.m}`)
  return parts.join(' ')
}

export interface BuiltinIconDef {
  key: string
  label: string
  color: string
}

export const BUILTIN_ICONS: BuiltinIconDef[] = [
  { key: 'builtin:modem', label: '光猫 (ONT)', color: '#38bdf8' },
  { key: 'builtin:router', label: '路由器 (Router)', color: '#006fff' },
  { key: 'builtin:switch', label: '交换机 (Switch)', color: '#6366f1' },
  { key: 'builtin:ap', label: '无线 AP (Wi-Fi)', color: '#0ea5e9' },
  { key: 'builtin:nas', label: 'NAS 存储服务器', color: '#10b981' },
  { key: 'builtin:server', label: 'Linux / 云服务器', color: '#14b8a6' },
  { key: 'builtin:pc', label: '台式机 / Windows', color: '#3b82f6' },
  { key: 'builtin:mac', label: 'Mac / 笔记本', color: '#94a3b8' },
  { key: 'builtin:tv', label: '智能电视 (TV)', color: '#a855f7' },
  { key: 'builtin:jellyfin', label: 'Jellyfin 影音', color: '#aa5cc3' },
  { key: 'builtin:qbittorrent', label: 'qBittorrent', color: '#2f67ba' },
  { key: 'builtin:portainer', label: 'Portainer', color: '#13bef9' },
  { key: 'builtin:komga', label: 'Komga 漫画阅读', color: '#f97316' },
  { key: 'builtin:homeassistant', label: 'Home Assistant', color: '#18bcf2' },
  { key: 'builtin:immich', label: 'Immich 相册', color: '#ec4899' },
  { key: 'builtin:globe', label: '通用 Web 服务', color: '#10b981' },
  { key: '/builtin-assets/logo.png', label: 'ServerAlive Logo', color: '#10b981' },
]
