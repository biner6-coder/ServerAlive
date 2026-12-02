<script setup lang="ts">
import { computed } from 'vue'
import { EdgeLabelRenderer, getSmoothStepPath, type EdgeProps } from '@vue-flow/core'
import { useAppStore } from '@/stores/app'

const props = defineProps<EdgeProps>()
const store = useAppStore()

const pathResult = computed(() =>
  getSmoothStepPath({
    sourceX: props.sourceX,
    sourceY: props.sourceY,
    sourcePosition: props.sourcePosition,
    targetX: props.targetX,
    targetY: props.targetY,
    targetPosition: props.targetPosition,
    borderRadius: 16,
  }),
)

const targetNode = computed(() => store.nodes.find((n) => n.id === props.target))
const isOffline = computed(() => targetNode.value?.status === 'offline')

const pulseStroke = computed(() => (isOffline.value ? '#ef4444' : 'var(--sa-accent)'))
</script>

<template>
  <g class="vue-flow__edge-unifi">
    <!-- Subtle Ambient Glow -->
    <path
      :d="pathResult[0]"
      fill="none"
      :stroke="isOffline ? 'rgba(239, 68, 68, 0.16)' : 'var(--sa-accent-soft)'"
      stroke-width="6"
      stroke-linecap="round"
    />

    <!-- Solid Track Line -->
    <path
      :id="id"
      :d="pathResult[0]"
      fill="none"
      stroke="var(--sa-edge-track)"
      stroke-width="2"
      stroke-linecap="round"
    />

    <!-- Animated UniFi Data Flow Line -->
    <path
      v-if="data?.animated !== false"
      :d="pathResult[0]"
      fill="none"
      :stroke="pulseStroke"
      stroke-width="2.2"
      stroke-linecap="round"
      :class="isOffline ? '' : 'unifi-edge-pulse'"
      :stroke-dasharray="isOffline ? '4 6' : undefined"
    />

    <!-- Optional Port / Link Speed Badge -->
    <EdgeLabelRenderer v-if="label">
      <div
        :style="{
          position: 'absolute',
          transform: `translate(-50%, -50%) translate(${pathResult[1]}px,${pathResult[2]}px)`,
          pointerEvents: 'all',
          background: 'var(--sa-panel-bg)',
          borderColor: 'var(--sa-border)',
          color: 'var(--sa-text-muted)',
        }"
        class="nodrag nopan rounded-full border px-2 py-0.5 text-[10px] font-medium shadow-sm backdrop-blur-md"
      >
        {{ label }}
      </div>
    </EdgeLabelRenderer>
  </g>
</template>
