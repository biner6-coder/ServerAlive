<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, watch } from 'vue'
import { VueFlow, useVueFlow, type Connection, type Edge, type Node } from '@vue-flow/core'
import { Background } from '@vue-flow/background'
import TopologyNode from './TopologyNode.vue'
import UniFiEdge from './UniFiEdge.vue'
import DockableToolbar from './DockableToolbar.vue'
import { api } from '@/api/client'
import { useAppStore } from '@/stores/app'
import type { NodeItem } from '@/types/models'

const emit = defineEmits<{
  (e: 'node-contextmenu', ev: MouseEvent, node: NodeItem): void
}>()

const store = useAppStore()
const { zoomIn, zoomOut, setViewport, fitView, getViewport } = useVueFlow('sa-topology-flow')

const filteredStoreNodes = computed(() => {
  if (store.selectedGroupId === 'all') {
    return store.nodes
  }
  return store.nodes.filter((n) => n.group_id === store.selectedGroupId)
})

const flowNodes = computed<Node[]>(() =>
  filteredStoreNodes.value.map((n) => ({
    id: n.id,
    type: 'saNode',
    position: { x: n.pos_x, y: n.pos_y },
    draggable: !store.settings.canvas_locked,
    connectable: !store.settings.canvas_locked,
    zIndex: n.node_type === 'group_frame' ? -1 : 10,
    data: { node: n },
  })),
)

const visibleNodeIds = computed(() => new Set(filteredStoreNodes.value.map((n) => n.id)))

const flowEdges = computed<Edge[]>(() =>
  store.edges
    .filter((e) => visibleNodeIds.value.has(e.source_id) && visibleNodeIds.value.has(e.target_id))
    .map((e) => ({
      id: e.id,
      source: e.source_id,
      target: e.target_id,
      sourceHandle: e.source_handle || 'right',
      targetHandle: e.target_handle || 'left',
      type: 'unifi',
      label: e.label || '',
      data: { animated: e.animated },
    })),
)

function handleNodeDragStart() {
  if (store.settings.canvas_locked) return
  store.recordHistoryBeforeChange()
}

function handleNodeDragStop(evt: { node: Node }) {
  if (store.settings.canvas_locked) return
  const target = store.nodes.find((n) => n.id === evt.node.id)
  if (target) {
    target.pos_x = Math.round(evt.node.position.x)
    target.pos_y = Math.round(evt.node.position.y)
    store.scheduleCanvasSync()
  }
}

async function handleConnect(conn: Connection) {
  if (store.settings.canvas_locked) return
  if (!conn.source || !conn.target || conn.source === conn.target) return

  const exists = store.edges.some(
    (e) => e.source_id === conn.source && e.target_id === conn.target,
  )
  if (exists) return

  store.recordHistoryBeforeChange()
  try {
    const created = await api.createEdge({
      source_id: conn.source,
      target_id: conn.target,
      source_handle: conn.sourceHandle || 'right',
      target_handle: conn.targetHandle || 'left',
      edge_type: 'unifi',
      animated: true,
      label: '',
    })
    store.edges.push(created)
  } catch (err) {
    console.error('Create edge failed:', err)
  }
}

async function handleEdgeDoubleClick(evt: { edge: Edge }) {
  if (store.settings.canvas_locked) return
  store.recordHistoryBeforeChange()
  const edgeId = evt.edge.id
  store.edges = store.edges.filter((e) => e.id !== edgeId)
  await api.deleteEdge(edgeId).catch(() => {})
}

function handleResetZoom() {
  const vp = getViewport()
  setViewport({ x: vp.x, y: vp.y, zoom: 1 }, { duration: 250 })
}

function handleFitView() {
  fitView({ padding: 0.22, duration: 300 })
}

async function handleToggleLock() {
  await store.saveSettings({ canvas_locked: !store.settings.canvas_locked })
}

function onKeyDown(ev: KeyboardEvent) {
  const tag = (ev.target as HTMLElement)?.tagName
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return

  if ((ev.ctrlKey || ev.metaKey) && ev.key.toLowerCase() === 'z') {
    ev.preventDefault()
    if (ev.shiftKey) {
      store.redoCanvas()
    } else {
      store.undoCanvas()
    }
  } else if ((ev.ctrlKey || ev.metaKey) && ev.key.toLowerCase() === 'y') {
    ev.preventDefault()
    store.redoCanvas()
  }
}

watch(
  () => store.selectedGroupId,
  () => {
    setTimeout(() => fitView({ padding: 0.22, duration: 250 }), 60)
  },
)

onMounted(() => {
  window.addEventListener('keydown', onKeyDown)
  setTimeout(() => fitView({ padding: 0.2, duration: 300 }), 120)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeyDown)
})
</script>

<template>
  <div class="relative h-full w-full">
    <VueFlow
      id="sa-topology-flow"
      :nodes="flowNodes"
      :edges="flowEdges"
      :nodes-draggable="!store.settings.canvas_locked"
      :nodes-connectable="!store.settings.canvas_locked"
      :min-zoom="0.2"
      :max-zoom="2.5"
      :default-viewport="{ x: 40, y: 60, zoom: 0.95 }"
      class="h-full w-full"
      @node-drag-start="handleNodeDragStart"
      @node-drag-stop="handleNodeDragStop"
      @connect="handleConnect"
      @edge-double-click="handleEdgeDoubleClick"
    >
      <!-- Subtle Obsidian / draw.io Dot Matrix Grid -->
      <Background :gap="24" :size="1.3" pattern-color="rgba(148, 163, 184, 0.24)" />

      <template #node-saNode="{ data }">
        <TopologyNode
          :node="data.node"
          @contextmenu="(ev, node) => emit('node-contextmenu', ev, node)"
        />
      </template>

      <template #edge-unifi="edgeProps">
        <UniFiEdge v-bind="edgeProps" />
      </template>
    </VueFlow>

    <!-- Draggable & Left/Right Dockable Canvas Toolbar -->
    <DockableToolbar
      @zoom-in="zoomIn({ duration: 180 })"
      @zoom-out="zoomOut({ duration: 180 })"
      @reset-zoom="handleResetZoom"
      @fit-view="handleFitView"
      @undo="store.undoCanvas()"
      @redo="store.redoCanvas()"
      @toggle-lock="handleToggleLock"
    />
  </div>
</template>
