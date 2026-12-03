<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ArrowDown,
  ArrowUp,
  Clock,
  FolderKanban,
  Image as ImageIcon,
  Palette,
  Plus,
  Settings,
  Shapes,
  Trash2,
  Upload,
  X,
} from 'lucide-vue-next'
import NodeIcon from '@/components/common/NodeIcon.vue'
import { api, setStoredToken } from '@/api/client'
import { useAppStore } from '@/stores/app'
import { assetUrl, BUILTIN_ICONS } from '@/utils/format'
import type { SupportedLocale, ThemeMode, ThemePalette } from '@/types/models'

const props = defineProps<{
  visible: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const { t } = useI18n()
const store = useAppStore()

type TabKey = 'general' | 'groups' | 'clock' | 'background' | 'icons' | 'appearance'
const activeTab = ref<TabKey>('general')
const toastMsg = ref('')

// Account Form
const accountForm = reactive({
  app_name: '',
  default_probe_interval_sec: 3600,
  auth_enabled: false,
  username: 'admin',
  new_password: '',
  confirm_password: '',
})
const accountError = ref('')

// Groups Form
const newGroupName = ref('')

watch(
  () => props.visible,
  (vis) => {
    if (!vis) return
    accountError.value = ''
    accountForm.app_name = store.settings.app_name
    accountForm.default_probe_interval_sec = store.settings.default_probe_interval_sec || 3600
    accountForm.auth_enabled = store.settings.auth_enabled
    accountForm.username = store.settings.admin_username || 'admin'
    accountForm.new_password = ''
    accountForm.confirm_password = ''
  },
)

function showToast(msg: string) {
  toastMsg.value = msg
  setTimeout(() => {
    if (toastMsg.value === msg) toastMsg.value = ''
  }, 2000)
}

async function handleSaveAccount() {
  accountError.value = ''
  if (accountForm.auth_enabled) {
    if (!accountForm.username.trim()) {
      accountError.value = t('onboarding.usernameRequired')
      return
    }
    if (accountForm.new_password && accountForm.new_password !== accountForm.confirm_password) {
      accountError.value = t('onboarding.passwordMismatch')
      return
    }
  }

  try {
    const res = await api.updateAccount({
      app_name: accountForm.app_name.trim() || 'ServerAlive',
      default_probe_interval_sec: Number(accountForm.default_probe_interval_sec) || 3600,
      auth_enabled: accountForm.auth_enabled,
      username: accountForm.username.trim(),
      new_password: accountForm.new_password,
      confirm_password: accountForm.confirm_password,
    })
    store.settings = res.settings
    document.title = res.settings.app_name
    if (res.token) {
      setStoredToken(res.token)
    } else if (!res.settings.auth_enabled) {
      setStoredToken('')
    }
    accountForm.new_password = ''
    accountForm.confirm_password = ''
    showToast(t('common.success'))
  } catch (err: any) {
    accountError.value = err.message
  }
}

// --- Group Management ---

async function handleAddGroup() {
  const name = newGroupName.value.trim()
  if (!name) return
  const created = await api.createGroup({
    name,
    sort_order: store.groups.length + 1,
  })
  store.groups.push(created)
  newGroupName.value = ''
}

async function handleRenameGroup(id: string, name: string) {
  const g = store.groups.find((item) => item.id === id)
  if (!g || !name.trim()) return
  g.name = name.trim()
  await api.updateGroup(id, g)
}

async function handleMoveGroup(idx: number, dir: -1 | 1) {
  const targetIdx = idx + dir
  if (targetIdx < 0 || targetIdx >= store.groups.length) return
  const arr = [...store.groups]
  const tmp = arr[idx]!
  arr[idx] = arr[targetIdx]!
  arr[targetIdx] = tmp
  store.groups = await api.reorderGroups(arr)
}

async function handleDeleteGroup(id: string) {
  await api.deleteGroup(id)
  store.groups = store.groups.filter((g) => g.id !== id)
  for (const n of store.nodes) {
    if (n.group_id === id) n.group_id = ''
  }
  if (store.selectedGroupId === id) {
    store.selectedGroupId = 'all'
  }
}

// --- Backgrounds & Icons Upload ---

const backgroundAssets = computed(() => store.assets.filter((a) => a.category === 'background'))
const customIconAssets = computed(() => store.assets.filter((a) => a.category === 'icon' && !a.is_builtin))

async function onUploadBg(ev: Event) {
  const input = ev.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  const created = await api.uploadAsset('background', file)
  store.assets.unshift(created)
  await store.saveSettings({ bg_type: 'image', bg_value: created.url_path })
  input.value = ''
  showToast(t('common.success'))
}

async function onUploadIcon(ev: Event) {
  const input = ev.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  const created = await api.uploadAsset('icon', file)
  store.assets.unshift(created)
  input.value = ''
  showToast(t('common.success'))
}

async function handleDeleteAsset(id: string) {
  const target = store.assets.find((a) => a.id === id)
  await api.deleteAsset(id)
  store.assets = store.assets.filter((a) => a.id !== id)
  if (target && store.settings.bg_value === target.url_path) {
    await store.saveSettings({ bg_type: 'image', bg_value: '/builtin-assets/Background.jpg' })
  }
}

const solidPresets = [
  '#090d16',
  '#0f172a',
  '#111827',
  '#06281e',
  '#17153b',
  '#1e293b',
  '#f1f5f9',
  '#e2e8f0',
]

const paletteOptions: Array<{ key: ThemePalette; color: string }> = [
  { key: 'emerald', color: '#10b981' },
  { key: 'unifi', color: '#006fff' },
  { key: 'violet', color: '#8b5cf6' },
  { key: 'amber', color: '#f59e0b' },
  { key: 'slate', color: '#38bdf8' },
]

const timezones = [
  'local',
  'Asia/Shanghai',
  'Asia/Hong_Kong',
  'Asia/Taipei',
  'Asia/Tokyo',
  'Asia/Singapore',
  'UTC',
  'Europe/London',
  'America/New_York',
  'America/Los_Angeles',
]
</script>

<template>
  <Teleport to="body">
    <div
      v-if="visible"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/55 p-4 backdrop-blur-sm"
      @click.self="emit('close')"
    >
      <div
        class="flex h-[82vh] w-full max-w-4xl flex-col overflow-hidden rounded-3xl border shadow-2xl backdrop-blur-xl md:flex-row"
        style="background: var(--sa-panel-solid); border-color: var(--sa-border-strong)"
      >
        <!-- Left Sidebar Tabs -->
        <nav
          class="flex shrink-0 gap-1 overflow-x-auto border-b p-3 md:w-56 md:flex-col md:border-r md:border-b-0 md:p-4"
          style="border-color: var(--sa-border)"
        >
          <div class="mb-3 hidden items-center gap-2.5 px-2 md:flex">
            <img :src="assetUrl('/builtin-assets/logo.png')" alt="Logo" class="h-7 w-7 rounded-lg bg-white/90 p-0.5" />
            <span class="truncate text-sm font-bold">{{ t('settings.title') }}</span>
          </div>

          <button
            v-for="tab in [
              { id: 'general', icon: Settings, label: t('settings.tabs.general') },
              { id: 'groups', icon: FolderKanban, label: t('settings.tabs.groups') },
              { id: 'clock', icon: Clock, label: t('settings.tabs.clock') },
              { id: 'background', icon: ImageIcon, label: t('settings.tabs.background') },
              { id: 'icons', icon: Shapes, label: t('settings.tabs.icons') },
              { id: 'appearance', icon: Palette, label: t('settings.tabs.appearance') },
            ]"
            :key="tab.id"
            type="button"
            class="flex shrink-0 cursor-pointer items-center gap-2.5 rounded-xl px-3 py-2.5 text-xs font-medium transition"
            :style="{
              backgroundColor: activeTab === tab.id ? 'var(--sa-accent-soft)' : 'transparent',
              color: activeTab === tab.id ? 'var(--sa-accent)' : 'var(--sa-text-secondary)',
            }"
            @click="activeTab = tab.id as TabKey"
          >
            <component :is="tab.icon" :size="16" />
            <span>{{ tab.label }}</span>
          </button>
        </nav>

        <!-- Right Content Area -->
        <div class="flex flex-1 flex-col overflow-hidden">
          <div class="flex items-center justify-between border-b px-6 py-3.5" style="border-color: var(--sa-border)">
            <div class="flex items-center gap-3">
              <h3 class="text-sm font-bold">{{ t(`settings.tabs.${activeTab}`) }}</h3>
              <span
                v-if="toastMsg"
                class="rounded-full bg-emerald-500/20 px-2.5 py-0.5 text-[11px] font-medium text-emerald-400"
              >
                {{ toastMsg }}
              </span>
            </div>
            <button
              type="button"
              class="cursor-pointer rounded-xl p-1.5 opacity-70 transition hover:bg-white/10 hover:opacity-100"
              @click="emit('close')"
            >
              <X :size="18" />
            </button>
          </div>

          <div class="flex-1 overflow-y-auto p-6">
            <!-- TAB 1: General & Account -->
            <div v-if="activeTab === 'general'" class="max-w-lg space-y-5">
              <div>
                <label class="mb-1 block text-xs font-medium" style="color: var(--sa-text-secondary)">
                  {{ t('settings.general.appName') }}
                </label>
                <input
                  v-model="accountForm.app_name"
                  type="text"
                  class="w-full rounded-xl border bg-black/15 px-3.5 py-2 text-sm outline-none"
                  style="border-color: var(--sa-border)"
                />
              </div>

              <div>
                <label class="mb-1 block text-xs font-medium" style="color: var(--sa-text-secondary)">
                  {{ t('settings.general.defaultProbe') }}
                </label>
                <input
                  v-model.number="accountForm.default_probe_interval_sec"
                  type="number"
                  min="30"
                  class="w-full rounded-xl border bg-black/15 px-3.5 py-2 text-sm outline-none"
                  style="border-color: var(--sa-border)"
                />
              </div>

              <div class="space-y-3.5 rounded-2xl border p-4" style="border-color: var(--sa-border)">
                <div class="flex items-center justify-between">
                  <span class="text-xs font-bold">{{ t('settings.general.enableAuth') }}</span>
                  <input v-model="accountForm.auth_enabled" type="checkbox" class="h-4 w-4 accent-emerald-500" />
                </div>

                <template v-if="accountForm.auth_enabled">
                  <div>
                    <label class="mb-1 block text-xs" style="color: var(--sa-text-secondary)">
                      {{ t('settings.general.username') }}
                    </label>
                    <input
                      v-model="accountForm.username"
                      type="text"
                      class="w-full rounded-xl border bg-black/15 px-3.5 py-2 text-sm outline-none"
                      style="border-color: var(--sa-border)"
                    />
                  </div>

                  <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
                    <div>
                      <label class="mb-1 block text-xs" style="color: var(--sa-text-secondary)">
                        {{ t('settings.general.newPassword') }}
                      </label>
                      <input
                        v-model="accountForm.new_password"
                        type="password"
                        class="w-full rounded-xl border bg-black/15 px-3.5 py-2 text-sm outline-none"
                        style="border-color: var(--sa-border)"
                      />
                    </div>
                    <div>
                      <label class="mb-1 block text-xs" style="color: var(--sa-text-secondary)">
                        {{ t('settings.general.confirmNewPassword') }}
                      </label>
                      <input
                        v-model="accountForm.confirm_password"
                        type="password"
                        class="w-full rounded-xl border bg-black/15 px-3.5 py-2 text-sm outline-none"
                        style="border-color: var(--sa-border)"
                      />
                    </div>
                  </div>
                </template>
              </div>

              <div
                v-if="accountError"
                class="rounded-xl border border-rose-500/40 bg-rose-500/15 px-3.5 py-2 text-xs text-rose-300"
              >
                {{ accountError }}
              </div>

              <button
                type="button"
                class="cursor-pointer rounded-xl px-5 py-2.5 text-xs font-semibold text-white shadow-lg"
                style="background-color: var(--sa-accent)"
                @click="handleSaveAccount"
              >
                {{ t('settings.general.saveAccount') }}
              </button>
            </div>

            <!-- TAB 2: Groups Management (Sun-Panel v1 style) -->
            <div v-else-if="activeTab === 'groups'" class="max-w-xl space-y-4">
              <p class="text-xs" style="color: var(--sa-text-muted)">
                {{ t('settings.groups.desc') }}
              </p>

              <div class="flex gap-2">
                <input
                  v-model="newGroupName"
                  type="text"
                  :placeholder="t('settings.groups.groupNamePlaceholder')"
                  class="flex-1 rounded-xl border bg-black/15 px-3.5 py-2 text-xs outline-none"
                  style="border-color: var(--sa-border)"
                  @keyup.enter="handleAddGroup"
                />
                <button
                  type="button"
                  class="inline-flex cursor-pointer items-center gap-1.5 rounded-xl px-4 py-2 text-xs font-semibold text-white"
                  style="background-color: var(--sa-accent)"
                  @click="handleAddGroup"
                >
                  <Plus :size="14" />
                  {{ t('settings.groups.addGroup') }}
                </button>
              </div>

              <div class="space-y-2">
                <div
                  v-for="(grp, idx) in store.groups"
                  :key="grp.id"
                  class="flex items-center gap-2 rounded-2xl border p-2.5"
                  style="border-color: var(--sa-border)"
                >
                  <input
                    :value="grp.name"
                    type="text"
                    class="flex-1 rounded-lg bg-transparent px-2 py-1 text-xs font-medium outline-none focus:bg-black/15"
                    @change="handleRenameGroup(grp.id, ($event.target as HTMLInputElement).value)"
                  />
                  <button
                    type="button"
                    :disabled="idx === 0"
                    class="cursor-pointer rounded-lg p-1.5 hover:bg-white/10 disabled:opacity-30"
                    :title="t('settings.groups.moveUp')"
                    @click="handleMoveGroup(idx, -1)"
                  >
                    <ArrowUp :size="14" />
                  </button>
                  <button
                    type="button"
                    :disabled="idx === store.groups.length - 1"
                    class="cursor-pointer rounded-lg p-1.5 hover:bg-white/10 disabled:opacity-30"
                    :title="t('settings.groups.moveDown')"
                    @click="handleMoveGroup(idx, 1)"
                  >
                    <ArrowDown :size="14" />
                  </button>
                  <button
                    type="button"
                    class="cursor-pointer rounded-lg p-1.5 text-rose-400 hover:bg-rose-500/15"
                    :title="t('common.delete')"
                    @click="handleDeleteGroup(grp.id)"
                  >
                    <Trash2 :size="14" />
                  </button>
                </div>
              </div>
            </div>

            <!-- TAB 3: Clock Widget Settings -->
            <div v-else-if="activeTab === 'clock'" class="max-w-lg space-y-5">
              <label class="flex items-center justify-between rounded-2xl border p-4" style="border-color: var(--sa-border)">
                <span class="text-xs font-semibold">{{ t('settings.clock.enabled') }}</span>
                <input
                  type="checkbox"
                  :checked="store.settings.clock.enabled"
                  class="h-4 w-4 accent-emerald-500"
                  @change="store.saveSettings({ clock: { ...store.settings.clock, enabled: ($event.target as HTMLInputElement).checked } })"
                />
              </label>

              <div>
                <label class="mb-1.5 block text-xs font-medium" style="color: var(--sa-text-secondary)">
                  {{ t('settings.clock.timezone') }}
                </label>
                <select
                  :value="store.settings.clock.timezone"
                  class="w-full rounded-xl border px-3.5 py-2 text-xs outline-none"
                  style="border-color: var(--sa-border); background-color: var(--sa-panel-solid)"
                  @change="store.saveSettings({ clock: { ...store.settings.clock, timezone: ($event.target as HTMLSelectElement).value } })"
                >
                  <option v-for="tz in timezones" :key="tz" :value="tz">
                    {{ tz === 'local' ? t('settings.clock.tzLocal') : tz }}
                  </option>
                </select>
              </div>

              <div>
                <label class="mb-1.5 block text-xs font-medium" style="color: var(--sa-text-secondary)">
                  {{ t('settings.clock.style') }}
                </label>
                <div class="grid grid-cols-2 gap-2">
                  <button
                    v-for="st in [
                      { id: 'capsule', label: t('settings.clock.styleCapsule') },
                      { id: 'minimal', label: t('settings.clock.styleMinimal') },
                      { id: 'flip', label: t('settings.clock.styleFlip') },
                      { id: 'analog', label: t('settings.clock.styleAnalog') },
                    ]"
                    :key="st.id"
                    type="button"
                    class="cursor-pointer rounded-xl border px-3 py-2.5 text-xs font-medium transition"
                    :style="{
                      borderColor: store.settings.clock.style === st.id ? 'var(--sa-accent)' : 'var(--sa-border)',
                      backgroundColor: store.settings.clock.style === st.id ? 'var(--sa-accent-soft)' : 'transparent',
                    }"
                    @click="store.saveSettings({ clock: { ...store.settings.clock, style: st.id as any } })"
                  >
                    {{ st.label }}
                  </button>
                </div>
              </div>

              <div>
                <label class="mb-1.5 block text-xs font-medium" style="color: var(--sa-text-secondary)">
                  {{ t('settings.clock.position') }}
                </label>
                <div class="grid grid-cols-3 gap-2">
                  <button
                    v-for="pos in [
                      { id: 'top-center', label: t('settings.clock.posTopCenter') },
                      { id: 'top-left', label: t('settings.clock.posTopLeft') },
                      { id: 'top-right', label: t('settings.clock.posTopRight') },
                      { id: 'bottom-left', label: t('settings.clock.posBottomLeft') },
                      { id: 'bottom-right', label: t('settings.clock.posBottomRight') },
                    ]"
                    :key="pos.id"
                    type="button"
                    class="cursor-pointer rounded-xl border px-3 py-2 text-xs font-medium transition"
                    :style="{
                      borderColor: store.settings.clock.position === pos.id ? 'var(--sa-accent)' : 'var(--sa-border)',
                      backgroundColor: store.settings.clock.position === pos.id ? 'var(--sa-accent-soft)' : 'transparent',
                    }"
                    @click="store.saveSettings({ clock: { ...store.settings.clock, position: pos.id as any } })"
                  >
                    {{ pos.label }}
                  </button>
                </div>
              </div>

              <div class="grid grid-cols-3 gap-3 rounded-2xl border p-3.5 text-xs" style="border-color: var(--sa-border)">
                <label class="flex items-center gap-2">
                  <input
                    type="checkbox"
                    :checked="store.settings.clock.use_24_hour"
                    class="accent-emerald-500"
                    @change="store.saveSettings({ clock: { ...store.settings.clock, use_24_hour: ($event.target as HTMLInputElement).checked } })"
                  />
                  {{ t('settings.clock.use24h') }}
                </label>
                <label class="flex items-center gap-2">
                  <input
                    type="checkbox"
                    :checked="store.settings.clock.show_seconds"
                    class="accent-emerald-500"
                    @change="store.saveSettings({ clock: { ...store.settings.clock, show_seconds: ($event.target as HTMLInputElement).checked } })"
                  />
                  {{ t('settings.clock.showSeconds') }}
                </label>
                <label class="flex items-center gap-2">
                  <input
                    type="checkbox"
                    :checked="store.settings.clock.show_date"
                    class="accent-emerald-500"
                    @change="store.saveSettings({ clock: { ...store.settings.clock, show_date: ($event.target as HTMLInputElement).checked } })"
                  />
                  {{ t('settings.clock.showDate') }}
                </label>
              </div>
            </div>

            <!-- TAB 4: Background Management -->
            <div v-else-if="activeTab === 'background'" class="space-y-5">
              <div class="flex gap-2">
                <button
                  v-for="m in [
                    { id: 'image', label: t('settings.background.modeImage') },
                    { id: 'solid', label: t('settings.background.modeSolid') },
                  ]"
                  :key="m.id"
                  type="button"
                  class="cursor-pointer rounded-xl border px-4 py-2 text-xs font-semibold transition"
                  :style="{
                    borderColor: store.settings.bg_type === m.id ? 'var(--sa-accent)' : 'var(--sa-border)',
                    backgroundColor: store.settings.bg_type === m.id ? 'var(--sa-accent-soft)' : 'transparent',
                  }"
                  @click="
                    store.saveSettings({
                      bg_type: m.id as 'image' | 'solid',
                      bg_value: m.id === 'solid' ? '#090d16' : '/builtin-assets/Background.jpg',
                    })
                  "
                >
                  {{ m.label }}
                </button>
              </div>

              <!-- Solid Color Picker -->
              <div v-if="store.settings.bg_type === 'solid'" class="space-y-3">
                <label class="block text-xs font-medium" style="color: var(--sa-text-secondary)">
                  {{ t('settings.background.solidColor') }}
                </label>
                <div class="flex flex-wrap items-center gap-2.5">
                  <button
                    v-for="clr in solidPresets"
                    :key="clr"
                    type="button"
                    class="h-9 w-9 cursor-pointer rounded-xl border-2 transition"
                    :style="{
                      backgroundColor: clr,
                      borderColor: store.settings.bg_value === clr ? 'var(--sa-accent)' : 'var(--sa-border)',
                    }"
                    @click="store.saveSettings({ bg_type: 'solid', bg_value: clr })"
                  />
                  <input
                    type="color"
                    :value="store.settings.bg_value.startsWith('#') ? store.settings.bg_value : '#090d16'"
                    class="h-9 w-12 cursor-pointer rounded-xl border bg-transparent"
                    @input="store.saveSettings({ bg_type: 'solid', bg_value: ($event.target as HTMLInputElement).value })"
                  />
                </div>
              </div>

              <!-- Wallpaper Image Gallery & Upload -->
              <div v-else class="space-y-4">
                <div class="flex items-center justify-between">
                  <label
                    class="inline-flex cursor-pointer items-center gap-2 rounded-xl px-4 py-2 text-xs font-semibold text-white shadow"
                    style="background-color: var(--sa-accent)"
                  >
                    <Upload :size="14" />
                    {{ t('settings.background.uploadBg') }}
                    <input type="file" accept="image/*" class="hidden" @change="onUploadBg" />
                  </label>
                </div>

                <div class="grid grid-cols-2 gap-3 sm:grid-cols-3">
                  <div
                    v-for="bg in backgroundAssets"
                    :key="bg.id"
                    class="group relative overflow-hidden rounded-2xl border-2 transition"
                    :style="{
                      borderColor: store.settings.bg_value === bg.url_path ? 'var(--sa-accent)' : 'var(--sa-border)',
                    }"
                  >
                    <img
                      :src="assetUrl(bg.url_path)"
                      :alt="bg.name"
                      class="h-28 w-full cursor-pointer object-cover"
                      @click="store.saveSettings({ bg_type: 'image', bg_value: bg.url_path })"
                    />
                    <div class="flex items-center justify-between bg-black/65 px-2.5 py-1.5 text-[11px] text-white">
                      <span class="truncate">{{ bg.is_builtin ? t('settings.background.builtinLabel') : bg.name }}</span>
                      <button
                        v-if="!bg.is_builtin"
                        type="button"
                        class="cursor-pointer text-rose-400 hover:text-rose-300"
                        @click="handleDeleteAsset(bg.id)"
                      >
                        <Trash2 :size="13" />
                      </button>
                    </div>
                  </div>
                </div>

                <!-- Blur & Overlay Sliders -->
                <div class="grid grid-cols-1 gap-4 rounded-2xl border p-4 sm:grid-cols-2" style="border-color: var(--sa-border)">
                  <div>
                    <div class="mb-1 flex justify-between text-xs">
                      <span>{{ t('settings.background.blur') }}</span>
                      <span class="font-mono">{{ store.settings.bg_blur }}px</span>
                    </div>
                    <input
                      type="range"
                      min="0"
                      max="24"
                      :value="store.settings.bg_blur"
                      class="w-full accent-emerald-500"
                      @change="store.saveSettings({ bg_blur: Number(($event.target as HTMLInputElement).value) })"
                    />
                  </div>
                  <div>
                    <div class="mb-1 flex justify-between text-xs">
                      <span>{{ t('settings.background.overlay') }}</span>
                      <span class="font-mono">{{ store.settings.bg_overlay }}%</span>
                    </div>
                    <input
                      type="range"
                      min="0"
                      max="85"
                      :value="store.settings.bg_overlay"
                      class="w-full accent-emerald-500"
                      @change="store.saveSettings({ bg_overlay: Number(($event.target as HTMLInputElement).value) })"
                    />
                  </div>
                </div>
              </div>
            </div>

            <!-- TAB 5: Icon Management -->
            <div v-else-if="activeTab === 'icons'" class="space-y-5">
              <div>
                <label
                  class="inline-flex cursor-pointer items-center gap-2 rounded-xl px-4 py-2 text-xs font-semibold text-white shadow"
                  style="background-color: var(--sa-accent)"
                >
                  <Upload :size="14" />
                  {{ t('settings.icons.uploadIcon') }}
                  <input type="file" accept="image/*,.svg,.ico" class="hidden" @change="onUploadIcon" />
                </label>
              </div>

              <div v-if="customIconAssets.length">
                <h4 class="mb-2.5 text-xs font-bold" style="color: var(--sa-text-secondary)">
                  {{ t('settings.icons.customTitle') }}
                </h4>
                <div class="grid grid-cols-3 gap-2.5 sm:grid-cols-6">
                  <div
                    v-for="ic in customIconAssets"
                    :key="ic.id"
                    class="relative flex flex-col items-center gap-1.5 rounded-2xl border p-3"
                    style="border-color: var(--sa-border)"
                  >
                    <NodeIcon :icon="ic.url_path" :size="24" />
                    <span class="w-full truncate text-center text-[11px]">{{ ic.name }}</span>
                    <button
                      type="button"
                      class="absolute top-1.5 right-1.5 cursor-pointer text-rose-400 hover:text-rose-300"
                      @click="handleDeleteAsset(ic.id)"
                    >
                      <Trash2 :size="12" />
                    </button>
                  </div>
                </div>
              </div>

              <div>
                <h4 class="mb-2.5 text-xs font-bold" style="color: var(--sa-text-secondary)">
                  {{ t('settings.icons.builtinTitle') }}
                </h4>
                <div class="grid grid-cols-3 gap-2.5 sm:grid-cols-6">
                  <div
                    v-for="ic in BUILTIN_ICONS"
                    :key="ic.key"
                    class="flex flex-col items-center gap-1.5 rounded-2xl border p-3"
                    style="border-color: var(--sa-border)"
                  >
                    <NodeIcon :icon="ic.key" :size="22" />
                    <span class="w-full truncate text-center text-[10px]" style="color: var(--sa-text-secondary)">
                      {{ ic.label }}
                    </span>
                  </div>
                </div>
              </div>
            </div>

            <!-- TAB 6: Appearance (Theme Mode, Palettes & Multi-Language) -->
            <div v-else-if="activeTab === 'appearance'" class="max-w-lg space-y-6">
              <div>
                <label class="mb-2 block text-xs font-semibold" style="color: var(--sa-text-secondary)">
                  {{ t('settings.appearance.language') }}
                </label>
                <div class="grid grid-cols-3 gap-2">
                  <button
                    v-for="lng in [
                      { code: 'zh-CN', label: '简体中文' },
                      { code: 'zh-TW', label: '繁體中文' },
                      { code: 'en-US', label: 'English' },
                    ]"
                    :key="lng.code"
                    type="button"
                    class="cursor-pointer rounded-xl border px-3 py-2.5 text-xs font-medium transition"
                    :style="{
                      borderColor: store.settings.language === lng.code ? 'var(--sa-accent)' : 'var(--sa-border)',
                      backgroundColor: store.settings.language === lng.code ? 'var(--sa-accent-soft)' : 'transparent',
                    }"
                    @click="store.saveSettings({ language: lng.code as SupportedLocale })"
                  >
                    {{ lng.label }}
                  </button>
                </div>
              </div>

              <div>
                <label class="mb-2 block text-xs font-semibold" style="color: var(--sa-text-secondary)">
                  {{ t('settings.appearance.themeMode') }}
                </label>
                <div class="grid grid-cols-3 gap-2">
                  <button
                    v-for="tm in [
                      { id: 'dark', label: t('settings.appearance.modeDark') },
                      { id: 'light', label: t('settings.appearance.modeLight') },
                      { id: 'system', label: t('settings.appearance.modeSystem') },
                    ]"
                    :key="tm.id"
                    type="button"
                    class="cursor-pointer rounded-xl border px-3 py-2.5 text-xs font-medium transition"
                    :style="{
                      borderColor: store.settings.theme_mode === tm.id ? 'var(--sa-accent)' : 'var(--sa-border)',
                      backgroundColor: store.settings.theme_mode === tm.id ? 'var(--sa-accent-soft)' : 'transparent',
                    }"
                    @click="store.saveSettings({ theme_mode: tm.id as ThemeMode })"
                  >
                    {{ tm.label }}
                  </button>
                </div>
              </div>

              <div>
                <label class="mb-2 block text-xs font-semibold" style="color: var(--sa-text-secondary)">
                  {{ t('settings.appearance.palette') }}
                </label>
                <div class="space-y-2">
                  <button
                    v-for="pal in paletteOptions"
                    :key="pal.key"
                    type="button"
                    class="flex w-full cursor-pointer items-center justify-between rounded-xl border px-4 py-2.5 text-xs font-medium transition"
                    :style="{
                      borderColor: store.settings.theme_palette === pal.key ? pal.color : 'var(--sa-border)',
                      backgroundColor: store.settings.theme_palette === pal.key ? 'var(--sa-accent-soft)' : 'transparent',
                    }"
                    @click="store.saveSettings({ theme_palette: pal.key })"
                  >
                    <span class="flex items-center gap-2.5">
                      <span class="h-4 w-4 rounded-full" :style="{ backgroundColor: pal.color }" />
                      {{ t(`settings.appearance.palettes.${pal.key}`) }}
                    </span>
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>
