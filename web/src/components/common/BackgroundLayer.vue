<script setup lang="ts">
import { computed } from 'vue'
import { assetUrl } from '@/utils/format'

const props = defineProps<{
  bgType: 'image' | 'solid'
  bgValue: string
  bgBlur: number
  bgOverlay: number
}>()

const bgStyle = computed(() => {
  if (props.bgType === 'solid') {
    return {
      backgroundColor: props.bgValue || 'var(--sa-bg-base)',
    }
  }
  const resolved = assetUrl(props.bgValue || '/builtin-assets/Background.jpg')
  return {
    backgroundImage: `url("${resolved}")`,
    backgroundSize: 'cover',
    backgroundPosition: 'center',
    filter: props.bgBlur > 0 ? `blur(${props.bgBlur}px)` : 'none',
    transform: props.bgBlur > 0 ? 'scale(1.06)' : 'none',
  }
})

const overlayOpacity = computed(() => Math.min(Math.max(props.bgOverlay || 0, 0), 90) / 100)
</script>

<template>
  <div class="pointer-events-none fixed inset-0 z-0 overflow-hidden">
    <div class="absolute inset-0 transition-all duration-300" :style="bgStyle" />
    <div
      v-if="bgType === 'image'"
      class="absolute inset-0 bg-slate-950 transition-opacity duration-300"
      :style="{ opacity: overlayOpacity }"
    />
  </div>
</template>
