<script setup>
import { onMounted, ref } from 'vue'
import { t } from './i18n.js'

const props = defineProps({ order:{type:Object,required:true}, mode:String, busy:Boolean, error:String })
const emit = defineEmits(['close','decide'])
const dialog = ref(null), reason = ref(''), reclaimed = ref(false)
onMounted(() => dialog.value.showModal())
function submit() {
  if (props.busy) return
  if (props.mode === 'reject' && reason.value.trim()) emit('decide',{status:'Rejected',reason:reason.value.trim()})
  if (props.mode === 'complete' && reclaimed.value) emit('decide',{status:'Completed'})
}
</script>

<template>
  <dialog ref="dialog" class="modal-content decision-dialog" aria-labelledby="decision-title" @close="emit('close')" @cancel="busy && $event.preventDefault()">
    <form class="studio-body" @submit.prevent="submit">
      <header class="studio-heading">
        <p class="market-eyebrow">{{ t('工单 #') }}{{ order.id }}</p>
        <h2 id="decision-title">{{ mode === 'reject' ? t('驳回申请') : t('回收确认') }}</h2>
        <p>{{ order.server_name }}</p>
      </header>
      <p v-if="error" role="alert" class="message-error">{{ error }}</p>
      <div v-if="mode === 'reject'" class="form-group">
        <label for="decision-reason">{{ t('请填写让申请人看到的拒绝原因') }}</label>
        <textarea autofocus id="decision-reason" class="flat-input" v-model="reason" required maxlength="500" rows="3" :disabled="busy"></textarea>
      </div>
      <template v-else>
        <p>{{ t('请先确认实际资源已回收。结单后库存会释放，交付说明会清除。') }}</p>
        <label class="decision-check"><input type="checkbox" v-model="reclaimed" :disabled="busy"> {{ t('我已确认实际资源已回收') }}</label>
      </template>
      <footer class="studio-actions">
        <button type="button" class="cancel-btn" :autofocus="mode === 'complete'" :disabled="busy" @click="dialog.close()">{{ t('取消') }}</button>
        <button type="submit" class="btn-reject" :disabled="busy || (mode === 'reject' ? !reason.trim() : !reclaimed)">{{ mode === 'reject' ? t('确认驳回') : t('释放库存并结单') }}</button>
      </footer>
    </form>
  </dialog>
</template>
