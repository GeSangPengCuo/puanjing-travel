<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { feedbackApi } from '../api'
import type { Feedback } from '../types'
import { useUserStore } from '../stores/user'
import { formatDateTime } from '../utils/format'

const store = useUserStore()
const list = ref<Feedback[]>([])
const total = ref(0)
const page = ref(1)
const size = 10
const loading = ref(false)
const formRef = ref<FormInstance>()
const submitting = ref(false)

const form = reactive({ nickname: '', content: '' })

const rules: FormRules = {
  nickname: [{ required: true, message: '请输入昵称', trigger: 'blur' }],
  content: [
    { required: true, message: '请输入留言内容', trigger: 'blur' },
    { max: 1000, message: '留言内容不能超过 1000 字', trigger: 'blur' },
  ],
}

async function load() {
  loading.value = true
  try {
    const res = await feedbackApi.list(page.value, size)
    list.value = res.data.list
    total.value = res.data.total
  } finally {
    loading.value = false
  }
}

async function submit() {
  if (!formRef.value) return
  const valid = await formRef.value.validate()
  if (!valid) return

  submitting.value = true
  try {
    await feedbackApi.submit({ nickname: form.nickname, content: form.content })
    ElMessage.success('留言提交成功')
    form.content = ''
    page.value = 1
    load()
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  if (store.isLoggedIn && !form.nickname) {
    form.nickname = store.user?.nickname || ''
  }
  load()
})
</script>

<template>
  <div class="page-container">
    <div class="feedback-layout">
      <div class="submit-card">
        <h2>给我留言</h2>
        <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
          <el-form-item label="昵称" prop="nickname">
            <el-input v-model="form.nickname" placeholder="请输入昵称" />
          </el-form-item>
          <el-form-item label="留言内容" prop="content">
            <el-input v-model="form.content" type="textarea" :rows="5" maxlength="1000" show-word-limit placeholder="分享你的出行体验或建议" />
          </el-form-item>
          <el-button type="primary" :loading="submitting" @click="submit">提交留言</el-button>
        </el-form>
      </div>

      <div class="list-card">
        <div class="section-title">
          <h2>游客留言</h2>
          <span class="sub-tip">共 {{ total }} 条</span>
        </div>
        <div v-loading="loading">
          <div v-for="item in list" :key="item.id" class="feedback-item">
            <div class="feedback-head">
              <span class="nickname">{{ item.nickname }}</span>
              <span class="time">{{ formatDateTime(item.create_time) }}</span>
            </div>
            <p class="content">{{ item.content }}</p>
          </div>
          <div v-if="!loading && list.length === 0" class="empty-block">暂无留言，快来抢沙发</div>
        </div>
        <div v-if="total > size" class="pager">
          <el-pagination
            v-model:current-page="page"
            :page-size="size"
            :total="total"
            layout="prev, pager, next"
            background
            @current-change="load"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.feedback-layout {
  display: grid;
  grid-template-columns: 360px 1fr;
  gap: 24px;
  align-items: start;
}

.submit-card,
.list-card {
  background: #fff;
  border-radius: 16px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.06);
  padding: 24px;
}

.submit-card h2 {
  margin: 0 0 16px;
  font-size: 20px;
}

.sub-tip {
  color: var(--muted);
  font-size: 14px;
}

.feedback-item {
  padding: 16px 0;
  border-bottom: 1px solid var(--line);
}

.feedback-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.nickname {
  font-weight: 600;
  color: var(--brand-dark);
}

.time {
  font-size: 12px;
  color: #9ca3af;
}

.content {
  margin: 8px 0 0;
  line-height: 1.7;
  color: #374151;
}

.pager {
  display: flex;
  justify-content: center;
  margin-top: 24px;
}

@media (max-width: 900px) {
  .feedback-layout {
    grid-template-columns: 1fr;
  }
}
</style>