<script setup lang="ts">
import { computed, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowDown, ArrowUp, ChevronDown, ExternalLink, Folder } from 'lucide-vue-next'
import NodeIcon from '@/components/common/NodeIcon.vue'
import { useAppStore } from '@/stores/app'
import { formatBytes, formatSpeedBps, formatUptime } from '@/utils/format'
import type { NodeItem } from '@/types/models'

const emit = defineEmits<{
  (e: 'node-contextmenu', ev: MouseEvent, node: NodeItem): void
}>()

const { t } = useI18n()
const store = useAppStore()
const expandedMap = reactive<Record<string, boolean>>({})

const sections = computed(() => {
  const validNodes = store.nodes.filter(
    (n) => n.node_type !== 'group_frame' && n.node_type !== 'note',
  )

  const result: Array<{ id: string; name: string; items: NodeItem[] }> = []

  for (const g of store.groups) {
    if (store.selectedGroupId !== 'all' && store.selectedGroupId !== g.id) {
      continue
    }
    const items = validNodes.filter((n) => n.group_id === g.id)
    if (items.length > 0 || store.selectedGroupId === g.id) {
      result.push({ id: g.id, name: g.name, items })
    }
  }

  if (store.selectedGroupId === 'all') {
    const knownGroupIds = new Set(store.groups.map((g) => g.id))
    const ungrouped = validNodes.filter((n) => !n.group_id || !knownGroupIds.has(n.group_id))
    if (ungrouped.length > 0) {
      result.push({ id: 'ungrouped', name: t('header.allGroups'), items: ungrouped })
    }
  }

  return result
})

function statusDotClass(node: NodeItem) {
  if (node.status === 'online') {
    return 'bg-emerald-500 shadow-[0_0_8px_rgba(16,185,129,0.85)]'
  }
  if (node.status === 'offline') {
    return 'bg-rose-500 shadow-[0_0_8px_rgba(244,63,94,0.85)]'
  }
  return 'bg-slate-400/70'
}

function toggleExpand(id: string) {
  expandedMap[id] = !expandedMap[id]
}
</script>

<template>
  <div class="h-full w-full overflow-y-auto px-4 pt-20 pb-16 sm:px-8">
    <div class="mx-auto max-w-6xl space-y-8">
      <section v-for="sec in sections" :key="sec.id">
        <div class="mb-3.5 flex items-center gap-2">
          <Folder :size="16" style="color: var(--sa-accent)" />
          <h2 class="text-base font-bold tracking-wide">{{ sec.name }}</h2>
          <span
            class="rounded-full px-2 py-0.5 text-[11px] font-medium"
            style="background: var(--sa-accent-soft); color: var(--sa-accent)"
          >
            {{ sec.items.length }}
          </span>
        </div>

        <div class="grid grid-cols-1 gap-3.5 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
          <div
            v-for="node in sec.items"
            :key="node.id"
            class="group rounded-2xl border shadow-lg backdrop-blur-xl transition-all duration-200 hover:-translate-y-0.5"
            style="background: var(--sa-card-bg); border-color: var(--sa-border-strong)"
            @contextmenu.prevent="emit('node-contextmenu', $event, node)"
          >
            <div class="flex items-center gap-3 p-3.5">
              <!-- Clickable Card Body -->
              <div
                class="flex min-w-0 flex-1 items-center gap-3"
                :class="store.resolveOpenUrl(node) ? 'cursor-pointer' : ''"
                @click="store.openNodeUrl(node)"
              >
                <div class="relative shrink-0">
                  <NodeIcon :icon="node.icon" :node-type="node.node_type" :size="22" />
                  <span
                    class="absolute -right-0.5 -bottom-0.5 h-3 w-3 rounded-full border-2"
                    style="border-color: var(--sa-panel-solid)"
                    :class="statusDotClass(node)"
                  />
                </div>

                <div class="min-w-0 flex-1">
                  <div class="flex items-center gap-1.5">
                    <span class="truncate text-sm font-semibold">{{ node.name }}</span>
                    <ExternalLink
                      v-if="store.resolveOpenUrl(node)"
                      :size="12"
                      class="shrink-0 opacity-0 transition group-hover:opacity-70"
                      style="color: var(--sa-accent)"
                    />
                  </div>
                  <p class="mt-0.5 truncate text-xs" style="color: var(--sa-text-muted)">
                    {{ node.remark || t(`node.types.${node.node_type}`) }}
                  </p>
                </div>
              </div>

              <!-- Trailing Inverted Triangle (▼) -->
              <button
                type="button"
                class="flex h-7 w-7 shrink-0 cursor-pointer items-center justify-center rounded-lg border transition hover:bg-white/10"
                style="border-color: var(--sa-border); color: var(--sa-text-secondary)"
                :title="t('node.expandMore')"
                @click.stop="toggleExpand(node.id)"
              >
                <ChevronDown
                  :size="15"
                  class="transition-transform duration-200"
                  :class="expandedMap[node.id] ? 'rotate-180' : ''"
                />
              </button>
            </div>

            <!-- Host Mini Metrics -->
            <div
              v-if="node.node_type === 'host'"
              class="border-t px-3.5 py-2 text-[11px]"
              style="border-color: var(--sa-border)"
            >
              <div class="flex items-center justify-between font-mono">
                <span>
                  CPU {{ store.liveHosts[node.id]?.metrics?.cpu_percent?.toFixed(1) ?? '--' }}% ·
                  MEM {{ store.liveHosts[node.id]?.metrics?.mem_percent?.toFixed(1) ?? '--' }}%
                </span>
                <span class="inline-flex items-center gap-1.5 text-[10px]">
                  <span class="inline-flex items-center text-emerald-400">
                    <ArrowDown :size="10" />
                    {{ formatSpeedBps(store.liveHosts[node.id]?.metrics?.net_rx_speed_bps) }}
                  </span>
                  <span class="inline-flex items-center text-sky-400">
                    <ArrowUp :size="10" />
                    {{ formatSpeedBps(store.liveHosts[node.id]?.metrics?.net_tx_speed_bps) }}
                  </span>
                </span>
              </div>
            </div>

            <!-- Collapsible Detail Section -->
            <div
              v-if="expandedMap[node.id]"
              class="space-y-1.5 border-t px-3.5 py-2.5 text-xs"
              style="border-color: var(--sa-border); background: rgba(15, 23, 42, 0.14)"
            >
              <div class="flex items-center justify-between text-[11px]">
                <span style="color: var(--sa-text-muted)">{{ t(`node.status.${node.status}`) }}</span>
                <span v-if="node.last_latency_ms > 0" class="font-mono text-emerald-400">
                  {{ node.last_latency_ms }} ms
                </span>
              </div>

              <div v-if="node.node_type === 'host' && store.liveHosts[node.id]?.metrics" class="space-y-1 text-[11px] font-mono">
                <div>
                  {{ t('node.memory') }}:
                  {{ formatBytes(store.liveHosts[node.id]?.metrics?.mem_used_bytes) }} /
                  {{ formatBytes(store.liveHosts[node.id]?.metrics?.mem_total_bytes) }}
                </div>
                <div>
                  {{ t('node.uptime') }}:
                  {{
                    formatUptime(store.liveHosts[node.id]?.metrics?.uptime_seconds, {
                      d: t('node.days'),
                      h: t('node.hours'),
                      m: t('node.minutes'),
                    })
                  }}
                </div>
              </div>

              <div v-if="node.lan_url" class="truncate text-[11px]" style="color: var(--sa-text-muted)">
                {{ t('node.lanUrl') }}: {{ node.lan_url }}
              </div>
              <div v-if="node.wan_url" class="truncate text-[11px]" style="color: var(--sa-text-muted)">
                {{ t('node.wanUrl') }}: {{ node.wan_url }}
              </div>
              <p class="pt-0.5 whitespace-pre-wrap text-[11px]" style="color: var(--sa-text-secondary)">
                {{ node.remark || t('node.noRemark') }}
              </p>
            </div>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>
