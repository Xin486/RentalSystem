<script setup>
import { t, language } from './i18n.js'
import { computed, onMounted, ref } from 'vue'

const props = defineProps({ items: { type: Array, required: true }, loading: Boolean, error: String, saving: Boolean })
const emit = defineEmits(['close', 'refresh', 'read', 'read-all', 'order'])
const view = ref(null)
const unreadOnly = ref(false)
const unreadCount = computed(() => props.items.filter(n => !n.read_at).length)
const visibleItems = computed(() => unreadOnly.value ? props.items.filter(n => !n.read_at) : props.items)
onMounted(() => view.value.showModal())
const label = n => n.source === 'renewal'
  ? (n.status === 'Approved' ? t('续租已批准') : t('续租已拒绝'))
  : (n.status === 'Approved' ? t('节点已交付') : t('租赁申请已拒绝'))
const date = v => {
  const d = new Date(v)
  return Number.isFinite(+d) ? d.toLocaleString(language.value, { hour12: false }) : t('时间未记录')
}
</script>

<template>
  <dialog ref="view" class="inbox" aria-labelledby="inbox-title" @close="emit('close')">
    <header>
      <div><h2 id="inbox-title">{{ t('站内通知') }}</h2><p>{{ t('最近 30 天的工单变化，最多显示 50 条。') }}</p></div>
      <button type="button" autofocus @click="view.close()">{{ t('关闭') }}</button>
    </header>
    <div class="inbox-tools">
      <div class="inbox-filter" role="group" :aria-label="t('通知筛选')">
        <button type="button" :aria-pressed="!unreadOnly" @click="unreadOnly = false">{{ t('全部') }}</button>
        <button type="button" :aria-pressed="unreadOnly" @click="unreadOnly = true">{{ t('仅未读') }}</button>
      </div>
      <button type="button" :disabled="loading || saving" @click="emit('refresh')">{{ t('刷新通知') }}</button>
    </div>
    <p v-if="error" role="alert" class="inbox-error">{{ error }} <button type="button" :disabled="loading || saving" @click="emit('refresh')">{{ t('重试') }}</button></p>
    <p v-if="loading && !items.length" role="status">{{ t('正在读取通知…') }}</p>
    <p v-else-if="!items.length && !error">{{ t('暂时没有新的工单通知。') }}</p>
    <div v-if="items.length" class="inbox-batch"><span aria-live="polite">{{ t('当前未读：{n} 条', { n: unreadCount }) }}</span><button type="button" :disabled="saving || loading || !unreadCount" @click="emit('read-all')">{{ t('本页全部标为已读') }}</button></div>
    <p v-if="unreadOnly && items.length && !visibleItems.length && !loading && !error" role="status">{{ t('当前显示范围内没有未读通知。') }}</p>
    <ul v-if="visibleItems.length" class="inbox-list">
      <li v-for="n in visibleItems" :key="n.source + ':' + n.event_id">
        <div class="inbox-line"><strong>{{ label(n) }}</strong><span v-if="!n.read_at" class="inbox-unread">{{ t('未读') }}</span><time :datetime="n.at">{{ date(n.at) }}</time></div>
        <p>{{ t('工单 #') }}{{ n.application_id }} · {{ n.server_name || t('算力节点') }}</p>
        <div class="inbox-actions">
          <button type="button" @click="emit('order', n)">{{ t('查看工单时间线') }}</button>
          <button v-if="!n.read_at" type="button" :disabled="saving || loading" @click="emit('read', n)">{{ t('标为已读') }}</button>
          <span v-else>{{ t('已读') }}</span>
        </div>
      </li>
    </ul>
  </dialog>
</template>

<style scoped>
.inbox { box-sizing:border-box; width:min(680px, calc(100% - 24px)); max-height:86dvh; padding:clamp(16px,4vw,24px); border:1px solid var(--stroke); border-radius:14px; color:var(--ink); background:white; font-family:inherit; box-shadow:0 14px 45px #10271c24; overflow-wrap:anywhere; }
.inbox::backdrop { background:#142b22a0; }
.inbox header,.inbox-line,.inbox-actions { display:flex; align-items:center; flex-wrap:wrap; gap:7px 10px; }
.inbox header { justify-content:space-between; }
.inbox h2 { margin:0; font-size:24px; }
.inbox p { color:var(--muted); font-size:13px; margin:6px 0; }
.inbox time { margin-left:auto; color:var(--muted); font-size:12px; }
.inbox button { font:inherit; font-size:.875rem; font-weight:650; padding:7px 11px; background:white; color:var(--accent-dark); border:1px solid var(--stroke); border-radius:7px; cursor:pointer; }
.inbox button:disabled { opacity:.55; cursor:not-allowed; }
.inbox button:focus-visible { outline:2px solid var(--accent); outline-offset:2px; }
.inbox-tools { display:flex; align-items:center; justify-content:space-between; flex-wrap:wrap; gap:8px; margin-top:14px; }
.inbox-filter { display:flex; flex-wrap:wrap; gap:6px; }
.inbox-filter button[aria-pressed="true"] { background:var(--accent-soft); border-color:var(--accent); }
.inbox-batch { display:flex; align-items:center; justify-content:space-between; gap:8px; flex-wrap:wrap; margin-top:14px; font-size:13px; color:var(--muted); }
.inbox-list { list-style:none; margin:16px 0 0; padding:0; }
.inbox-list li { border-top:1px solid var(--stroke); padding:12px 0; }
.inbox-unread { background:var(--accent-soft); color:var(--accent-dark); border-radius:99px; padding:2px 7px; font-size:12px; font-weight:700; }
.inbox-actions { margin-top:9px; color:var(--muted); font-size:12px; }
.inbox .inbox-error { color:#991b1b; }
@media(max-width:380px) { .inbox time { width:100%; margin-left:0; } }
</style>
