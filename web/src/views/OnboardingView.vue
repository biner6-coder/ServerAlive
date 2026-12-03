<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Globe, ShieldCheck, Sparkles } from 'lucide-vue-next'
import { api, setStoredToken } from '@/api/client'
import { setAppLocale } from '@/i18n'
import { useAppStore } from '@/stores/app'
import { assetUrl } from '@/utils/format'
import BackgroundLayer from '@/components/common/BackgroundLayer.vue'
import type { SupportedLocale } from '@/types/models'

const { t } = useI18n()
const store = useAppStore()

const selectedLang = ref<SupportedLocale>(store.publicMeta.language || 'zh-CN')
const appName = ref(store.publicMeta.app_name || 'ServerAlive')
const username = ref('admin')
const password = ref('')
const confirmPassword = ref('')
const errorMsg = ref('')
const submitting = ref(false)

function changeLang(lang: SupportedLocale) {
  selectedLang.value = lang
  setAppLocale(lang)
}

async function handleComplete(skipAuth: boolean) {
  errorMsg.value = ''

  if (!skipAuth) {
    if (!username.value.trim()) {
      errorMsg.value = t('onboarding.usernameRequired')
      return
    }
    if (password.value.length < 4) {
      errorMsg.value = t('onboarding.passwordPlaceholder')
      return
    }
    if (password.value !== confirmPassword.value) {
      errorMsg.value = t('onboarding.passwordMismatch')
      return
    }
  }

  submitting.value = true
  try {
    const res = await api.completeOnboarding({
      app_name: appName.value.trim() || 'ServerAlive',
      language: selectedLang.value,
      skip_auth: skipAuth,
      username: username.value.trim(),
      password: password.value,
      confirm_password: confirmPassword.value,
    })
    if (res.token) {
      setStoredToken(res.token)
    }
    await store.loadBootstrap()
  } catch (err: any) {
    errorMsg.value = err.message || 'Setup failed'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="relative flex min-h-screen w-screen items-center justify-center p-4">
    <BackgroundLayer
      :bg-type="store.publicMeta.bg_type"
      :bg-value="store.publicMeta.bg_value"
      :bg-blur="12"
      :bg-overlay="55"
    />

    <div
      class="relative z-10 w-full max-w-lg rounded-3xl border p-7 shadow-2xl backdrop-blur-xl transition-all sm:p-9"
      style="background: var(--sa-panel-bg); border-color: var(--sa-border-strong)"
    >
      <!-- Brand Header -->
      <div class="mb-6 flex items-center gap-4">
        <img
          :src="assetUrl('/builtin-assets/logo.png')"
          alt="ServerAlive"
          class="h-14 w-14 rounded-2xl bg-white/90 p-1.5 shadow-md"
        />
        <div>
          <h1 class="text-2xl font-bold tracking-tight">{{ t('onboarding.welcome') }}</h1>
          <p class="mt-0.5 text-xs leading-relaxed" style="color: var(--sa-text-secondary)">
            {{ t('onboarding.subtitle') }}
          </p>
        </div>
      </div>

      <!-- Language Selector -->
      <div class="mb-5">
        <label class="mb-2 flex items-center gap-1.5 text-xs font-semibold uppercase tracking-wider" style="color: var(--sa-text-secondary)">
          <Globe :size="14" />
          {{ t('onboarding.stepLang') }}
        </label>
        <div class="grid grid-cols-3 gap-2">
          <button
            v-for="item in [
              { code: 'zh-CN', label: '简体中文' },
              { code: 'zh-TW', label: '繁體中文' },
              { code: 'en-US', label: 'English' },
            ]"
            :key="item.code"
            type="button"
            class="cursor-pointer rounded-xl border px-3 py-2 text-sm font-medium transition-all"
            :style="{
              borderColor: selectedLang === item.code ? 'var(--sa-accent)' : 'var(--sa-border)',
              backgroundColor: selectedLang === item.code ? 'var(--sa-accent-soft)' : 'transparent',
              color: selectedLang === item.code ? 'var(--sa-accent)' : 'var(--sa-text-primary)',
            }"
            @click="changeLang(item.code as SupportedLocale)"
          >
            {{ item.label }}
          </button>
        </div>
      </div>

      <!-- Custom App Name -->
      <div class="mb-5">
        <label class="mb-1.5 flex items-center gap-1.5 text-xs font-semibold" style="color: var(--sa-text-secondary)">
          <Sparkles :size="14" />
          {{ t('onboarding.appName') }}
        </label>
        <input
          v-model="appName"
          type="text"
          :placeholder="t('onboarding.appNamePlaceholder')"
          class="w-full rounded-xl border bg-black/15 px-3.5 py-2.5 text-sm outline-none transition focus:ring-2"
          style="border-color: var(--sa-border); color: var(--sa-text-primary)"
        />
      </div>

      <!-- Optional Credentials Section -->
      <div
        class="mb-5 rounded-2xl border p-4"
        style="border-color: var(--sa-border); background: rgba(15, 23, 42, 0.2)"
      >
        <div class="mb-1 flex items-center gap-1.5 text-sm font-semibold">
          <ShieldCheck :size="16" style="color: var(--sa-accent)" />
          {{ t('onboarding.authTitle') }}
        </div>
        <p class="mb-3.5 text-xs leading-relaxed" style="color: var(--sa-text-muted)">
          {{ t('onboarding.authHint') }}
        </p>

        <div class="space-y-3">
          <div>
            <label class="mb-1 block text-xs font-medium" style="color: var(--sa-text-secondary)">
              {{ t('onboarding.username') }}
            </label>
            <input
              v-model="username"
              type="text"
              autocomplete="username"
              :placeholder="t('onboarding.usernamePlaceholder')"
              class="w-full rounded-xl border bg-black/15 px-3.5 py-2 text-sm outline-none"
              style="border-color: var(--sa-border); color: var(--sa-text-primary)"
            />
          </div>

          <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div>
              <label class="mb-1 block text-xs font-medium" style="color: var(--sa-text-secondary)">
                {{ t('onboarding.password') }}
              </label>
              <input
                v-model="password"
                type="password"
                autocomplete="new-password"
                :placeholder="t('onboarding.passwordPlaceholder')"
                class="w-full rounded-xl border bg-black/15 px-3.5 py-2 text-sm outline-none"
                style="border-color: var(--sa-border); color: var(--sa-text-primary)"
              />
            </div>

            <div>
              <label class="mb-1 block text-xs font-medium" style="color: var(--sa-text-secondary)">
                {{ t('onboarding.confirmPassword') }}
              </label>
              <input
                v-model="confirmPassword"
                type="password"
                autocomplete="new-password"
                :placeholder="t('onboarding.confirmPasswordPlaceholder')"
                class="w-full rounded-xl border bg-black/15 px-3.5 py-2 text-sm outline-none"
                style="border-color: var(--sa-border); color: var(--sa-text-primary)"
                @keyup.enter="handleComplete(false)"
              />
            </div>
          </div>
        </div>
      </div>

      <div
        v-if="errorMsg"
        class="mb-4 rounded-xl border border-rose-500/40 bg-rose-500/15 px-3.5 py-2 text-xs text-rose-300"
      >
        {{ errorMsg }}
      </div>

      <div class="flex flex-col gap-2.5">
        <button
          type="button"
          :disabled="submitting"
          class="w-full cursor-pointer rounded-xl px-4 py-2.5 text-sm font-semibold text-white shadow-lg transition hover:opacity-95 disabled:opacity-50"
          style="background-color: var(--sa-accent)"
          @click="handleComplete(false)"
        >
          {{ t('onboarding.completeSetup') }}
        </button>

        <button
          type="button"
          :disabled="submitting"
          class="w-full cursor-pointer rounded-xl border px-4 py-2 text-xs font-medium transition hover:bg-white/5 disabled:opacity-50"
          style="border-color: var(--sa-border); color: var(--sa-text-secondary)"
          @click="handleComplete(true)"
        >
          {{ t('onboarding.skipSetup') }}
        </button>
      </div>
    </div>
  </div>
</template>
