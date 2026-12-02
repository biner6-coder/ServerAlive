<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Check, Copy, RefreshCw, Sparkles, X } from 'lucide-vue-next'
import NodeIcon from '@/components/common/NodeIcon.vue'
import { api } from '@/api/client'
import { useAppStore } from '@/stores/app'
import { BUILTIN_ICONS } from '@/utils/format'
import type { NodeItem, NodeType } from '@/types/models'

const props = defineProps<{
  visible: boolean
  editingNode: NodeItem | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'saved', node: NodeItem): void
}>()

const { t } = useI18n()
const store = useAppStore()

const showIconGallery = ref(false)
const saving = ref(false)
const fetchingFavicon = ref(false)
const copiedKey = ref('')
const serverHostOverride = ref(`${window.location.hostname}:${store.agentPort}`)

const form = reactive({
  node_type: 'service' as NodeType,
  group_id: '',
  name: '',
  icon: 'builtin:globe',
  lan_url: '',
  wan_url: '',
  open_method: '_blank' as '_blank' | '_self',
  probe_enabled: true,
  probe_target: 'lan' as 'lan' | 'wan' | 'both',
  probe_interval_sec: 3600,
  skip_tls_verify: true,
  width: 360,
  height: 240,
  remark: '',
  agent_secret: '',
})

watch(
  () => [props.visible, props.editingNode] as const,
  ([vis, node]) => {
    if (!vis) return
    showIconGallery.value = false
    serverHostOverride.value = `${window.location.hostname}:${store.agentPort}`

    if (node) {
      form.node_type = node.node_type
      form.group_id = node.group_id || ''
      form.name = node.name
      form.icon = node.icon || 'builtin:globe'
      form.lan_url = node.lan_url || ''
      form.wan_url = node.wan_url || ''
      form.open_method = node.open_method || '_blank'
      form.probe_enabled = node.probe_enabled
      form.probe_target = node.probe_target || 'lan'
      form.probe_interval_sec = node.probe_interval_sec || 3600
      form.skip_tls_verify = node.skip_tls_verify
      form.width = node.width || 360
      form.height = node.height || 240
      form.remark = node.remark || ''
      form.agent_secret = node.agent_secret || ''
    } else {
      form.node_type = 'service'
      form.group_id = store.groups[0]?.id || ''
      form.name = ''
      form.icon = 'builtin:globe'
      form.lan_url = ''
      form.wan_url = ''
      form.open_method = '_blank'
      form.probe_enabled = true
      form.probe_target = 'lan'
      form.probe_interval_sec = store.settings.default_probe_interval_sec || 3600
      form.skip_tls_verify = true
      form.width = 360
      form.height = 240
      form.remark = ''
      form.agent_secret = ''
    }
  },
  { immediate: true },
)

function onNodeTypeChange(tType: NodeType) {
  form.node_type = tType
  if (!props.editingNode) {
    if (tType === 'host') {
      form.icon = 'builtin:server'
      form.probe_enabled = false
    } else if (tType === 'device') {
      form.icon = 'builtin:router'
      form.probe_enabled = false
    } else if (tType === 'service') {
      form.icon = 'builtin:globe'
      form.probe_enabled = true
    }
  }
}

const customIcons = computed(() => store.assets.filter((a) => a.category === 'icon'))

async function handleFetchFavicon() {
  const target = form.lan_url.trim() || form.wan_url.trim()
  if (!target) return
  fetchingFavicon.value = true
  try {
    const res = await api.fetchFavicon(target)
    if (res.icon_url) {
      form.icon = res.icon_url
      if (res.asset) {
        store.assets.unshift(res.asset)
      }
    }
  } catch {
    // Ignore fetch error
  } finally {
    fetchingFavicon.value = false
  }
}

async function handleRegenSecret() {
  if (!props.editingNode) return
  const updated = await api.regenerateSecret(props.editingNode.id)
  form.agent_secret = updated.agent_secret || ''
  const idx = store.nodes.findIndex((n) => n.id === updated.id)
  if (idx >= 0) store.nodes[idx] = updated
}

const linuxAgentCmd = computed(() => {
  const baseUrl = window.location.origin
  return `curl -fsSL ${baseUrl}/api/v1/agent/install.sh | sh -s -- -s ${serverHostOverride.value} -k ${form.agent_secret}`
})

const windowsAgentCmd = computed(() => {
  const baseUrl = window.location.origin
  return `irm ${baseUrl}/api/v1/agent/install.ps1 | iex; Install-ServerAliveAgent -Server "${serverHostOverride.value}" -Secret "${form.agent_secret}"`
})

async function copyText(key: string, text: string) {
  await navigator.clipboard.writeText(text)
  copiedKey.value = key
  setTimeout(() => {
    if (copiedKey.value === key) copiedKey.value = ''
  }, 1800)
}

async function handleSubmit() {
  if (!form.name.trim()) return
  saving.value = true
  try {
    if (props.editingNode) {
      const updated = await api.updateNode(props.editingNode.id, {
        ...props.editingNode,
        node_type: form.node_type,
        group_id: form.group_id,
        name: form.name.trim(),
        icon: form.icon,
        lan_url: form.lan_url.trim(),
        wan_url: form.wan_url.trim(),
        open_method: form.open_method,
        probe_enabled: form.probe_enabled,
        probe_target: form.probe_target,
        probe_interval_sec: Number(form.probe_interval_sec) || 3600,
        skip_tls_verify: form.skip_tls_verify,
        width: Number(form.width) || 360,
        height: Number(form.height) || 240,
        remark: form.remark,
      })
      const idx = store.nodes.findIndex((n) => n.id === updated.id)
      if (idx >= 0) store.nodes[idx] = updated
      emit('saved', updated)
    } else {
      store.recordHistoryBeforeChange()
      const offset = (store.nodes.length % 6) * 34
      const created = await api.createNode({
        node_type: form.node_type,
        group_id: form.group_id,
        name: form.name.trim(),
        icon: form.icon,
        lan_url: form.lan_url.trim(),
        wan_url: form.wan_url.trim(),
        open_method: form.open_method,
        probe_enabled: form.probe_enabled,
        probe_target: form.probe_target,
        probe_interval_sec: Number(form.probe_interval_sec) || 3600,
        skip_tls_verify: form.skip_tls_verify,
        pos_x: 420 + offset,
        pos_y: 220 + offset,
        width: Number(form.width) || 360,
        height: Number(form.height) || 240,
        remark: form.remark,
      })
      store.nodes.push(created)
      emit('saved', created)
    }
    emit('close')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="visible"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/55 p-4 backdrop-blur-sm"
      @click.self="emit('close')"
    >
      <div
        class="flex max-h-[90vh] w-full max-w-2xl flex-col overflow-hidden rounded-3xl border shadow-2xl backdrop-blur-xl"
        style="background: var(--sa-panel-solid); border-color: var(--sa-border-strong)"
      >
        <!-- Header -->
        <div class="flex items-center justify-between border-b px-6 py-4" style="border-color: var(--sa-border)">
          <h3 class="text-base font-bold">
            {{ editingNode ? t('nodeModal.editTitle') : t('nodeModal.addTitle') }}
          </h3>
          <button
            type="button"
            class="cursor-pointer rounded-xl p-1.5 opacity-70 transition hover:bg-white/10 hover:opacity-100"
            @click="emit('close')"
          >
            <X :size="18" />
          </button>
        </div>

        <!-- Body -->
        <form class="flex-1 space-y-4 overflow-y-auto px-6 py-5" @submit.prevent="handleSubmit">
          <!-- Node Category Tabs -->
          <div>
            <label class="mb-1.5 block text-xs font-semibold" style="color: var(--sa-text-secondary)">
              {{ t('nodeModal.nodeType') }}
            </label>
            <div class="grid grid-cols-2 gap-2 sm:grid-cols-5">
              <button
                v-for="nt in ['service', 'host', 'device', 'group_frame', 'note'] as NodeType[]"
                :key="nt"
                type="button"
                class="cursor-pointer rounded-xl border px-2.5 py-2 text-xs font-medium transition"
                :style="{
                  borderColor: form.node_type === nt ? 'var(--sa-accent)' : 'var(--sa-border)',
                  backgroundColor: form.node_type === nt ? 'var(--sa-accent-soft)' : 'transparent',
                  color: form.node_type === nt ? 'var(--sa-accent)' : 'var(--sa-text-secondary)',
                }"
                @click="onNodeTypeChange(nt)"
              >
                {{ t(`node.types.${nt}`) }}
              </button>
            </div>
          </div>

          <!-- Name & Group -->
          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <label class="mb-1 block text-xs font-medium" style="color: var(--sa-text-secondary)">
                {{ t('nodeModal.name') }} *
              </label>
              <input
                v-model="form.name"
                type="text"
                required
                :placeholder="t('nodeModal.namePlaceholder')"
                class="w-full rounded-xl border bg-black/15 px-3.5 py-2 text-sm outline-none"
                style="border-color: var(--sa-border)"
              />
            </div>

            <div v-if="form.node_type !== 'group_frame' && form.node_type !== 'note'">
              <label class="mb-1 block text-xs font-medium" style="color: var(--sa-text-secondary)">
                {{ t('nodeModal.group') }}
              </label>
              <select
                v-model="form.group_id"
                class="w-full rounded-xl border bg-black/15 px-3.5 py-2 text-sm outline-none"
                style="border-color: var(--sa-border); background-color: var(--sa-panel-solid)"
              >
                <option value="">{{ t('common.none') }}</option>
                <option v-for="g in store.groups" :key="g.id" :value="g.id">
                  {{ g.name }}
                </option>
              </select>
            </div>
          </div>

          <!-- Dimensions for Group Frame -->
          <div v-if="form.node_type === 'group_frame'" class="grid grid-cols-2 gap-4">
            <div>
              <label class="mb-1 block text-xs font-medium" style="color: var(--sa-text-secondary)">Width (px)</label>
              <input
                v-model.number="form.width"
                type="number"
                min="200"
                max="1600"
                class="w-full rounded-xl border bg-black/15 px-3.5 py-2 text-sm outline-none"
                style="border-color: var(--sa-border)"
              />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium" style="color: var(--sa-text-secondary)">Height (px)</label>
              <input
                v-model.number="form.height"
                type="number"
                min="140"
                max="1200"
                class="w-full rounded-xl border bg-black/15 px-3.5 py-2 text-sm outline-none"
                style="border-color: var(--sa-border)"
              />
            </div>
          </div>

          <!-- Icon Selector -->
          <div v-if="form.node_type !== 'group_frame' && form.node_type !== 'note'">
            <label class="mb-1.5 block text-xs font-medium" style="color: var(--sa-text-secondary)">
              {{ t('nodeModal.icon') }}
            </label>
            <div class="flex flex-wrap items-center gap-2.5">
              <NodeIcon :icon="form.icon" :node-type="form.node_type" :size="22" />
              <input
                v-model="form.icon"
                type="text"
                class="min-w-[180px] flex-1 rounded-xl border bg-black/15 px-3 py-2 text-xs outline-none"
                style="border-color: var(--sa-border)"
              />
              <button
                type="button"
                class="cursor-pointer rounded-xl border px-3 py-2 text-xs font-medium transition hover:bg-white/5"
                style="border-color: var(--sa-border)"
                @click="showIconGallery = !showIconGallery"
              >
                {{ t('nodeModal.chooseIcon') }}
              </button>
              <button
                v-if="form.lan_url || form.wan_url"
                type="button"
                :disabled="fetchingFavicon"
                class="inline-flex cursor-pointer items-center gap-1 rounded-xl border px-3 py-2 text-xs font-medium transition hover:bg-white/5"
                style="border-color: var(--sa-border); color: var(--sa-accent)"
                @click="handleFetchFavicon"
              >
                <Sparkles :size="13" />
                {{ t('nodeModal.fetchFavicon') }}
              </button>
            </div>

            <!-- Inline Icon Picker Drawer -->
            <div
              v-if="showIconGallery"
              class="mt-2.5 max-h-44 overflow-y-auto rounded-2xl border p-3"
              style="border-color: var(--sa-border)"
            >
              <div class="grid grid-cols-6 gap-2 sm:grid-cols-9">
                <button
                  v-for="ic in BUILTIN_ICONS"
                  :key="ic.key"
                  type="button"
                  class="flex cursor-pointer flex-col items-center gap-1 rounded-xl p-1.5 transition hover:bg-white/10"
                  :style="{
                    outline: form.icon === ic.key ? '2px solid var(--sa-accent)' : 'none',
                  }"
                  :title="ic.label"
                  @click="form.icon = ic.key"
                >
                  <NodeIcon :icon="ic.key" :size="18" />
                </button>
                <button
                  v-for="ca in customIcons"
                  :key="ca.id"
                  type="button"
                  class="flex cursor-pointer flex-col items-center gap-1 rounded-xl p-1.5 transition hover:bg-white/10"
                  :style="{
                    outline: form.icon === ca.url_path ? '2px solid var(--sa-accent)' : 'none',
                  }"
                  :title="ca.name"
                  @click="form.icon = ca.url_path"
                >
                  <NodeIcon :icon="ca.url_path" :size="18" />
                </button>
              </div>
            </div>
          </div>

          <!-- LAN & WAN Dual URLs -->
          <div
            v-if="form.node_type !== 'group_frame' && form.node_type !== 'note'"
            class="grid grid-cols-1 gap-4 sm:grid-cols-2"
          >
            <div>
              <label class="mb-1 block text-xs font-medium" style="color: var(--sa-text-secondary)">
                {{ t('nodeModal.lanUrl') }}
              </label>
              <input
                v-model="form.lan_url"
                type="text"
                :placeholder="t('nodeModal.lanUrlPlaceholder')"
                class="w-full rounded-xl border bg-black/15 px-3.5 py-2 text-xs outline-none"
                style="border-color: var(--sa-border)"
              />
            </div>

            <div>
              <label class="mb-1 block text-xs font-medium" style="color: var(--sa-text-secondary)">
                {{ t('nodeModal.wanUrl') }}
              </label>
              <input
                v-model="form.wan_url"
                type="text"
                :placeholder="t('nodeModal.wanUrlPlaceholder')"
                class="w-full rounded-xl border bg-black/15 px-3.5 py-2 text-xs outline-none"
                style="border-color: var(--sa-border)"
              />
            </div>
          </div>

          <!-- Server Reachability Probe Config (For Web UI Services & Optional Devices) -->
          <div
            v-if="form.node_type === 'service' || form.node_type === 'device'"
            class="space-y-3 rounded-2xl border p-4"
            style="border-color: var(--sa-border)"
          >
            <div class="flex items-center justify-between">
              <span class="text-xs font-semibold">{{ t('nodeModal.probeEnabled') }}</span>
              <input v-model="form.probe_enabled" type="checkbox" class="h-4 w-4 accent-emerald-500" />
            </div>

            <div v-if="form.probe_enabled" class="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div>
                <label class="mb-1 block text-xs" style="color: var(--sa-text-secondary)">
                  {{ t('nodeModal.probeTarget') }}
                </label>
                <select
                  v-model="form.probe_target"
                  class="w-full rounded-xl border px-3 py-2 text-xs outline-none"
                  style="border-color: var(--sa-border); background-color: var(--sa-panel-solid)"
                >
                  <option value="lan">{{ t('nodeModal.probeTargetLan') }}</option>
                  <option value="wan">{{ t('nodeModal.probeTargetWan') }}</option>
                  <option value="both">{{ t('nodeModal.probeTargetBoth') }}</option>
                </select>
              </div>

              <div>
                <label class="mb-1 block text-xs" style="color: var(--sa-text-secondary)">
                  {{ t('nodeModal.probeInterval') }}
                </label>
                <select
                  v-model.number="form.probe_interval_sec"
                  class="w-full rounded-xl border px-3 py-2 text-xs outline-none"
                  style="border-color: var(--sa-border); background-color: var(--sa-panel-solid)"
                >
                  <option :value="60">{{ t('nodeModal.interval1m') }}</option>
                  <option :value="300">{{ t('nodeModal.interval5m') }}</option>
                  <option :value="900">{{ t('nodeModal.interval15m') }}</option>
                  <option :value="1800">{{ t('nodeModal.interval30m') }}</option>
                  <option :value="3600">{{ t('nodeModal.interval1h') }}</option>
                  <option :value="21600">{{ t('nodeModal.interval6h') }}</option>
                  <option :value="86400">{{ t('nodeModal.interval24h') }}</option>
                </select>
              </div>

              <label class="col-span-full flex items-center gap-2 text-xs" style="color: var(--sa-text-secondary)">
                <input v-model="form.skip_tls_verify" type="checkbox" class="accent-emerald-500" />
                {{ t('nodeModal.skipTls') }}
              </label>
            </div>
          </div>

          <!-- Cross-Platform Agent Setup Instructions (When Editing a Host Node) -->
          <div
            v-if="form.node_type === 'host' && editingNode && form.agent_secret"
            class="space-y-3 rounded-2xl border p-4"
            style="border-color: var(--sa-border); background: rgba(16, 185, 129, 0.05)"
          >
            <div class="flex items-center justify-between">
              <span class="text-xs font-bold" style="color: var(--sa-accent)">
                {{ t('nodeModal.agentSection') }}
              </span>
              <button
                type="button"
                class="inline-flex cursor-pointer items-center gap-1 rounded-lg border px-2 py-1 text-[11px] hover:bg-white/10"
                style="border-color: var(--sa-border)"
                @click="handleRegenSecret"
              >
                <RefreshCw :size="11" />
                {{ t('nodeModal.regenerateSecret') }}
              </button>
            </div>

            <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
              <div>
                <label class="mb-1 block text-[11px]" style="color: var(--sa-text-muted)">
                  {{ t('nodeModal.serverAddr') }}
                </label>
                <input
                  v-model="serverHostOverride"
                  type="text"
                  class="w-full rounded-lg border bg-black/20 px-2.5 py-1.5 font-mono text-xs outline-none"
                  style="border-color: var(--sa-border)"
                />
              </div>
              <div>
                <label class="mb-1 block text-[11px]" style="color: var(--sa-text-muted)">
                  {{ t('nodeModal.agentSecret') }}
                </label>
                <input
                  :value="form.agent_secret"
                  readonly
                  class="w-full rounded-lg border bg-black/20 px-2.5 py-1.5 font-mono text-xs outline-none"
                  style="border-color: var(--sa-border)"
                />
              </div>
            </div>

            <div>
              <div class="mb-1 flex items-center justify-between text-[11px]" style="color: var(--sa-text-muted)">
                <span>{{ t('nodeModal.linuxCmd') }}</span>
                <button
                  type="button"
                  class="inline-flex cursor-pointer items-center gap-1 text-emerald-400"
                  @click="copyText('linux', linuxAgentCmd)"
                >
                  <Check v-if="copiedKey === 'linux'" :size="12" />
                  <Copy v-else :size="12" />
                  {{ copiedKey === 'linux' ? t('common.copied') : t('common.copy') }}
                </button>
              </div>
              <pre class="overflow-x-auto rounded-xl bg-slate-950 p-2.5 font-mono text-[11px] text-emerald-300">{{ linuxAgentCmd }}</pre>
            </div>

            <div>
              <div class="mb-1 flex items-center justify-between text-[11px]" style="color: var(--sa-text-muted)">
                <span>{{ t('nodeModal.winCmd') }}</span>
                <button
                  type="button"
                  class="inline-flex cursor-pointer items-center gap-1 text-sky-400"
                  @click="copyText('win', windowsAgentCmd)"
                >
                  <Check v-if="copiedKey === 'win'" :size="12" />
                  <Copy v-else :size="12" />
                  {{ copiedKey === 'win' ? t('common.copied') : t('common.copy') }}
                </button>
              </div>
              <pre class="overflow-x-auto rounded-xl bg-slate-950 p-2.5 font-mono text-[11px] text-sky-300">{{ windowsAgentCmd }}</pre>
            </div>
          </div>

          <!-- Remarks -->
          <div>
            <label class="mb-1 block text-xs font-medium" style="color: var(--sa-text-secondary)">
              {{ t('nodeModal.remark') }}
            </label>
            <textarea
              v-model="form.remark"
              rows="3"
              :placeholder="t('nodeModal.remarkPlaceholder')"
              class="w-full rounded-xl border bg-black/15 px-3.5 py-2 text-xs outline-none"
              style="border-color: var(--sa-border)"
            />
          </div>
        </form>

        <!-- Footer -->
        <div class="flex justify-end gap-2.5 border-t px-6 py-4" style="border-color: var(--sa-border)">
          <button
            type="button"
            class="cursor-pointer rounded-xl border px-4 py-2 text-xs font-medium transition hover:bg-white/5"
            style="border-color: var(--sa-border); color: var(--sa-text-secondary)"
            @click="emit('close')"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            :disabled="saving || !form.name.trim()"
            class="cursor-pointer rounded-xl px-5 py-2 text-xs font-semibold text-white shadow-lg transition hover:opacity-95 disabled:opacity-50"
            style="background-color: var(--sa-accent)"
            @click="handleSubmit"
          >
            {{ t('common.save') }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
