<script setup lang="ts">
import { computed } from 'vue'
import { assetUrl } from '@/utils/format'
import {
  Activity,
  BookOpen,
  Boxes,
  Cable,
  DownloadCloud,
  Film,
  Globe,
  HardDrive,
  Home,
  Image as ImageIcon,
  Laptop,
  Monitor,
  Network,
  Router,
  Server,
  Tv,
  Wifi,
} from 'lucide-vue-next'

const props = withDefaults(
  defineProps<{
    icon?: string
    nodeType?: string
    size?: number
  }>(),
  {
    icon: '',
    nodeType: 'service',
    size: 22,
  },
)

const isImageUrl = computed(() => {
  const v = (props.icon || '').trim()
  return v.startsWith('/') || v.startsWith('http://') || v.startsWith('https://') || v.startsWith('data:')
})

const iconSpec = computed(() => {
  const key = (props.icon || '').trim()
  switch (key) {
    case 'builtin:modem':
      return { comp: Cable, color: '#38bdf8', bg: 'rgba(56, 189, 248, 0.14)' }
    case 'builtin:router':
      return { comp: Router, color: '#3b82f6', bg: 'rgba(59, 130, 246, 0.16)' }
    case 'builtin:switch':
      return { comp: Network, color: '#6366f1', bg: 'rgba(99, 102, 241, 0.16)' }
    case 'builtin:ap':
      return { comp: Wifi, color: '#0ea5e9', bg: 'rgba(14, 165, 233, 0.16)' }
    case 'builtin:nas':
      return { comp: HardDrive, color: '#10b981', bg: 'rgba(16, 185, 129, 0.16)' }
    case 'builtin:server':
      return { comp: Server, color: '#14b8a6', bg: 'rgba(20, 184, 166, 0.16)' }
    case 'builtin:pc':
      return { comp: Monitor, color: '#60a5fa', bg: 'rgba(96, 165, 250, 0.16)' }
    case 'builtin:mac':
      return { comp: Laptop, color: '#94a3b8', bg: 'rgba(148, 163, 184, 0.18)' }
    case 'builtin:tv':
      return { comp: Tv, color: '#a855f7', bg: 'rgba(168, 85, 247, 0.16)' }
    case 'builtin:jellyfin':
      return { comp: Film, color: '#c084fc', bg: 'rgba(192, 132, 252, 0.16)' }
    case 'builtin:qbittorrent':
      return { comp: DownloadCloud, color: '#38bdf8', bg: 'rgba(56, 189, 248, 0.16)' }
    case 'builtin:portainer':
      return { comp: Boxes, color: '#22d3ee', bg: 'rgba(34, 211, 238, 0.16)' }
    case 'builtin:komga':
      return { comp: BookOpen, color: '#fb923c', bg: 'rgba(251, 146, 60, 0.16)' }
    case 'builtin:homeassistant':
      return { comp: Home, color: '#38bdf8', bg: 'rgba(56, 189, 248, 0.16)' }
    case 'builtin:immich':
      return { comp: ImageIcon, color: '#f472b6', bg: 'rgba(244, 114, 182, 0.16)' }
    default:
      if (props.nodeType === 'host') {
        return { comp: Activity, color: 'var(--sa-accent)', bg: 'var(--sa-accent-soft)' }
      }
      if (props.nodeType === 'device') {
        return { comp: Router, color: '#38bdf8', bg: 'rgba(56, 189, 248, 0.15)' }
      }
      return { comp: Globe, color: 'var(--sa-accent)', bg: 'var(--sa-accent-soft)' }
  }
})
</script>

<template>
  <div
    class="inline-flex shrink-0 items-center justify-center rounded-xl transition-transform"
    :style="{
      width: `${size + 14}px`,
      height: `${size + 14}px`,
      backgroundColor: isImageUrl ? 'rgba(148, 163, 184, 0.12)' : iconSpec.bg,
    }"
  >
    <img
      v-if="isImageUrl"
      :src="assetUrl(icon)"
      alt=""
      class="rounded-lg object-contain"
      :style="{ width: `${size + 4}px`, height: `${size + 4}px` }"
    />
    <component
      :is="iconSpec.comp"
      v-else
      :size="size"
      :style="{ color: iconSpec.color }"
    />
  </div>
</template>
