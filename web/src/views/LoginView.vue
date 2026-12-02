<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Lock } from 'lucide-vue-next'
import { api, setStoredToken } from '@/api/client'
import { useAppStore } from '@/stores/app'
import BackgroundLayer from '@/components/common/BackgroundLayer.vue'

const { t } = useI18n()
const store = useAppStore()

const username = ref('')
const password = ref('')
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
      class="relative z-10 w-full max-w-sm rounded-3xl border p-8 shadow-2xl backdrop-blur-xl"
      style="background: var(--sa-panel-bg); border-color: var(--sa-border-strong)"
      @submit.prevent="handleLogin"
    >
      <div class="mb-6 flex flex-col items-center text-center">
        <img
          src="/builtin-assets/logo.png"
          alt="Logo"
          class="mb-3 h-14 w-14 rounded-2xl bg-white/90 p-1.5 shadow-md"
        />
        <h1 class="text-xl font-bold">{{ store.publicMeta.app_name || 'ServerAlive' }}</h1>
        <p class="mt-1 flex items-center gap-1 text-xs" style="color: var(--sa-text-secondary)">
          <Lock :size="12" />
          {{ t('auth.loginSubtitle') }}
        </p>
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
