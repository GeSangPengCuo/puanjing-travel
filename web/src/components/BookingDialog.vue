<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { orderApi } from '../api'
import type { OrderCreatePayload } from '../types'

const props = defineProps<{
  modelValue: boolean
  orderType: number
  itemId: number
  itemName: string
  amount: number
  stock: number
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'success'): void
}>()

const visible = ref(false)
const formRef = ref<FormInstance>()
const submitting = ref(false)

const form = reactive({
  traveler_name: '',
  phone: '',
  id_card: '',
  travel_date: '',
  remark: '',
})

const rules: FormRules = {
  traveler_name: [{ required: true, message: '请填写出行人姓名', trigger: 'blur' }],
  phone: [
    { required: true, message: '请填写手机号', trigger: 'blur' },
    { pattern: /^1\d{10}$/, message: '手机号格式不正确', trigger: 'blur' },
  ],
  travel_date: [{ required: true, message: '请选择出行日期', trigger: 'change' }],
}

watch(
  () => props.modelValue,
  (val) => {
    visible.value = val
    if (val) {
      form.traveler_name = ''
      form.phone = ''
      form.id_card = ''
      form.travel_date = ''
      form.remark = ''
      formRef.value?.clearValidate()
    }
  },
)

watch(visible, (val) => emit('update:modelValue', val))

function disabledDate(date: Date): boolean {
  return date.getTime() < Date.now() - 86400000
}

async function submit() {
  if (!formRef.value) return
  const valid = await formRef.value.validate()
  if (!valid) return

  submitting.value = true
  try {
    const payload: OrderCreatePayload = {
      order_type: props.orderType,
      item_id: props.itemId,
      item_name: props.itemName,
      traveler_name: form.traveler_name,
      id_card: form.id_card,
      phone: form.phone,
      travel_date: form.travel_date,
      remark: form.remark,
      order_token: crypto.randomUUID(),
    }
    const res = await orderApi.create(payload)
    ElMessage.success(`预订成功，订单号：${res.data.order_no}`)
    emit('success')
    visible.value = false
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <el-dialog
    v-model="visible"
    :title="`预订 ${itemName}`"
    width="520px"
    :close-on-click-modal="false"
  >
    <div class="booking-tip">
      <span>单价：¥{{ amount.toFixed(2) }}</span>
      <span>剩余库存：{{ stock }}</span>
    </div>
    <el-form ref="formRef" :model="form" :rules="rules" label-width="96px">
      <el-form-item label="出行人" prop="traveler_name">
        <el-input v-model="form.traveler_name" placeholder="请填写真实姓名" />
      </el-form-item>
      <el-form-item label="手机号" prop="phone">
        <el-input v-model="form.phone" maxlength="11" placeholder="用于接收预订信息" />
      </el-form-item>
      <el-form-item label="身份证号" prop="id_card">
        <el-input v-model="form.id_card" maxlength="18" placeholder="选填，出行人身份证号" />
      </el-form-item>
      <el-form-item label="出行日期" prop="travel_date">
        <el-date-picker
          v-model="form.travel_date"
          type="date"
          value-format="YYYY-MM-DD"
          placeholder="请选择日期"
          style="width: 100%"
          :disabled-date="disabledDate"
        />
      </el-form-item>
      <el-form-item label="备注" prop="remark">
        <el-input v-model="form.remark" type="textarea" :rows="2" placeholder="选填，如靠窗座位等" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button type="primary" :loading="submitting" @click="submit">确认预订</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.booking-tip {
  display: flex;
  justify-content: space-between;
  padding: 12px 16px;
  margin-bottom: 16px;
  border-radius: 10px;
  background: #e6f4f1;
  color: var(--brand-dark);
  font-weight: 600;
}
</style>