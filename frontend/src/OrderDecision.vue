<script setup>
import { computed, onMounted, ref } from 'vue'
import { t } from './i18n.js'

const props = defineProps({ order:{type:Object,required:true}, mode:String, busy:Boolean, error:String })
const emit = defineEmits(['close','decide'])
const dialog = ref(null), reason = ref(''), reclaimed = ref(false)
const isRenewal = computed(() => props.mode === 'renew-approve' || props.mode === 'renew-reject')
const needsReason = computed(() => props.mode === 'reject' || props.mode === 'renew-reject')
const actions = {
  reject: ['驳回申请', '确认驳回'],
  complete: ['回收确认', '释放库存并结单'],
  'renew-approve': ['批准续租', '确认批准续租'],
  'renew-reject': ['拒绝续租', '确认拒绝续租'],
}
onMounted(() => dialog.value.showModal())
function submit() {
  if (props.busy) return
  if (needsReason.value && reason.value.trim()) emit('decide',{status:'Rejected',reason:reason.value.trim()})
  if (props.mode === 'renew-approve') emit('decide',{status:'Approved'})
  if (props.mode === 'complete' && reclaimed.value) emit('decide',{status:'Completed'})
}
</script>

<template>
  <dialog ref="dialog" class="modal-content decision-dialog" aria-labelledby="decision-title" @close="emit('close')" @cancel="busy && $event.preventDefault()">
    <form class="studio-body" @submit.prevent="submit">
      <header class="studio-heading">
        <p class="market-eyebrow">{{ t(isRenewal ? '原工单 #' : '工单 #') }}{{ isRenewal ? order.application_id : order.id }}</p>
        <h2 id="decision-title">{{ t(actions[mode][0]) }}</h2>
        <p>{{ order.server_name }}</p>
      </header>
      <p v-if="error" role="alert" class="message-error">{{ error }}</p>
      <p v-if="isRenewal">{{ t('锁定报价：{months} 个月，共 ¥{total}', { months: order.months, total: order.quoted_total }) }}</p>
      <div v-if="needsReason" class="form-group">
        <label for="decision-reason">{{ t('请填写让申请人看到的拒绝原因') }}</label>
        <textarea autofocus id="decision-reason" class="flat-input" v-model="reason" required maxlength="500" rows="3" :disabled="busy"></textarea>
      </div>
      <p v-else-if="mode === 'renew-approve'">{{ t('批准只延长现有租期，同一台机器不会再扣一份库存。') }}</p>
      <template v-else>
        <p>{{ t('请先确认实际资源已回收。结单后库存会释放，交付说明会清除。') }}</p>
        <label class="decision-check"><input type="checkbox" v-model="reclaimed" :disabled="busy"> {{ t('我已确认实际资源已回收') }}</label>
      </template>
      <footer class="studio-actions">
        <button type="button" class="cancel-btn" :autofocus="!needsReason" :disabled="busy" @click="dialog.close()">{{ t('取消') }}</button>
        <button type="submit" :class="mode === 'renew-approve' ? 'submit-btn' : 'btn-reject'" :disabled="busy || (needsReason && !reason.trim()) || (mode === 'complete' && !reclaimed)">{{ t(actions[mode][1]) }}</button>
      </footer>
    </form>
  </dialog>
</template>
