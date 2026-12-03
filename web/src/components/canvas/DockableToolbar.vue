<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  GripHorizontal,
  Lock,
  Maximize2,
  PanelLeftClose,
  PanelRightClose,
  Redo2,
  RotateCcw,
  Undo2,
  Unlock,
  ZoomIn,
  ZoomOut,
} from 'lucide-vue-next'
import { useAppStore } from '@/stores/app'
import { IS_DEMO_MODE } from '@/utils/format'
import type { ToolbarDock } from '@/types/models'

const emit = defineEmits<{
  (e: 'zoom-in'): void
  (e: 'zoom-out'): void
  (e: 'reset-zoom'): void
  (e: 'fit-view'): void
  (e: 'undo'): void
  (e: 'redo'): void
  (e: 'toggle-lock'): void
}>()

const { t } = useI18n()
const store = useAppStore()

const dragging = ref(false)
const snapPreview = ref<'left' | 'right' | null>(null)
const floatPos = ref({
  x: Number(localStorage.getItem('sa_toolbar_x') || 24),
  y: Number(localStorage.getItem('sa_toolbar_y') || 140),
})

let offsetX = 0
let offsetY = 0

const dockMode = computed<ToolbarDock>(() => store.settings.toolbar_dock || 'left')
const isLocked = computed(() => store.settings.canvas_locked)

const containerStyle = computed(() => {
  if (dragging.value || dockMode.value === 'floating') {
    return {
      left: `${floatPos.value.x}px`,
      top: `${floatPos.value.y}px`,
    }
  }
  if (dockMode.value === 'right') {
    return {
      right: '16px',
      top: '50%',
      transform: 'translateY(-50%)',
    }
  }
  // Default docked left
  return {
    left: '16px',
    top: '50%',
    transform: 'translateY(-50%)',
  }
})

function startDrag(ev: PointerEvent) {
  const el = (ev.currentTarget as HTMLElement).parentElement
  if (!el) return
  const rect = el.getBoundingClientRect()
  floatPos.value = { x: rect.left, y: rect.top }
  offsetX = ev.clientX - rect.left
  offsetY = ev.clientY - rect.top
  dragging.value = true

  window.addEventListener('pointermove', onPointerMove)
  window.addEventListener('pointerup', onPointerUp)
}

function onPointerMove(ev: PointerEvent) {
  if (!dragging.value) return
  const nextX = Math.max(8, Math.min(window.innerWidth - 64, ev.clientX - offsetX))
  const nextY = Math.max(68, Math.min(window.innerHeight - 320, ev.clientY - offsetY))
  floatPos.value = { x: nextX, y: nextY }

  if (ev.clientX <= 72) {
    snapPreview.value = 'left'
  } else if (ev.clientX >= window.innerWidth - 72) {
    snapPreview.value = 'right'
  } else {
    snapPreview.value = null
  }
}

async function onPointerUp() {
  if (!dragging.value) return
  dragging.value = false
  window.removeEventListener('pointermove', onPointerMove)
  window.removeEventListener('pointerup', onPointerUp)

  let nextDock: ToolbarDock = 'floating'
  if (snapPreview.value === 'left') {
    nextDock = 'left'
  } else if (snapPreview.value === 'right') {
    nextDock = 'right'
  } else if (!IS_DEMO_MODE) {
    localStorage.setItem('sa_toolbar_x', String(Math.round(floatPos.value.x)))
    localStorage.setItem('sa_toolbar_y', String(Math.round(floatPos.value.y)))
  }
  snapPreview.value = null

  if (nextDock !== store.settings.toolbar_dock) {
    await store.saveSettings({ toolbar_dock: nextDock })
  }
}

async function setDock(target: 'left' | 'right') {
  await store.saveSettings({ toolbar_dock: target })
}

onBeforeUnmount(() => {
  window.removeEventListener('pointermove', onPointerMove)
  window.removeEventListener('pointerup', onPointerUp)
})
</script>

<template>
  <!-- Edge Snap Drop-Zone Indicator while Dragging -->
  <div
    v-if="dragging && snapPreview === 'left'"
    class="pointer-events-none fixed top-20 bottom-6 left-2 z-30 w-14 rounded-2xl border-2 border-dashed transition-all"
    style="border-color: var(--sa-accent); background: var(--sa-accent-soft)"
  />
  <div
    v-if="dragging && snapPreview === 'right'"
    class="pointer-events-none fixed top-20 right-2 bottom-6 z-30 w-14 rounded-2xl border-2 border-dashed transition-all"
    style="border-color: var(--sa-accent); background: var(--sa-accent-soft)"
  />

  <!-- Floating / Dockable Toolbar -->
  <aside
    class="fixed z-30 flex flex-col items-center gap-1 rounded-2xl border p-1.5 shadow-2xl backdrop-blur-xl select-none"
    style="background: var(--sa-panel-bg); border-color: var(--sa-border-strong)"
    :style="containerStyle"
  >
    <!-- Drag Handle -->
    <div
      class="flex w-full cursor-grab items-center justify-center rounded-lg py-1 opacity-60 transition hover:bg-white/10 hover:opacity-100 active:cursor-grabbing"
      :title="t('toolbar.dragTip')"
      @pointerdown.prevent="startDrag"
    >
      <GripHorizontal :size="15" />
    </div>

    <!-- Zoom In -->
    <button
      type="button"
      class="flex h-9 w-9 cursor-pointer items-center justify-center rounded-xl transition hover:bg-white/10"
      :title="t('toolbar.zoomIn')"
      @click="emit('zoom-in')"
    >
      <ZoomIn :size="17" />
    </button>

    <!-- Zoom Out -->
    <button
      type="button"
      class="flex h-9 w-9 cursor-pointer items-center justify-center rounded-xl transition hover:bg-white/10"
      :title="t('toolbar.zoomOut')"
      @click="emit('zoom-out')"
    >
      <ZoomOut :size="17" />
    </button>

    <!-- Reset Zoom (100%) -->
    <button
      type="button"
      class="flex h-9 w-9 cursor-pointer items-center justify-center rounded-xl transition hover:bg-white/10"
      :title="t('toolbar.resetZoom')"
      @click="emit('reset-zoom')"
    >
      <RotateCcw :size="16" />
    </button>

    <!-- Fit View (Overview All) -->
    <button
      type="button"
      class="flex h-9 w-9 cursor-pointer items-center justify-center rounded-xl transition hover:bg-white/10"
      :title="t('toolbar.fitView')"
      @click="emit('fit-view')"
    >
      <Maximize2 :size="16" />
    </button>

    <div class="my-0.5 h-px w-6" style="background: var(--sa-border)" />

    <!-- Undo -->
    <button
      type="button"
      :disabled="!store.canUndo"
      class="flex h-9 w-9 cursor-pointer items-center justify-center rounded-xl transition hover:bg-white/10 disabled:cursor-not-allowed disabled:opacity-30"
      :title="t('toolbar.undo')"
      @click="emit('undo')"
    >
      <Undo2 :size="16" />
    </button>

    <!-- Redo -->
    <button
      type="button"
      :disabled="!store.canRedo"
      class="flex h-9 w-9 cursor-pointer items-center justify-center rounded-xl transition hover:bg-white/10 disabled:cursor-not-allowed disabled:opacity-30"
      :title="t('toolbar.redo')"
      @click="emit('redo')"
    >
      <Redo2 :size="16" />
    </button>

    <div class="my-0.5 h-px w-6" style="background: var(--sa-border)" />

    <!-- Lock / Unlock Canvas -->
    <button
      type="button"
      class="flex h-9 w-9 cursor-pointer items-center justify-center rounded-xl transition"
      :style="{
        backgroundColor: isLocked ? 'var(--sa-accent-soft)' : 'transparent',
        color: isLocked ? 'var(--sa-accent)' : 'var(--sa-text-primary)',
      }"
      :title="isLocked ? t('toolbar.unlockCanvas') : t('toolbar.lockCanvas')"
      @click="emit('toggle-lock')"
    >
      <Lock v-if="isLocked" :size="16" />
      <Unlock v-else :size="16" />
    </button>

    <!-- Quick Left / Right Dock Switcher -->
    <button
      v-if="dockMode !== 'left'"
      type="button"
      class="flex h-8 w-9 cursor-pointer items-center justify-center rounded-xl opacity-65 transition hover:bg-white/10 hover:opacity-100"
      :title="t('toolbar.dockLeft')"
      @click="setDock('left')"
    >
      <PanelLeftClose :size="14" />
    </button>
    <button
      v-if="dockMode !== 'right'"
      type="button"
      class="flex h-8 w-9 cursor-pointer items-center justify-center rounded-xl opacity-65 transition hover:bg-white/10 hover:opacity-100"
      :title="t('toolbar.dockRight')"
      @click="setDock('right')"
    >
      <PanelRightClose :size="14" />
    </button>
  </aside>
</template>
