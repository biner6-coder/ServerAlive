<script setup lang="ts">
import { onMounted } from 'vue'
import { useAppStore } from '@/stores/app'
import { assetUrl } from '@/utils/format'
import OnboardingView from '@/views/OnboardingView.vue'
import LoginView from '@/views/LoginView.vue'
import HomeView from '@/views/HomeView.vue'

const store = useAppStore()

onMounted(() => {
  store.loadBootstrap()
})
</script>

<template>
  <div v-if="!store.ready" class="flex h-screen w-screen items-center justify-center bg-slate-950 text-slate-300">
    <div class="flex flex-col items-center gap-3">
      <img :src="assetUrl('/builtin-assets/logo.png')" alt="ServerAlive" class="h-12 w-12 animate-pulse rounded-2xl bg-white/90 p-1" />
      <span class="text-xs tracking-widest opacity-70">SERVERALIVE</span>
    </div>
  </div>

  <!-- 1. First-Time Setup Wizard -->
  <OnboardingView v-else-if="!store.initialized" />

  <!-- 2. Private Mode Login Gate -->
  <LoginView v-else-if="!store.authenticated" />

  <!-- 3. Main Topology Whiteboard & Group Cards Dashboard -->
  <HomeView v-else />
</template>
