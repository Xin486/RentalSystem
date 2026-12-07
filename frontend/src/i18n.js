import { ref, watch } from 'vue'
import english from './messages.en.js'

const storageKey = 'rental.language'
const preferred = () => {
  try {
    return localStorage.getItem(storageKey) === 'en' ? 'en' : 'zh-CN'
  } catch {
    return 'zh-CN'
  }
}
export const language = ref(preferred())
export const setLanguage = value => {
  if (value !== 'en' && value !== 'zh-CN') return
  language.value = value
  try { localStorage.setItem(storageKey, value) } catch { /* memory fallback */ }
  if (typeof window !== 'undefined') window.dispatchEvent(new Event('rental:language'))
}
export const t = (source, values = {}) => {
  const message = language.value === 'en' && Object.hasOwn(english, source) ? english[source] : source
  return message.replace(/\{([a-z]+)\}/g, (token,key) => Object.hasOwn(values,key) ? String(values[key]) : token)
}
export const monthsText = n => language.value === 'en' && Number(n) === 1 ? '1 month' : t('{n} 个月', { n })
export const serviceMessage = (source, fallback) =>
  typeof source === 'string' && (language.value === 'zh-CN' || Object.hasOwn(english,source)) ? t(source) : t(fallback)

if (typeof document !== 'undefined') {
  watch(language, value => {
    document.documentElement.lang = value
    document.title = 'RentalSystem | ' + t('算力租赁管理平台')
  }, { immediate:true })
}
