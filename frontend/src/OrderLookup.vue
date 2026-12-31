<script setup>
import { ref, watch, useId } from 'vue'
import { t } from './i18n.js'

const props = defineProps({ value:String, busy:Boolean, renewal:Boolean })
const emit = defineEmits(['search'])
const field = useId()
const draft = ref(''), invalid = ref(false)
watch(() => props.value, value => { draft.value = value || ''; invalid.value = false }, {immediate:true})
function submit() {
  if (props.busy) return
  const value = draft.value.trim().replace(/^#/, '').replace(/^0+(?=\d)/, '')
  invalid.value = !!draft.value.trim() && (!/^[1-9]\d{0,18}$/.test(value) || (value.length === 19 && value > '9223372036854775807'))
  if (invalid.value) return
  draft.value = value
  emit('search', value)
}
function reset() {
  draft.value = ''; invalid.value = false
  emit('search','')
}
</script>

<template>
  <form class="order-lookup" novalidate @submit.prevent="submit">
    <div class="form-group">
      <label :for="field">{{ renewal ? t('按续租申请号查找') : t('按工单号查找') }}</label>
      <input :id="field" v-model="draft" inputmode="numeric" maxlength="21" placeholder="#123" class="flat-input"
        :aria-invalid="invalid" :aria-describedby="invalid ? field + '-error' : undefined" :disabled="busy" @input="invalid = false">
      <p v-if="invalid" :id="field + '-error'" role="alert" class="form-hint lookup-error">{{ renewal ? t('请输入有效的正整数编号') : t('请输入有效的正整数工单号') }}</p>
    </div>
    <button type="submit" class="cancel-btn" :disabled="busy">{{ t('查找') }}</button>
    <button v-if="value || draft" type="button" class="cancel-btn" :disabled="busy" @click="reset">{{ renewal ? t('清除编号') : t('清除工单号') }}</button>
  </form>
</template>
