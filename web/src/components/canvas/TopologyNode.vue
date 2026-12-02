<script setup lang="ts">
import { computed, ref } from 'vue'
import { Handle, Position } from '@vue-flow/core'
import { useI18n } from 'vue-i18n'
import { ArrowDown, ArrowUp, ChevronDown, ExternalLink, StickyNote } from 'lucide-vue-next'
import NodeIcon from '@/components/common/NodeIcon.vue'
import { useAppStore } from '@/stores/app'
import { formatBytes, formatSpeedBps, formatUptime } from '@/utils/format'
import type { NodeItem } from '@/types/models'

const props = defineProps<{
  node: NodeItem
}>()

const emit = defineEmits<{
  (e: 'contextmenu', ev: MouseEvent, node: NodeItem): void
}>()

const { t } = useI18n()
const store = useAppStore()
const expanded = ref(false)

const liveHost = computed(() => store.liveHosts[props.node.id])
const metrics = computed(() => liveHost.value?.metrics)
const openableUrl = computed(() => store.resolveOpenUrl(props.node))

const statusDotClass = computed(() => {
  if (props.node.status === 'online') {
    return 'bg-emerald-500 shadow-[0_0_10px_rgba(16,185,129,0.85)]'
  }
  if (props.node.status === 'offline') {
    return 'bg-rose-500 shadow-[0_0_10px_rgba(244,63,94,0.85)]'
  }
  return 'bg-slate-400/70'
})

const statusLabel = computed(() => {
  if (props.node.status === 'online') return t('node.status.online')
  if (props.node.status === 'offline') return t('node.status.offline')
  return t('node.status.unknown')
})

function handlePrimaryClick() {
  if (openableUrl.value) {
    store.openNodeUrl(props.node)
  }
}

function toggleExpand() {
  expanded.value = !expanded.value
}

function onRightClick(ev: MouseEvent) {
  emit('contextmenu', ev, props.node)
}

const formattedLastCheck = computed(() => {
  if (!props.node.last_check_at) return '--'
  const d = new Date(props.node.last_check_at)
  if (Number.isNaN(d.getTime())) return '--'
  return d.toLocaleTimeString()
})
</script>

<template>
  <!-- Group Area Frame (Obsidian Canvas / draw.io style) -->
  <div
    v-if="node.node_type === 'group_frame'"
    class="rounded-2xl border-2 border-dashed p-3 transition-colors"
    :style="{
      width: `${Math.max(node.width || 360, 220)}px`,
      height: `${Math.max(node.height || 240, 140)}px`,
      borderColor: 'var(--sa-accent)',
      background: 'var(--sa-accent-soft)',
    }"
    @contextmenu.prevent.stop="onRightClick"
  >
    <div
      class="inline-flex items-center gap-1.5 rounded-lg px-2.5 py-1 text-xs font-semibold backdrop-blur-md"
      style="background: var(--sa-panel-bg); color: var(--sa-text-primary)"
    >
      <span>{{ node.name }}</span>
    </div>
    <p v-if="node.remark" class="mt-1.5 px-1 text-xs" style="color: var(--sa-text-secondary)">
      {{ node.remark }}
    </p>
  </div>

  <!-- Sticky Note Card (Obsidian Whiteboard style) -->
  <div
    v-else-if="node.node_type === 'note'"
    class="min-w-[200px] max-w-[280px] rounded-2xl border p-3.5 shadow-lg backdrop-blur-xl"
    style="
      background: rgba(251, 191, 36, 0.14);
      border-color: rgba(251, 191, 36, 0.38);
      color: var(--sa-text-primary);
    "
    @contextmenu.prevent.stop="onRightClick"
  >
    <Handle id="left" type="target" :position="Position.Left" />
    <Handle id="right" type="source" :position="Position.Right" />
    <div class="mb-1.5 flex items-center gap-1.5 text-xs font-bold text-amber-400">
      <StickyNote :size="14" />
      <span class="truncate">{{ node.name }}</span>
    </div>
    <p class="whitespace-pre-wrap text-xs leading-relaxed" style="color: var(--sa-text-secondary)">
      {{ node.remark || t('node.noRemark') }}
    </p>
  </div>

  <!-- Standard UniFi Device / Host / Web Service Node -->
  <div
    v-else
    class="group relative w-[248px] select-none rounded-2xl border shadow-xl backdrop-blur-xl transition-all duration-200 hover:-translate-y-0.5"
    style="background: var(--sa-card-bg); border-color: var(--sa-border-strong)"
    @contextmenu.prevent.stop="onRightClick"
  >
    <!-- 4-Direction Connection Handles -->
    <Handle id="left" type="target" :position="Position.Left" />
    <Handle id="top" type="target" :position="Position.Top" />
    <Handle id="right" type="source" :position="Position.Right" />
    <Handle id="bottom" type="source" :position="Position.Bottom" />

    <!-- Main Row -->
    <div class="flex items-center gap-3 p-3">
      <!-- Left-Clickable Body (Opens Web UI if URL exists) -->
      <div
        class="flex min-w-0 flex-1 items-center gap-2.5"
        :class="openableUrl ? 'cursor-pointer' : ''"
        @click="handlePrimaryClick"
      >
        <div class="relative shrink-0">
          <NodeIcon :icon="node.icon" :node-type="node.node_type" :size="20" />
          <!-- Status Indicator Dot (Green = Normal, Red = Abnormal/Closed) -->
          <span
            class="absolute -right-0.5 -bottom-0.5 h-3 w-3 rounded-full border-2 transition-colors"
            style="border-color: var(--sa-panel-solid)"
            :class="statusDotClass"
            :title="statusLabel"
          />
        </div>

        <div class="min-w-0 flex-1">
          <div class="flex items-center gap-1">
            <span class="truncate text-sm font-semibold leading-tight">
              {{ node.name }}
            </span>
            <ExternalLink
              v-if="openableUrl"
              :size="11"
              class="shrink-0 opacity-0 transition-opacity group-hover:opacity-65"
              style="color: var(--sa-accent)"
            />
          </div>
          <div class="mt-0.5 flex items-center gap-1.5 text-[11px]" style="color: var(--sa-text-muted)">
            <span class="truncate">{{ t(`node.types.${node.node_type}`) }}</span>
            <template v-if="node.node_type === 'service' && node.probe_enabled && node.last_latency_ms > 0">
              <span>·</span>
              <span class="font-mono text-[10px] text-emerald-400">{{ node.last_latency_ms }}ms</span>
            </template>
          </div>
        </div>
      </div>

      <!-- Trailing Inverted Triangle (▼) Toggle Button -->
      <button
        type="button"
        class="nodrag nopan flex h-7 w-7 shrink-0 cursor-pointer items-center justify-center rounded-lg border transition hover:bg-white/10"
        style="border-color: var(--sa-border); color: var(--sa-text-secondary)"
        :title="t('node.expandMore')"
        @click.stop="toggleExpand"
      >
        <ChevronDown
          :size="15"
          class="transition-transform duration-200"
          :class="expanded ? 'rotate-180' : ''"
        />
      </button>
    </div>

    <!-- Compact Live Metrics Bar for Monitored Host Nodes (Nezha Style) -->
    <div
      v-if="node.node_type === 'host'"
      class="border-t px-3 py-2 text-[11px]"
      style="border-color: var(--sa-border)"
    >
      <div class="mb-1.5 grid grid-cols-2 gap-2">
        <div>
          <div class="mb-0.5 flex justify-between text-[10px]" style="color: var(--sa-text-muted)">
            <span>{{ t('node.cpu') }}</span>
            <span class="font-mono font-semibold" style="color: var(--sa-text-primary)">
              {{ metrics ? `${metrics.cpu_percent.toFixed(1)}%` : '--' }}
            </span>
          </div>
          <div class="h-1.5 overflow-hidden rounded-full bg-slate-500/20">
            <div
              class="h-full rounded-full transition-all duration-300"
              style="background: var(--sa-accent)"
              :style="{ width: `${Math.min(metrics?.cpu_percent || 0, 100)}%` }"
            />
          </div>
        </div>

        <div>
          <div class="mb-0.5 flex justify-between text-[10px]" style="color: var(--sa-text-muted)">
            <span>{{ t('node.memory') }}</span>
            <span class="font-mono font-semibold" style="color: var(--sa-text-primary)">
              {{ metrics ? `${metrics.mem_percent.toFixed(1)}%` : '--' }}
            </span>
          </div>
          <div class="h-1.5 overflow-hidden rounded-full bg-slate-500/20">
            <div
              class="h-full rounded-full bg-sky-400 transition-all duration-300"
              :style="{ width: `${Math.min(metrics?.mem_percent || 0, 100)}%` }"
            />
          </div>
        </div>
      </div>

      <div class="flex items-center justify-between font-mono text-[10px]" style="color: var(--sa-text-secondary)">
        <span class="inline-flex items-center gap-0.5 text-emerald-400">
          <ArrowDown :size="10" />
          {{ formatSpeedBps(metrics?.net_rx_speed_bps) }}
        </span>
        <span class="inline-flex items-center gap-0.5 text-sky-400">
          <ArrowUp :size="10" />
          {{ formatSpeedBps(metrics?.net_tx_speed_bps) }}
        </span>
      </div>
    </div>

    <!-- Collapsible More Info / Remarks Drawer (Triggered by ▼) -->
    <div
      v-if="expanded"
      class="nodrag nopan space-y-2 border-t px-3 py-2.5 text-xs"
      style="border-color: var(--sa-border); background: rgba(15, 23, 42, 0.16)"
    >
      <div class="flex items-center justify-between text-[11px]">
        <span style="color: var(--sa-text-muted)">{{ statusLabel }}</span>
        <span
          v-if="node.last_latency_ms > 0"
          class="rounded bg-emerald-500/15 px-1.5 py-0.5 font-mono text-[10px] text-emerald-400"
        >
          {{ node.last_latency_ms }} ms
        </span>
      </div>

      <!-- Detailed Host Metrics when Host Node is Expanded -->
      <div v-if="node.node_type === 'host'" class="space-y-1 rounded-xl border p-2 text-[11px]" style="border-color: var(--sa-border)">
        <div class="flex justify-between">
          <span style="color: var(--sa-text-muted)">{{ t('node.memory') }}</span>
          <span class="font-mono">
            {{ formatBytes(metrics?.mem_used_bytes) }} / {{ formatBytes(metrics?.mem_total_bytes) }}
          </span>
        </div>
        <div class="flex justify-between">
          <span style="color: var(--sa-text-muted)">{{ t('node.totalTraffic') }}</span>
          <span class="font-mono">
            ↓{{ formatBytes(metrics?.net_rx_total_bytes) }} · ↑{{ formatBytes(metrics?.net_tx_total_bytes) }}
          </span>
        </div>
        <div class="flex justify-between">
          <span style="color: var(--sa-text-muted)">{{ t('node.uptime') }}</span>
          <span class="font-mono">
            {{
              formatUptime(metrics?.uptime_seconds, {
                d: t('node.days'),
                h: t('node.hours'),
                m: t('node.minutes'),
              })
            }}
          </span>
        </div>
      </div>

      <!-- Detailed Web Probe Status when Service Node is Expanded -->
      <div
        v-if="node.node_type === 'service' && node.probe_enabled"
        class="space-y-1 rounded-xl border p-2 text-[11px]"
        style="border-color: var(--sa-border)"
      >
        <div class="flex justify-between">
          <span style="color: var(--sa-text-muted)">{{ t('node.lastCheck') }}</span>
          <span class="font-mono">{{ formattedLastCheck }}</span>
        </div>
        <div v-if="node.last_error" class="truncate text-[10px] text-rose-400" :title="node.last_error">
          {{ node.last_error }}
        </div>
      </div>

      <!-- Configured LAN / WAN URLs -->
      <div v-if="node.lan_url || node.wan_url" class="space-y-0.5 text-[10px]" style="color: var(--sa-text-muted)">
        <div v-if="node.lan_url" class="truncate">
          <strong class="mr-1">{{ t('node.lanUrl') }}:</strong>{{ node.lan_url }}
        </div>
        <div v-if="node.wan_url" class="truncate">
          <strong class="mr-1">{{ t('node.wanUrl') }}:</strong>{{ node.wan_url }}
        </div>
      </div>

      <!-- User Remarks -->
      <div class="pt-0.5">
        <div class="mb-0.5 text-[10px] font-semibold uppercase" style="color: var(--sa-text-muted)">
          {{ t('node.remarkLabel') }}
        </div>
        <p class="whitespace-pre-wrap text-[11px] leading-relaxed" style="color: var(--sa-text-secondary)">
          {{ node.remark || t('node.noRemark') }}
        </p>
      </div>
    </div>
  </div>
</template>
