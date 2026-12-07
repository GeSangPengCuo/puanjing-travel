<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { sceneryApi } from '../api'
import type { Scenery } from '../types'
import { useUserStore } from '../stores/user'
import BookingDialog from '../components/BookingDialog.vue'

const route = useRoute()
const router = useRouter()
const store = useUserStore()
const scenery = ref<Scenery | null>(null)
const loading = ref(false)
const bookingVisible = ref(false)

async function load() {
  loading.value = true
  try {
    const id = Number(route.params.id)
    const res = await sceneryApi.detail(id)
    scenery.value = res.data
  } finally {
    loading.value = false
  }
}

function onBook() {
  if (!store.isLoggedIn) {
    ElMessage.warning('请先登录后再预订')
    router.push({ path: '/login', query: { redirect: route.fullPath } })
    return
  }
  bookingVisible.value = true
}

onMounted(load)
</script>

<template>
  <div class="page-container">
    <div v-loading="loading">
      <template v-if="scenery">
        <el-breadcrumb separator="/" class="breadcrumb">
          <el-breadcrumb-item :to="{ path: '/' }">首页</el-breadcrumb-item>
          <el-breadcrumb-item :to="{ path: '/scenery' }">景点门票</el-breadcrumb-item>
          <el-breadcrumb-item>{{ scenery.name }}</el-breadcrumb-item>
        </el-breadcrumb>

        <div class="detail-card">
          <div class="cover">
            <img :src="scenery.cover_url" :alt="scenery.name" />
          </div>
          <div class="info">
            <h1>{{ scenery.name }}</h1>
            <p class="location">
              <el-icon><Location /></el-icon>
              {{ scenery.location }}
            </p>
            <div class="price-box">
              <span class="price">{{ scenery.price === 0 ? '免费' : `¥${scenery.price}` }}</span>
              <span class="stock">剩余库存：{{ scenery.stock }}</span>
            </div>
            <el-button
              type="primary"
              size="large"
              :disabled="scenery.stock <= 0"
              @click="onBook"
            >
              {{ scenery.stock <= 0 ? '已售罄' : '立即预订' }}
            </el-button>
          </div>
        </div>

        <div class="desc-card">
          <h2>景点介绍</h2>
          <p>{{ scenery.description }}</p>
        </div>

        <BookingDialog
          v-model="bookingVisible"
          :order-type="2"
          :item-id="scenery.id"
          :item-name="scenery.name"
          :amount="scenery.price"
          :stock="scenery.stock"
          @success="load"
        />
      </template>
      <div v-else-if="!loading" class="empty-block">景点不存在或已下架</div>
    </div>
  </div>
</template>

<style scoped>
.breadcrumb {
  margin-bottom: 20px;
}

.detail-card {
  display: grid;
  grid-template-columns: 1.2fr 1fr;
  gap: 32px;
  padding: 24px;
  background: #fff;
  border-radius: 16px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.06);
}

.cover {
  border-radius: 12px;
  overflow: hidden;
}

.cover img {
  width: 100%;
  height: 360px;
  object-fit: cover;
}

.info {
  display: flex;
  flex-direction: column;
}

.info h1 {
  margin: 0 0 12px;
  font-size: 30px;
}

.location {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--muted);
}

.price-box {
  display: flex;
  align-items: baseline;
  gap: 16px;
  margin: 32px 0;
}

.price {
  font-size: 34px;
  font-weight: 700;
  color: #e8590c;
}

.stock {
  color: var(--muted);
  font-size: 14px;
}

.desc-card {
  margin-top: 20px;
  padding: 24px;
  background: #fff;
  border-radius: 16px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.06);
}

.desc-card h2 {
  margin: 0 0 12px;
  font-size: 20px;
}

.desc-card p {
  margin: 0;
  line-height: 1.9;
  color: #374151;
}

@media (max-width: 900px) {
  .detail-card {
    grid-template-columns: 1fr;
  }

  .cover img {
    height: 240px;
  }
}
</style>