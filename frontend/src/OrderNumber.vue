<script setup>
import { ref, watch } from 'vue'
import { t } from './i18n.js'

const props = defineProps({ id: { type: Number, required: true } })
const status = ref('')
let attempt = 0
watch(() => props.id, () => { attempt++; status.value = '' })

async function copy() {
  const request = ++attempt
  const id = props.id
  status.value = ''
  try {
    await navigator.clipboard.writeText('#' + id)
    if (request === attempt) status.value = 'copied'
  } catch {
    if (request === attempt) status.value = 'unavailable'
  }
}
</script>

<template>
  <span class="order-number">
    <span class="order-number-value">#{{ id }}</span>
    <button type="button" class="order-copy" :aria-label="t('复制工单号 #{id}', { id })" :title="t('复制工单号 #{id}', { id })" @click="copy">
      <svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.35" aria-hidden="true"><rect x="5" y="5" width="8" height="8" rx="1.3"/><path d="M10 3H4a1 1 0 0 0-1 1v6"/></svg>
    </button>
    <span v-if="status" class="order-copy-feedback" role="status">{{ t(status === 'copied' ? '已复制工单号' : '无法自动复制，请手动选中工单号') }}</span>
  </span>
</template>

<style scoped>
.order-number { display: inline-flex; align-items: center; flex-wrap: wrap; gap: 2px 6px; max-width: 100%; }
.order-number-value { user-select: all; white-space: nowrap; }
.order-copy { display: inline-grid; place-items: center; min-width: 32px; min-height: 32px; padding: 0; border: 1px solid var(--stroke); border-radius: 6px; background: var(--surface); color: inherit; cursor: pointer; }
.order-copy:hover { background: var(--stroke); }
.order-copy:focus-visible { outline: 2px solid currentColor; outline-offset: 2px; }
.order-copy-feedback { flex-basis: 100%; font-size: .75rem; font-weight: 500; }
@media (pointer: coarse) { .order-copy { min-width: 44px; min-height: 44px; } }
</style>
