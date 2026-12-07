<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { adminApi } from '../../api'
import type { Scenery, SceneryPayload } from '../../types'

const list = ref<Scenery[]>([])
const total = ref(0)
const page = ref(1)
const size = 10
const loading = ref(false)
const dialogVisible = ref(false)
const editingId = ref(0)
const formRef = ref<FormInstance>()
const submitting = ref(false)

const form = reactive<SceneryPayload>({
  name: '',
  location: '',
  description: '',
  cover_url: '',
  price: 0,
  stock: 0,
  status: 1,
})

const rules: FormRules = {
  name: [{ required: true, message: '请输入景点名称', trigger: 'blur' }],
  cover_url: [{ required: true, message: '请填写封面图路径', trigger: 'blur' }],
}

async function load() {
  loading.value = true
  try {
    const res = await adminApi.listScenery(page.value, size)
    list.value = res.data.list
    total.value = res.data.total
  } finally {
    loading.value = false
  }
}

function resetForm() {
  editingId.value = 0
  form.name = ''
  form.location = ''
  form.description = ''
  form.cover_url = ''
  form.price = 0
  form.stock = 0
  form.status = 1
  formRef.value?.clearValidate()
}

function openCreate() {
  resetForm()
  dialogVisible.value = true
}

function openEdit(row: Scenery) {
  editingId.value = row.id
  form.name = row.name
  form.location = row.location
  form.description = row.description
  form.cover_url = row.cover_url
  form.price = row.price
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
      await adminApi.updateScenery(editingId.value, form)
      ElMessage.success('景点已更新')
    } else {
      await adminApi.createScenery(form)
      ElMessage.success('景点已新增')
    }
    dialogVisible.value = false
    load()
  } finally {
    submitting.value = false
  }
}

async function onDelete(row: Scenery) {
  try {
    await ElMessageBox.confirm(`确定删除景点「${row.name}」吗？`, '删除确认', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    })
  } catch {
    return
  }
  await adminApi.deleteScenery(row.id)
  ElMessage.success('已删除')
  load()
}

onMounted(load)
</script>

<template>
  <div>
    <div class="toolbar">
      <el-button type="primary" @click="openCreate">新增景点</el-button>
    </div>

    <el-table v-loading="loading" :data="list" stripe>
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="name" label="景点名称" min-width="160" />
      <el-table-column prop="location" label="所在地" width="120" />
      <el-table-column label="价格" width="100">
        <template #default="{ row }">¥{{ row.price.toFixed(2) }}</template>
      </el-table-column>
      <el-table-column prop="stock" label="库存" width="90" />
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'info'">{{ row.status === 1 ? '上架' : '下架' }}</el-tag>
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

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑景点' : '新增景点'" width="560px" :close-on-click-modal="false">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
        <el-form-item label="景点名称" prop="name">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="所在地" prop="location">
          <el-input v-model="form.location" />
        </el-form-item>
        <el-form-item label="封面图路径" prop="cover_url">
          <el-input v-model="form.cover_url" placeholder="/images/scenery/s1.jpg" />
        </el-form-item>
        <el-form-item label="景点介绍" prop="description">
          <el-input v-model="form.description" type="textarea" :rows="3" />
        </el-form-item>
        <el-form-item label="价格" prop="price">
          <el-input-number v-model="form.price" :min="0" :precision="2" :step="10" style="width: 180px" />
        </el-form-item>
        <el-form-item label="库存" prop="stock">
          <el-input-number v-model="form.stock" :min="0" :step="10" style="width: 180px" />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-switch v-model="form.status" :active-value="1" :inactive-value="0" active-text="上架" inactive-text="下架" />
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
  margin-bottom: 16px;
}

.pager {
  display: flex;
  justify-content: center;
  margin-top: 20px;
}
</style>