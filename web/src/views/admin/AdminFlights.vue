<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { adminApi } from '../../api'
import type { Flight, FlightPayload } from '../../types'
import { formatDateTime } from '../../utils/format'

const list = ref<Flight[]>([])
const total = ref(0)
const page = ref(1)
const size = 10
const route = ref('')
const loading = ref(false)
const dialogVisible = ref(false)
const editingId = ref(0)
const formRef = ref<FormInstance>()
const submitting = ref(false)

const form = reactive<FlightPayload>({
  route: '',
  flight_no: '',
  airline: '',
  depart_time: '',
  arrive_time: '',
  price: 0,
  tax: 0,
  stock: 0,
  status: 1,
})

const rules: FormRules = {
  route: [{ required: true, message: '请输入航线', trigger: 'blur' }],
  flight_no: [{ required: true, message: '请输入航班号', trigger: 'blur' }],
  airline: [{ required: true, message: '请输入航空公司', trigger: 'blur' }],
  depart_time: [{ required: true, message: '请选择起飞时间', trigger: 'change' }],
  arrive_time: [{ required: true, message: '请选择到达时间', trigger: 'change' }],
}

async function load() {
  loading.value = true
  try {
    const res = await adminApi.listFlights(route.value.trim(), page.value, size)
    list.value = res.data.list
    total.value = res.data.total
  } finally {
    loading.value = false
  }
}

function resetForm() {
  editingId.value = 0
  form.route = ''
  form.flight_no = ''
  form.airline = ''
  form.depart_time = ''
  form.arrive_time = ''
  form.price = 0
  form.tax = 0
  form.stock = 0
  form.status = 1
  formRef.value?.clearValidate()
}

function openCreate() {
  resetForm()
  dialogVisible.value = true
}

function openEdit(row: Flight) {
  editingId.value = row.id
  form.route = row.route
  form.flight_no = row.flight_no
  form.airline = row.airline
  form.depart_time = row.depart_time.slice(0, 19).replace('T', ' ')
  form.arrive_time = row.arrive_time.slice(0, 19).replace('T', ' ')
  form.price = row.price
  form.tax = row.tax
  form.stock = row.stock
  form.status = row.status
  dialogVisible.value = true
}

async function submit() {
  if (!formRef.value) return
  const valid = await formRef.value.validate()
  if (!valid) return

  submitting.value = true
  try {
    if (editingId.value) {
      await adminApi.updateFlight(editingId.value, form)
      ElMessage.success('机票已更新')
    } else {
      await adminApi.createFlight(form)
      ElMessage.success('机票已新增')
    }
    dialogVisible.value = false
    load()
  } finally {
    submitting.value = false
  }
}

async function onDelete(row: Flight) {
  try {
    await ElMessageBox.confirm(`确定删除航班「${row.flight_no}」吗？`, '删除确认', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    })
  } catch {
    return
  }
  await adminApi.deleteFlight(row.id)
  ElMessage.success('已删除')
  load()
}

onMounted(load)
</script>

<template>
  <div>
    <div class="toolbar">
      <el-input v-model="route" placeholder="按航线筛选" clearable style="width: 220px" @keyup.enter="load" />
      <el-button type="primary" @click="load">查询</el-button>
      <el-button type="primary" plain @click="openCreate">新增航班</el-button>
    </div>

    <el-table v-loading="loading" :data="list" stripe>
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="flight_no" label="航班号" width="110" />
      <el-table-column prop="route" label="航线" min-width="120" />
      <el-table-column prop="airline" label="航空公司" width="120" />
      <el-table-column label="起飞" width="150">
        <template #default="{ row }">{{ formatDateTime(row.depart_time) }}</template>
      </el-table-column>
      <el-table-column label="到达" width="150">
        <template #default="{ row }">{{ formatDateTime(row.arrive_time) }}</template>
      </el-table-column>
      <el-table-column label="票价" width="100">
        <template #default="{ row }">¥{{ (row.price + row.tax).toFixed(0) }}</template>
      </el-table-column>
      <el-table-column prop="stock" label="余票" width="80" />
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'info'">{{ row.status === 1 ? '在售' : '停售' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="150" fixed="right">
        <template #default="{ row }">
          <el-button size="small" @click="openEdit(row)">编辑</el-button>
          <el-button size="small" type="danger" plain @click="onDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <div v-if="total > size" class="pager">
      <el-pagination v-model:current-page="page" :page-size="size" :total="total" layout="prev, pager, next" background @current-change="load" />
    </div>

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑航班' : '新增航班'" width="560px" :close-on-click-modal="false">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
        <el-form-item label="航线" prop="route">
          <el-input v-model="form.route" placeholder="如：北京-成都" />
        </el-form-item>
        <el-form-item label="航班号" prop="flight_no">
          <el-input v-model="form.flight_no" />
        </el-form-item>
        <el-form-item label="航空公司" prop="airline">
          <el-input v-model="form.airline" />
        </el-form-item>
        <el-form-item label="起飞时间" prop="depart_time">
          <el-date-picker v-model="form.depart_time" type="datetime" value-format="YYYY-MM-DD HH:mm:ss" placeholder="选择时间" style="width: 100%" />
        </el-form-item>
        <el-form-item label="到达时间" prop="arrive_time">
          <el-date-picker v-model="form.arrive_time" type="datetime" value-format="YYYY-MM-DD HH:mm:ss" placeholder="选择时间" style="width: 100%" />
        </el-form-item>
        <el-form-item label="票价" prop="price">
          <el-input-number v-model="form.price" :min="0" :precision="2" :step="10" style="width: 180px" />
        </el-form-item>
        <el-form-item label="税费" prop="tax">
          <el-input-number v-model="form.tax" :min="0" :precision="2" :step="5" style="width: 180px" />
        </el-form-item>
        <el-form-item label="余票" prop="stock">
          <el-input-number v-model="form.stock" :min="0" :step="10" style="width: 180px" />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-switch v-model="form.status" :active-value="1" :inactive-value="0" active-text="在售" inactive-text="停售" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.toolbar {
  display: flex;
  gap: 8px;
  margin-bottom: 16px;
}

.pager {
  display: flex;
  justify-content: center;
  margin-top: 20px;
}
</style>