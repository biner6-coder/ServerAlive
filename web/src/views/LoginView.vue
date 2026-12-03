<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Lock, Play, Sparkles } from 'lucide-vue-next'
import { api, setStoredToken } from '@/api/client'
import { triggerDemoOnboardingMode } from '@/api/demoMock'
import { useAppStore } from '@/stores/app'
import BackgroundLayer from '@/components/common/BackgroundLayer.vue'
import { assetUrl, IS_DEMO_MODE } from '@/utils/format'

const { t, locale } = useI18n()
const store = useAppStore()

const username = ref(IS_DEMO_MODE ? 'demo' : '')
const password = ref(IS_DEMO_MODE ? 'demo1234' : '')
const errorMsg = ref('')
const loading = ref(false)

async function handleLogin() {
  errorMsg.value = ''
  loading.value = true
  try {
    const res = await api.login(username.value.trim(), password.value)
    setStoredToken(res.token)
    await store.loadBootstrap()
  } catch {
    errorMsg.value = t('auth.loginFailed')
  } finally {
    loading.value = false
  }
}

async function handleQuickDemoLogin() {
  username.value = 'demo'
  password.value = 'demo1234'
  await handleLogin()
}

async function handleTryOnboarding() {
  triggerDemoOnboardingMode()
  await store.loadBootstrap()
}
</script>

<template>
  <div class="relative flex min-h-screen w-screen items-center justify-center p-4">
    <BackgroundLayer
      :bg-type="store.publicMeta.bg_type"
      :bg-value="store.publicMeta.bg_value"
      :bg-blur="store.publicMeta.bg_blur || 10"
      :bg-overlay="store.publicMeta.bg_overlay || 50"
    />

    <form
      class="relative z-10 w-full max-w-md rounded-3xl border p-8 shadow-2xl backdrop-blur-xl"
      style="background: var(--sa-panel-bg); border-color: var(--sa-border-strong)"
      @submit.prevent="handleLogin"
    >
      <div class="mb-5 flex flex-col items-center text-center">
        <img
          :src="assetUrl('/builtin-assets/logo.png')"
          alt="Logo"
          class="mb-3 h-14 w-14 rounded-2xl bg-white/90 p-1.5 shadow-md"
        />
        <div class="flex items-center gap-2">
          <h1 class="text-xl font-bold">{{ store.publicMeta.app_name || 'ServerAlive' }}</h1>
          <span
            v-if="IS_DEMO_MODE"
            class="rounded-full bg-amber-500/20 px-2.5 py-0.5 text-[11px] font-bold text-amber-400"
          >
            DEMO
          </span>
        </div>
        <p class="mt-1 flex items-center gap-1 text-xs" style="color: var(--sa-text-secondary)">
          <Lock :size="12" />
          {{ t('auth.loginSubtitle') }}
        </p>
      </div>

      <!-- Interactive GitHub Pages Demo Guide Card -->
      <div
        v-if="IS_DEMO_MODE"
        class="mb-5 space-y-2.5 rounded-2xl border p-3.5 text-xs"
        style="border-color: var(--sa-accent); background: var(--sa-accent-soft)"
      >
        <div class="flex items-center justify-between font-semibold" style="color: var(--sa-accent)">
          <span>
            {{ locale === 'en-US' ? 'Live Sandbox Demo Credentials' : '在线沙盒体验演示账号' }}
          </span>
          <span class="font-mono text-[11px]">demo / demo1234</span>
        </div>
        <p class="leading-relaxed" style="color: var(--sa-text-secondary)">
          {{
            locale === 'en-US'
              ? 'All edits and uploads run purely in browser memory and are wiped upon page refresh. No visitor data is retained.'
              : '访客体验说明：所有节点排布、设置修改与图片预览仅在当前页面内存中运行，关闭或刷新页面即自动还原，不保留任何访客数据。'
          }}
        </p>
        <div class="grid grid-cols-1 gap-2 pt-1 sm:grid-cols-2">
          <button
            type="button"
            class="inline-flex cursor-pointer items-center justify-center gap-1.5 rounded-xl px-3 py-2 text-xs font-semibold text-white shadow transition hover:opacity-95"
            style="background-color: var(--sa-accent)"
            @click="handleQuickDemoLogin"
          >
            <Play :size="13" />
            {{ locale === 'en-US' ? 'One-Click Demo Login' : '一键体验进入面板' }}
          </button>
          <button
            type="button"
            class="inline-flex cursor-pointer items-center justify-center gap-1.5 rounded-xl border px-3 py-2 text-xs font-medium transition hover:bg-white/10"
            style="border-color: var(--sa-border-strong); color: var(--sa-text-primary)"
            @click="handleTryOnboarding"
          >
            <Sparkles :size="13" />
            {{ locale === 'en-US' ? 'Try Setup Wizard' : '体验首次安装向导' }}
          </button>
        </div>
      </div>

      <div class="space-y-4">
        <div>
          <label class="mb-1.5 block text-xs font-medium" style="color: var(--sa-text-secondary)">
            {{ t('auth.username') }}
          </label>
          <input
            v-model="username"
            type="text"
            required
            autofocus
            autocomplete="username"
            class="w-full rounded-xl border bg-black/15 px-3.5 py-2.5 text-sm outline-none"
            style="border-color: var(--sa-border); color: var(--sa-text-primary)"
          />
        </div>

        <div>
          <label class="mb-1.5 block text-xs font-medium" style="color: var(--sa-text-secondary)">
            {{ t('auth.password') }}
          </label>
          <input
            v-model="password"
            type="password"
            required
            autocomplete="current-password"
            class="w-full rounded-xl border bg-black/15 px-3.5 py-2.5 text-sm outline-none"
            style="border-color: var(--sa-border); color: var(--sa-text-primary)"
          />
        </div>

        <div
          v-if="errorMsg"
          class="rounded-xl border border-rose-500/40 bg-rose-500/15 px-3 py-2 text-xs text-rose-300"
        >
          {{ errorMsg }}
        </div>

        <button
          type="submit"
          :disabled="loading"
          class="w-full cursor-pointer rounded-xl py-2.5 text-sm font-semibold text-white shadow-lg transition hover:opacity-95 disabled:opacity-50"
          style="background-color: var(--sa-accent)"
        >
          {{ t('auth.loginBtn') }}
        </button>
      </div>
    </form>
  </div>
</template>
