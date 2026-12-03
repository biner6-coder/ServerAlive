<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  Globe2,
  LayoutGrid,
  LogOut,
  Network,
  Plus,
  RefreshCw,
  Settings,
  Wifi,
} from 'lucide-vue-next'
import BackgroundLayer from '@/components/common/BackgroundLayer.vue'
import TopologyCanvas from '@/components/canvas/TopologyCanvas.vue'
import GroupCardView from '@/components/card-view/GroupCardView.vue'
import ClockWidget from '@/components/widgets/ClockWidget.vue'
import NodeContextMenu from '@/components/modals/NodeContextMenu.vue'
import NodeEditModal from '@/components/modals/NodeEditModal.vue'
import DeleteConfirmModal from '@/components/modals/DeleteConfirmModal.vue'
import SettingsModal from '@/components/settings/SettingsModal.vue'
import { api } from '@/api/client'
import { useAppStore } from '@/stores/app'
import { assetUrl, IS_DEMO_MODE } from '@/utils/format'
import type { NodeItem } from '@/types/models'

const { t, locale } = useI18n()
const store = useAppStore()

const showNodeModal = ref(false)
const editingNode = ref<NodeItem | null>(null)

const showDeleteModal = ref(false)
const deletingNode = ref<NodeItem | null>(null)

const showSettingsModal = ref(false)
const probingAll = ref(false)

const ctxMenu = reactive({
  visible: false,
  x: 0,
  y: 0,
  node: null as NodeItem | null,
})

function openContextMenu(ev: MouseEvent, node: NodeItem) {
  ctxMenu.x = ev.clientX
  ctxMenu.y = ev.clientY
  ctxMenu.node = node
  ctxMenu.visible = true
}

function handleAddNode() {
  editingNode.value = null
  showNodeModal.value = true
}

function handleEditNode(node: NodeItem) {
  editingNode.value = node
  showNodeModal.value = true
}

function handleAskDeleteNode(node: NodeItem) {
  deletingNode.value = node
  showDeleteModal.value = true
}

async function handleConfirmDelete() {
  const target = deletingNode.value
  if (!target) return
  store.recordHistoryBeforeChange()
  await api.deleteNode(target.id)
  store.nodes = store.nodes.filter((n) => n.id !== target.id)
  store.edges = store.edges.filter((e) => e.source_id !== target.id && e.target_id !== target.id)
  showDeleteModal.value = false
  deletingNode.value = null
}

async function handleProbeSingle(node: NodeItem) {
  const res = await api.probeNode(node.id)
  const target = store.nodes.find((n) => n.id === node.id)
  if (target && res) {
    target.status = res.status
    target.last_latency_ms = res.last_latency_ms
    target.last_check_at = res.last_check_at
    target.last_error = res.last_error
  }
}

async function handleProbeAll() {
  probingAll.value = true
  try {
    await api.probeAllNodes()
  } finally {
    setTimeout(() => {
      probingAll.value = false
    }, 800)
  }
}

async function switchView(view: 'canvas' | 'cards') {
  store.activeView = view
  await store.saveSettings({ default_view: view })
}

async function toggleNetworkMode() {
  const next = store.settings.network_mode === 'lan' ? 'wan' : 'lan'
  await store.saveSettings({ network_mode: next })
}
</script>

<template>
  <div class="relative h-screen w-screen overflow-hidden">
    <!-- Custom Wallpaper / Solid Color Background Layer -->
    <BackgroundLayer
      :bg-type="store.settings.bg_type"
      :bg-value="store.settings.bg_value"
      :bg-blur="store.settings.bg_blur"
      :bg-overlay="store.settings.bg_overlay"
    />

    <!-- Top Floating Glass Navigation Bar -->
    <header
      class="fixed top-3 right-4 left-4 z-30 flex items-center justify-between gap-3 rounded-2xl border px-3.5 py-2 shadow-xl backdrop-blur-xl"
      style="background: var(--sa-panel-bg); border-color: var(--sa-border-strong)"
    >
      <!-- Left: Brand + Group Filter Pills -->
      <div class="flex min-w-0 items-center gap-3">
        <div class="flex shrink-0 items-center gap-2.5">
          <img
            :src="assetUrl('/builtin-assets/logo.png')"
            alt="Logo"
            class="h-8 w-8 rounded-xl bg-white/90 p-1 shadow-sm"
          />
          <span class="hidden text-sm font-bold tracking-tight sm:inline">
            {{ store.settings.app_name }}
          </span>
        </div>

        <div class="hidden h-4 w-px md:block" style="background: var(--sa-border)" />

        <!-- Group Switcher Pills -->
        <div class="hidden items-center gap-1 overflow-x-auto md:flex">
          <button
            type="button"
            class="cursor-pointer rounded-xl px-2.5 py-1 text-xs font-medium whitespace-nowrap transition"
            :style="{
              backgroundColor: store.selectedGroupId === 'all' ? 'var(--sa-accent-soft)' : 'transparent',
              color: store.selectedGroupId === 'all' ? 'var(--sa-accent)' : 'var(--sa-text-secondary)',
            }"
            @click="store.selectedGroupId = 'all'"
          >
            {{ t('header.allGroups') }}
          </button>

          <button
            v-for="grp in store.groups"
            :key="grp.id"
            type="button"
            class="cursor-pointer rounded-xl px-2.5 py-1 text-xs font-medium whitespace-nowrap transition"
            :style="{
              backgroundColor: store.selectedGroupId === grp.id ? 'var(--sa-accent-soft)' : 'transparent',
              color: store.selectedGroupId === grp.id ? 'var(--sa-accent)' : 'var(--sa-text-secondary)',
            }"
            @click="store.selectedGroupId = grp.id"
          >
            {{ grp.name }}
          </button>
        </div>
      </div>

      <!-- Right: View Toggle, LAN/WAN Switch, Add Node, Settings -->
      <div class="flex shrink-0 items-center gap-2">
        <!-- Dual View Switcher: Topology Canvas <-> Group Card View -->
        <div
          class="flex items-center rounded-xl border p-0.5"
          style="border-color: var(--sa-border)"
        >
          <button
            type="button"
            class="inline-flex cursor-pointer items-center gap-1.5 rounded-lg px-2.5 py-1 text-xs font-medium transition"
            :style="{
              backgroundColor: store.activeView === 'canvas' ? 'var(--sa-accent)' : 'transparent',
              color: store.activeView === 'canvas' ? '#ffffff' : 'var(--sa-text-secondary)',
            }"
            @click="switchView('canvas')"
          >
            <Network :size="13" />
            <span class="hidden sm:inline">{{ t('header.canvasView') }}</span>
          </button>

          <button
            type="button"
            class="inline-flex cursor-pointer items-center gap-1.5 rounded-lg px-2.5 py-1 text-xs font-medium transition"
            :style="{
              backgroundColor: store.activeView === 'cards' ? 'var(--sa-accent)' : 'transparent',
              color: store.activeView === 'cards' ? '#ffffff' : 'var(--sa-text-secondary)',
            }"
            @click="switchView('cards')"
          >
            <LayoutGrid :size="13" />
            <span class="hidden sm:inline">{{ t('header.cardView') }}</span>
          </button>
        </div>

        <!-- LAN / WAN URL Mode Switcher (Sun-Panel v1 style) -->
        <button
          type="button"
          class="inline-flex cursor-pointer items-center gap-1.5 rounded-xl border px-2.5 py-1.5 text-xs font-semibold transition hover:bg-white/10"
          style="border-color: var(--sa-border)"
          :title="t('header.switchNetworkTip')"
          @click="toggleNetworkMode"
        >
          <Wifi v-if="store.settings.network_mode === 'lan'" :size="14" class="text-emerald-400" />
          <Globe2 v-else :size="14" class="text-sky-400" />
          <span>{{ store.settings.network_mode === 'lan' ? t('header.lanMode') : t('header.wanMode') }}</span>
        </button>

        <!-- Probe All Services Now -->
        <button
          type="button"
          class="flex h-8 w-8 cursor-pointer items-center justify-center rounded-xl border transition hover:bg-white/10"
          style="border-color: var(--sa-border)"
          :title="t('header.probeAll')"
          @click="handleProbeAll"
        >
          <RefreshCw :size="14" :class="probingAll ? 'animate-spin' : ''" />
        </button>

        <!-- Add Node / Service -->
        <button
          type="button"
          class="inline-flex cursor-pointer items-center gap-1 rounded-xl px-3 py-1.5 text-xs font-semibold text-white shadow-md transition hover:opacity-95"
          style="background-color: var(--sa-accent)"
          @click="handleAddNode"
        >
          <Plus :size="15" />
          <span class="hidden sm:inline">{{ t('header.addNode') }}</span>
        </button>

        <!-- System Settings -->
        <button
          type="button"
          class="flex h-8 w-8 cursor-pointer items-center justify-center rounded-xl border transition hover:bg-white/10"
          style="border-color: var(--sa-border)"
          :title="t('header.settings')"
          @click="showSettingsModal = true"
        >
          <Settings :size="15" />
        </button>

        <!-- Logout (Only visible when Auth is enabled) -->
        <button
          v-if="store.settings.auth_enabled"
          type="button"
          class="flex h-8 w-8 cursor-pointer items-center justify-center rounded-xl border text-rose-400 transition hover:bg-rose-500/15"
          style="border-color: var(--sa-border)"
          :title="t('auth.logout')"
          @click="store.logout()"
        >
          <LogOut :size="15" />
        </button>
      </div>
    </header>

    <!-- Customizable Clock Widget -->
    <ClockWidget />

    <!-- Main View Layer -->
    <main class="relative z-10 h-full w-full">
      <TopologyCanvas
        v-if="store.activeView === 'canvas'"
        @node-contextmenu="openContextMenu"
      />
      <GroupCardView
        v-else
        @node-contextmenu="openContextMenu"
      />
    </main>

    <!-- Right-Click Context Menu -->
    <NodeContextMenu
      :visible="ctxMenu.visible"
      :x="ctxMenu.x"
      :y="ctxMenu.y"
      :node="ctxMenu.node"
      @close="ctxMenu.visible = false"
      @open-page="(n) => store.openNodeUrl(n)"
      @probe-now="handleProbeSingle"
      @edit="handleEditNode"
      @delete="handleAskDeleteNode"
    />

    <!-- Add / Edit Node Modal -->
    <NodeEditModal
      :visible="showNodeModal"
      :editing-node="editingNode"
      @close="showNodeModal = false"
      @saved="() => {}"
    />

    <!-- Secondary Delete Confirmation Modal -->
    <DeleteConfirmModal
      :visible="showDeleteModal"
      :node="deletingNode"
      @cancel="showDeleteModal = false"
      @confirm="handleConfirmDelete"
    />

    <!-- System Settings Modal -->
    <SettingsModal
      :visible="showSettingsModal"
      @close="showSettingsModal = false"
    />

    <!-- Ephemeral Demo Mode Notice Pill -->
    <div
      v-if="IS_DEMO_MODE"
      class="fixed bottom-3 left-1/2 z-30 flex -translate-x-1/2 items-center gap-2.5 rounded-full border px-3.5 py-1.5 text-[11px] shadow-lg backdrop-blur-xl"
      style="background: var(--sa-panel-bg); border-color: var(--sa-border-strong); color: var(--sa-text-secondary)"
    >
      <span class="h-2 w-2 rounded-full bg-amber-400" />
      <span>
        {{
          locale === 'en-US'
            ? 'Live Sandbox Demo · Ephemeral memory only (refresh to reset)'
            : '在线体验模式 · 访客数据不保留（刷新页面即重置）'
        }}
      </span>
      <button
        type="button"
        class="cursor-pointer font-semibold underline hover:opacity-80"
        style="color: var(--sa-accent)"
        onclick="window.location.reload()"
      >
        {{ locale === 'en-US' ? 'Reset Now' : '立即重置' }}
      </button>
    </div>
  </div>
</template>
