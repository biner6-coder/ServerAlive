import { createI18n } from 'vue-i18n'
import zhCN from './locales/zh-CN'
import zhTW from './locales/zh-TW'
import enUS from './locales/en-US'

export type SupportedLocale = 'zh-CN' | 'zh-TW' | 'en-US'

const isDemo = import.meta.env.VITE_DEMO_MODE === 'true'
const savedLocale = isDemo
  ? 'zh-CN'
  : (localStorage.getItem('sa_locale') as SupportedLocale) || 'zh-CN'

export const i18n = createI18n({
  legacy: false,
  locale: savedLocale,
  fallbackLocale: 'zh-CN',
  messages: {
    'zh-CN': zhCN,
    'zh-TW': zhTW,
    'en-US': enUS,
  },
})

export function setAppLocale(locale: SupportedLocale) {
  i18n.global.locale.value = locale
  if (!isDemo) {
    localStorage.setItem('sa_locale', locale)
  }
  document.documentElement.lang = locale
}
