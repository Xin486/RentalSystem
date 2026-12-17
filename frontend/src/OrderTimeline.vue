<script setup>
import { t, language } from './i18n.js'
import { computed, onMounted, ref } from 'vue'

defineProps({ order: { type: Object, required: true }, events: Array, page: Number, loading: Boolean, error: String, more: Boolean })
const emit = defineEmits(['close', 'page', 'open-order'])
const dialog = ref(null)
onMounted(() => dialog.value.showModal())

const orderLabels = computed(() => ({ Approved: t('申请已批准 · 节点交付'), Rejected: t('申请已拒绝'), Cancelled: t('申请已撤回'), Completed: t('已回收并结单') }))
const renewalLabels = computed(() => ({ Approved: t('续租已批准'), Rejected: t('续租已拒绝'), Cancelled: t('续租已撤回') }))
const title = event => event.kind === 'order_submitted' ? t('提交租赁申请')
  : event.kind === 'renewal_requested' ? t('提交续租申请')
  : (event.kind === 'renewal_decision' ? renewalLabels.value : orderLabels.value)[event.status] || t('状态已更新')
const stamp = value => {
  const date = new Date(value)
  return value && !Number.isNaN(+date) ? date.toLocaleString(language.value, { hour12: false }) : t('时间未记录')
}
</script>

<template>
  <dialog ref="dialog" class="timeline" aria-labelledby="timeline-title" @close="emit('close')">
    <header class="timeline-heading">
      <div><p>{{ t('工单 #') }}{{ order.id }} · {{ order.name || t('算力节点') }}</p><h2 id="timeline-title">{{ t('工单时间线') }}</h2></div>
      <div class="timeline-actions">
        <button v-if="order.fromNotice" type="button" :disabled="loading || !!error" @click="emit('open-order')">{{ t('查看原工单') }}</button>
        <button type="button" autofocus @click="dialog.close()">{{ t('关闭') }}</button>
      </div>
    </header>
    <p v-if="loading" class="timeline-state" role="status">{{ t('正在读取记录…') }}</p>
    <div v-else-if="error" class="timeline-state">
      <p role="alert">{{ error }}</p><button type="button" @click="emit('page', page)">{{ t('重试') }}</button>
    </div>
    <p v-else-if="!events.length" class="timeline-state">{{ t('这一页没有记录。') }}</p>
    <ol v-else class="timeline-list" :aria-label="t('工单事件（最新在前）')">
      <li v-for="event in events" :key="event.kind + ':' + event.source_id + ':' + event.status">
        <div class="timeline-row"><strong>{{ title(event) }}</strong><time :datetime="event.at">{{ stamp(event.at) }}</time></div>
        <p v-if="event.kind.startsWith('renewal_')">{{ t('续租 #') }}{{ event.source_id }}<span v-if="event.quoted_total"> · {{ event.months }} {{ t('个月 · 锁定报价 ¥') }}{{ event.quoted_total }}</span></p>
        <p v-if="event.new_expires_at">{{ t('新到期：') }}{{ stamp(event.new_expires_at) }}</p>
        <p v-if="event.reason">{{ t('原因：') }}{{ event.reason }}</p>
        <p v-if="event.actor">{{ t('处理人：') }}{{ event.actor }}</p>
      </li>
    </ol>
    <footer v-if="page || more" class="timeline-footer">
      <button type="button" :disabled="loading || !page" @click="emit('page', page - 1)">{{ t('上一页') }}</button>
      <span>{{ t('第 {n} 页', { n: page + 1 }) }}</span>
      <button type="button" :disabled="loading || !more" @click="emit('page', page + 1)">{{ t('下一页') }}</button>
    </footer>
  </dialog>
</template>

<style scoped>
.timeline { color:var(--ink); background:#fff; width:min(100% - 28px, 600px); max-height:86dvh; box-sizing:border-box; padding:clamp(16px,4vw,26px); border:1px solid var(--stroke); border-radius:14px; box-shadow:0 16px 52px #10271c24; font-family:inherit; overflow-wrap:anywhere; }
.timeline::backdrop { background:#142b22a0; }
.timeline-heading,.timeline-row,.timeline-footer { display:flex; align-items:baseline; justify-content:space-between; flex-wrap:wrap; gap:8px 14px; }
.timeline-heading { align-items:center; }
.timeline-actions { display:flex; flex-wrap:wrap; gap:8px; }
.timeline-actions button { min-height:44px; }
.timeline-heading p { margin:0 0 4px; font-size:13px; color:var(--muted); }
.timeline-heading h2 { margin:0; font-size:24px; }
.timeline button { font:inherit; font-size:13px; font-weight:650; color:var(--accent-dark); background:#fff; border:1px solid var(--stroke); border-radius:7px; padding:8px 12px; cursor:pointer; }
.timeline button:hover:enabled { background:var(--accent-soft); }
.timeline button:focus-visible { outline:2px solid var(--accent); outline-offset:2px; }
.timeline button:disabled { opacity:.55; cursor:not-allowed; }
.timeline-list { list-style:none; padding:0 0 0 11px; margin:20px 0 2px; }
.timeline-list li { position:relative; border-left:2px solid var(--stroke); padding:0 0 17px 15px; }
.timeline-list li:last-child { padding-bottom:2px; }
.timeline-list li::before { content:""; position:absolute; top:5px; left:-6px; width:10px; height:10px; border-radius:50%; background:var(--accent); }
.timeline-list p,.timeline-row time,.timeline-footer span { color:var(--muted); font-size:13px; }
.timeline-list p { margin:4px 0 0; white-space:pre-wrap; }
.timeline-row strong { font-size:15px; }
.timeline-footer { justify-content:flex-end; margin-top:16px; }
.timeline-state { color:var(--muted); margin-top:18px; }
.timeline-state [role="alert"] { color:#991b1b; }
</style>
