<script setup>
import { t, monthsText, language } from './i18n.js'
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

const props = defineProps({ order: { type: Object, required: true } })
const emit = defineEmits(['close'])
const dialog = ref(null)
const currency = new Intl.NumberFormat('zh-CN', { style: 'currency', currency: 'CNY', currencyDisplay: 'narrowSymbol' })
const date = computed(() => {
  const recorded = new Date(props.order.created_at)
  return props.order.created_at && Number.isFinite(+recorded) ? new Intl.DateTimeFormat(language.value, { dateStyle: 'long' }).format(recorded) : t('未记录')
})
const specs = computed(() => {
  const s = props.order.hardware_snapshot
  if (!s) return []
  return [
    ['GPU', s.gpu && (s.gpu_count ? s.gpu_count + ' × ' : '') + s.gpu],
    [t('单卡显存'), s.vram_gb && s.vram_gb + t(' GB / 卡')],
    ['CPU', s.cpu], [t('内存'), s.memory], [t('存储'), s.storage],
    [t('网络'), s.bandwidth], [t('机房地区'), s.region],
  ].filter(([,value]) => value)
})
const money = value => currency.format(value).replace('￥', '¥')
let pageStyle
onMounted(() => {
  // A named page on a top-layer dialog is ignored by some print engines.
  // Set the unnamed page while this preview is open and remove it on close.
  pageStyle = document.createElement('style')
  pageStyle.textContent = '@page { size: A4 portrait; margin: 16mm; }'
  document.head.append(pageStyle)
  dialog.value.showModal()
  document.body.classList.add('rental-quote-open')
})
onBeforeUnmount(() => {
  pageStyle?.remove()
  document.body.classList.remove('rental-quote-open')
})
const printQuote = () => window.print()
</script>

<template>
  <dialog ref="dialog" class="quote-dialog" aria-labelledby="quote-title" @close="emit('close')">
    <div class="quote-actions" :aria-label="t('报价单操作')">
      <span>{{ t('打印时可选择「另存为 PDF」') }}</span>
      <button type="button" autofocus @click="dialog.close()">{{ t('关闭') }}</button>
      <button type="button" class="quote-print" @click="printQuote">{{ t('打印 / 存为 PDF') }}</button>
    </div>
    <article class="quote-paper">
      <header class="quote-heading">
        <div><p class="quote-kicker">RENTAL SYSTEM / QUOTE</p><h2 id="quote-title">{{ t('算力租赁报价单') }}</h2></div>
        <dl><div><dt>{{ t('工单') }}</dt><dd>#{{ order.id }}</dd></div><div><dt>{{ t('申请日期') }}</dt><dd>{{ date }}</dd></div></dl>
      </header>
      <section class="quote-details" :aria-label="t('租金报价')">
        <p>{{ t('本单展示申请时锁定的价格，不随租赁大厅调价而变。') }}</p>
        <dl>
          <div><dt>{{ t('申请机型') }}</dt><dd>{{ order.server_name || t('未记录') }}</dd></div>
          <div><dt>{{ t('整机月租') }}</dt><dd>{{ money(order.price_cents / 100) }} {{ t('/ 台 / 月') }}</dd></div>
          <div><dt>{{ t('申请租期') }}</dt><dd>{{ monthsText(order.duration_months) }}</dd></div>
          <div class="quote-total"><dt>{{ t('租金合计') }}</dt><dd>{{ money(order.quoted_total) }}</dd></div>
        </dl>
      </section>
      <section v-if="specs.length" class="quote-hardware" :aria-label="t('申请时硬件配置')">
        <h3>{{ t('申请时硬件配置') }}</h3>
        <dl><div v-for="[label, value] in specs" :key="label"><dt>{{ label }}</dt><dd>{{ value }}</dd></div></dl>
      </section>
      <p v-else-if="!order.hardware_snapshot" class="quote-legacy">{{ t('该工单未保存历史硬件配置，未用当前目录规格补填。') }}</p>
      <footer>{{ t('仅为原申请的租金报价，不包含续租，不代表已付款、已交付或当前可用。') }}</footer>
    </article>
  </dialog>
</template>

<style scoped>
.quote-dialog { box-sizing:border-box; width:min(740px, calc(100% - 24px)); max-height:88dvh; margin:auto; padding:0; border:1px solid var(--stroke); border-radius:14px; color:var(--ink); background:#fff; box-shadow:0 18px 54px #10271c24; font-family:inherit; overflow-wrap:anywhere; }
.quote-dialog::backdrop { background:#142b22a0; }
.quote-actions { display:flex; justify-content:flex-end; align-items:center; gap:8px; flex-wrap:wrap; padding:12px 16px; background:var(--soft); border-bottom:1px solid var(--stroke); }
.quote-actions span { margin-right:auto; color:var(--muted); font-size:13px; }
.quote-actions button { font:inherit; font-size:.875rem; font-weight:650; cursor:pointer; padding:8px 11px; background:#fff; color:var(--accent-dark); border:1px solid var(--stroke); border-radius:7px; }
.quote-actions button:focus-visible { outline:2px solid var(--accent); outline-offset:2px; }
.quote-actions .quote-print { background:var(--accent); border-color:var(--accent); color:#fff; }
.quote-paper { padding:clamp(18px, 5vw, 40px); }
.quote-heading { display:flex; justify-content:space-between; align-items:flex-start; gap:12px 25px; flex-wrap:wrap; padding-bottom:18px; border-bottom:2px solid var(--accent); }
.quote-kicker { color:var(--accent); margin:0; font:650 11px/1.5 ui-monospace,monospace; letter-spacing:.12em; }
.quote-heading h2 { margin:7px 0 0; font-size:clamp(23px,4vw,35px); }
.quote-heading dl { color:#33435c; font-size:13px; margin:4px 0 0; }
.quote-heading dl div { display:flex; gap:10px; justify-content:space-between; margin:0 0 5px; }
.quote-heading dd,.quote-details dd { margin:0; }
.quote-details p,.quote-paper footer { font-size:13px; color:var(--muted); }
.quote-details dl { margin:12px 0 18px; }
.quote-details dl div { display:grid; grid-template-columns:90px minmax(0,1fr); gap:10px; padding:11px 10px; border-bottom:1px solid var(--stroke); }
.quote-details dt { color:#41516b; }
.quote-details dd { font-weight:650; }
.quote-details .quote-total { background:var(--accent-soft); color:var(--accent-dark); font-size:1.12rem; padding-top:14px; padding-bottom:14px; }
.quote-hardware h3 { margin:6px 0 9px; font-size:16px; }
.quote-hardware dl { display:grid; grid-template-columns:repeat(2,minmax(0,1fr)); column-gap:16px; margin:0; }
.quote-hardware dl div { display:grid; grid-template-columns:68px minmax(0,1fr); gap:5px; padding:6px 0; border-bottom:1px solid var(--stroke); font-size:13px; }
.quote-hardware dd { margin:0; font-weight:650; }
.quote-hardware dt,.quote-legacy { color:var(--muted); }
.quote-legacy { font-size:13px; }
.quote-paper footer { margin-top:23px; line-height:1.6; }
@media screen and (max-width:520px) { .quote-actions span { flex:1 1 100%; } .quote-hardware dl { grid-template-columns:minmax(0,1fr); } }
@media print {
  .quote-dialog[open] { display:block; position:static; width:auto; height:auto; max-width:none; max-height:none; margin:0; padding:0; overflow:visible; border:0; border-radius:0; box-shadow:none; color:#151c28; }
  .quote-dialog::backdrop { display:none; }
  .quote-actions { display:none; }
  .quote-paper { padding:0; }
  .quote-heading h2 { font-size:24pt; }
  .quote-heading, .quote-details dl div, .quote-hardware dl div, .quote-paper footer { break-inside:avoid; }
  .quote-details .quote-total { border-bottom:2px solid var(--accent); }
}
</style>

<style>
@media print {
  body.rental-quote-open { margin:0 !important; padding:0 !important; }
  body.rental-quote-open > :not(dialog.quote-dialog[open]) { display:none !important; }
}
</style>
