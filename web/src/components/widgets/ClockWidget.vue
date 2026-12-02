<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'

const { locale } = useI18n()
const store = useAppStore()
const now = ref(new Date())
let timer: ReturnType<typeof setInterval> | null = null

onMounted(() => {
  timer = setInterval(() => {
    now.value = new Date()
  }, 1000)
})

onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
})

const clockCfg = computed(() => store.settings.clock)

const zonedParts = computed(() => {
  const tz = clockCfg.value.timezone && clockCfg.value.timezone !== 'local'
    ? clockCfg.value.timezone
    : undefined

  try {
    const timeFormatter = new Intl.DateTimeFormat(locale.value, {
      timeZone: tz,
      hour12: !clockCfg.value.use_24_hour,
      hour: '2-digit',
      minute: '2-digit',
      second: clockCfg.value.show_seconds ? '2-digit' : undefined,
    })
    const dateFormatter = new Intl.DateTimeFormat(locale.value, {
      timeZone: tz,
      month: 'short',
      day: 'numeric',
      weekday: 'short',
    })

    // Also compute h/m/s numbers for analog dial
    const numFmt = new Intl.DateTimeFormat('en-GB', {
      timeZone: tz,
      hour12: false,
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    })
    const [hh = '00', mm = '00', ss = '00'] = numFmt.format(now.value).split(':')

    return {
      timeStr: timeFormatter.format(now.value),
      dateStr: dateFormatter.format(now.value),
      hh,
      mm,
      ss,
    }
  } catch {
    return {
      timeStr: now.value.toLocaleTimeString(),
      dateStr: now.value.toLocaleDateString(),
      hh: '12',
      mm: '00',
      ss: '00',
    }
  }
})

const posClass = computed(() => {
  switch (clockCfg.value.position) {
    case 'top-left':
      return 'top-18 left-18'
    case 'top-right':
      return 'top-18 right-6'
    case 'bottom-left':
      return 'bottom-5 left-18'
    case 'bottom-right':
      return 'bottom-5 right-6'
    default:
      return 'top-17 left-1/2 -translate-x-1/2'
  }
})

const hourDeg = computed(() => ((Number(zonedParts.value.hh) % 12) + Number(zonedParts.value.mm) / 60) * 30)
const minDeg = computed(() => (Number(zonedParts.value.mm) + Number(zonedParts.value.ss) / 60) * 6)
const secDeg = computed(() => Number(zonedParts.value.ss) * 6)
</script>

<template>
  <div
    v-if="clockCfg.enabled"
    class="pointer-events-none fixed z-20 select-none transition-all duration-300"
    :class="posClass"
  >
    <!-- Style 1: Frosted Glass Capsule -->
    <div
      v-if="clockCfg.style === 'capsule'"
      class="flex items-center gap-3 rounded-2xl border px-4 py-2 shadow-lg backdrop-blur-xl"
      style="background: var(--sa-panel-bg); border-color: var(--sa-border-strong)"
    >
      <span class="font-mono text-lg font-bold tracking-wider" style="color: var(--sa-accent)">
        {{ zonedParts.timeStr }}
      </span>
      <span
        v-if="clockCfg.show_date"
        class="border-l pl-3 text-xs font-medium"
        style="border-color: var(--sa-border); color: var(--sa-text-secondary)"
      >
        {{ zonedParts.dateStr }}
      </span>
    </div>

    <!-- Style 2: Modern Minimal Large Digital -->
    <div v-else-if="clockCfg.style === 'minimal'" class="text-center drop-shadow-md">
      <div class="font-mono text-3xl font-extrabold tracking-tight">
        {{ zonedParts.timeStr }}
      </div>
      <div v-if="clockCfg.show_date" class="mt-0.5 text-xs font-medium" style="color: var(--sa-text-secondary)">
        {{ zonedParts.dateStr }}
      </div>
    </div>

    <!-- Style 3: Retro Flip Cards -->
    <div v-else-if="clockCfg.style === 'flip'" class="flex flex-col items-center gap-1">
      <div class="flex items-center gap-1.5 font-mono text-xl font-bold">
        <span
          class="rounded-xl border px-2.5 py-1.5 shadow-md backdrop-blur-xl"
          style="background: var(--sa-panel-bg); border-color: var(--sa-border-strong)"
        >
          {{ zonedParts.hh }}
        </span>
        <span style="color: var(--sa-accent)">:</span>
        <span
          class="rounded-xl border px-2.5 py-1.5 shadow-md backdrop-blur-xl"
          style="background: var(--sa-panel-bg); border-color: var(--sa-border-strong)"
        >
          {{ zonedParts.mm }}
        </span>
        <template v-if="clockCfg.show_seconds">
          <span style="color: var(--sa-accent)">:</span>
          <span
            class="rounded-xl border px-2.5 py-1.5 text-base shadow-md backdrop-blur-xl"
            style="background: var(--sa-panel-bg); border-color: var(--sa-border-strong); color: var(--sa-accent)"
          >
            {{ zonedParts.ss }}
          </span>
        </template>
      </div>
      <span v-if="clockCfg.show_date" class="text-[11px]" style="color: var(--sa-text-secondary)">
        {{ zonedParts.dateStr }}
      </span>
    </div>

    <!-- Style 4: Precision Analog Dial + Digital Subtitle -->
    <div
      v-else
      class="flex items-center gap-3 rounded-2xl border p-2.5 shadow-lg backdrop-blur-xl"
      style="background: var(--sa-panel-bg); border-color: var(--sa-border-strong)"
    >
      <svg viewBox="0 0 48 48" class="h-11 w-11">
        <circle cx="24" cy="24" r="21" fill="none" stroke="var(--sa-border-strong)" stroke-width="2" />
        <line
          x1="24"
          y1="24"
          x2="24"
          y2="13"
          stroke="currentColor"
          stroke-width="2.4"
          stroke-linecap="round"
          :transform="`rotate(${hourDeg} 24 24)`"
        />
        <line
          x1="24"
          y1="24"
          x2="24"
          y2="8"
          stroke="currentColor"
          stroke-width="1.8"
          stroke-linecap="round"
          :transform="`rotate(${minDeg} 24 24)`"
        />
        <line
          v-if="clockCfg.show_seconds"
          x1="24"
          y1="24"
          x2="24"
          y2="7"
          stroke="var(--sa-accent)"
          stroke-width="1.2"
          stroke-linecap="round"
          :transform="`rotate(${secDeg} 24 24)`"
        />
        <circle cx="24" cy="24" r="2.2" fill="var(--sa-accent)" />
      </svg>
      <div class="pr-1.5">
        <div class="font-mono text-sm font-bold">{{ zonedParts.timeStr }}</div>
        <div v-if="clockCfg.show_date" class="text-[11px]" style="color: var(--sa-text-secondary)">
          {{ zonedParts.dateStr }}
        </div>
      </div>
    </div>
  </div>
</template>
