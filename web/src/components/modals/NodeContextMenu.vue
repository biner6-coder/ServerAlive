<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ExternalLink, Pencil, RefreshCw, Terminal, Trash2 } from 'lucide-vue-next'
import { useAppStore } from '@/stores/app'
import type { NodeItem } from '@/types/models'

const props = defineProps<{
  visible: boolean
  x: number
  y: number
  node: NodeItem | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'open-page', node: NodeItem): void
  (e: 'probe-now', node: NodeItem): void
  (e: 'edit', node: NodeItem): void
  (e: 'delete', node: NodeItem): void
}>()

const { t } = useI18n()
const store = useAppStore()

const hasUrl = computed(() => (props.node ? Boolean(store.resolveOpenUrl(props.node)) : false))

const menuStyle = computed(() => {
  const safeX = Math.min(props.x, window.innerWidth - 200)
  const safeY = Math.min(props.y, window.innerHeight - 210)
  return {
    left: `${Math.max(8, safeX)}px`,
    top: `${Math.max(8, safeY)}px`,
  }
})

function onGlobalClick() {
  if (props.visible) emit('close')
}

onMounted(() => {
  window.addEventListener('click', onGlobalClick)
})

onBeforeUnmount(() => {
  window.removeEventListener('click', onGlobalClick)
})
</script>

<template>
  <Teleport to="body">
    <div
      v-if="visible && node"
      class="fixed z-50 w-48 rounded-2xl border p-1.5 shadow-2xl backdrop-blur-xl"
      style="background: var(--sa-panel-bg); border-color: var(--sa-border-strong)"
      :style="menuStyle"
      @click.stop
    >
      <div class="truncate border-b px-2.5 py-1.5 text-xs font-semibold" style="border-color: var(--sa-border)">
        {{ node.name }}
      </div>

      <!-- 1. Open Page -->
      <button
        type="button"
        :disabled="!hasUrl"
        class="mt-1 flex w-full cursor-pointer items-center gap-2.5 rounded-xl px-2.5 py-2 text-left text-xs font-medium transition hover:bg-white/10 disabled:cursor-not-allowed disabled:opacity-35"
        @click="emit('open-page', node); emit('close')"
      >
        <ExternalLink :size="14" style="color: var(--sa-accent)" />
        <span>{{ t('node.contextMenu.openPage') }}</span>
      </button>

      <!-- Optional Quick Probe for Web Services -->
      <button
        v-if="node.probe_enabled && hasUrl"
        type="button"
        class="flex w-full cursor-pointer items-center gap-2.5 rounded-xl px-2.5 py-2 text-left text-xs font-medium transition hover:bg-white/10"
        @click="emit('probe-now', node); emit('close')"
      >
        <RefreshCw :size="14" class="text-sky-400" />
        <span>{{ t('node.contextMenu.probeNow') }}</span>
      </button>

      <!-- Agent Setup Shortcut for Host Nodes -->
      <button
        v-if="node.node_type === 'host'"
        type="button"
        class="flex w-full cursor-pointer items-center gap-2.5 rounded-xl px-2.5 py-2 text-left text-xs font-medium transition hover:bg-white/10"
        @click="emit('edit', node); emit('close')"
      >
        <Terminal :size="14" class="text-emerald-400" />
        <span>{{ t('node.contextMenu.agentGuide') }}</span>
      </button>

      <!-- 2. Edit -->
      <button
        type="button"
        class="flex w-full cursor-pointer items-center gap-2.5 rounded-xl px-2.5 py-2 text-left text-xs font-medium transition hover:bg-white/10"
        @click="emit('edit', node); emit('close')"
      >
        <Pencil :size="14" />
        <span>{{ t('node.contextMenu.edit') }}</span>
      </button>

      <div class="my-1 h-px" style="background: var(--sa-border)" />

      <!-- 3. Delete (Triggers Secondary Confirmation Modal) -->
      <button
        type="button"
        class="flex w-full cursor-pointer items-center gap-2.5 rounded-xl px-2.5 py-2 text-left text-xs font-medium text-rose-400 transition hover:bg-rose-500/15"
        @click="emit('delete', node); emit('close')"
      >
        <Trash2 :size="14" />
        <span>{{ t('node.contextMenu.delete') }}</span>
      </button>
    </div>
  </Teleport>
</template>
