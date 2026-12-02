<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { AlertTriangle } from 'lucide-vue-next'
import type { NodeItem } from '@/types/models'

defineProps<{
  visible: boolean
  node: NodeItem | null
}>()

const emit = defineEmits<{
  (e: 'cancel'): void
  (e: 'confirm'): void
}>()

const { t } = useI18n()
</script>

<template>
  <Teleport to="body">
    <div
      v-if="visible && node"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/55 p-4 backdrop-blur-sm"
      @click.self="emit('cancel')"
    >
      <div
        class="w-full max-w-md rounded-3xl border p-6 shadow-2xl backdrop-blur-xl"
        style="background: var(--sa-panel-solid); border-color: var(--sa-border-strong)"
      >
        <div class="mb-3 flex items-center gap-3">
          <div class="flex h-10 w-10 items-center justify-center rounded-2xl bg-rose-500/15 text-rose-400">
            <AlertTriangle :size="20" />
          </div>
          <h3 class="text-base font-bold">{{ t('node.deleteConfirmTitle') }}</h3>
        </div>

        <p class="mb-6 text-sm leading-relaxed" style="color: var(--sa-text-secondary)">
          {{ t('node.deleteConfirmText', { name: node.name }) }}
        </p>

        <div class="flex justify-end gap-2.5">
          <button
            type="button"
            class="cursor-pointer rounded-xl border px-4 py-2 text-xs font-medium transition hover:bg-white/5"
            style="border-color: var(--sa-border); color: var(--sa-text-secondary)"
            @click="emit('cancel')"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            class="cursor-pointer rounded-xl bg-rose-500 px-4 py-2 text-xs font-semibold text-white shadow-lg transition hover:bg-rose-600"
            @click="emit('confirm')"
          >
            {{ t('common.delete') }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
