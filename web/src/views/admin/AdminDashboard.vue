<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { adminApi } from '../../api'

const loading = ref(false)
const stats = ref([
  { key: 'scenery', label: '景点总数', value: 0, icon: 'Location', color: '#0e9f8f', path: '/admin/scenery' },
  { key: 'flights', label: '航班总数', value: 0, icon: 'Promotion', color: '#3b82f6', path: '/admin/flights' },
  { key: 'news', label: '资讯总数', value: 0, icon: 'Document', color: '#f59e0b', path: '/admin/news' },
  { key: 'orders', label: '订单总数', value: 0, icon: 'Tickets', color: '#8b5cf6', path: '/admin/orders' },
  { key: 'feedback', label: '留言总数', value: 0, icon: 'ChatDotRound', color: '#ef4444', path: '/admin/feedback' },
])

async function load() {
  loading.value = true
  try {
    const [scenery, flights, news, orders, feedback] = await Promise.all([
      adminApi.listScenery(1, 1),
      adminApi.listFlights('', 1, 1),
      adminApi.listNews(1, 1),
      adminApi.listOrders(1, 1),
      adminApi.listFeedback(1, 1),
    ])
    stats.value[0].value = scenery.data.total
    stats.value[1].value = flights.data.total
    stats.value[2].value = news.data.total
    stats.value[3].value = orders.data.total
    stats.value[4].value = feedback.data.total
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div v-loading="loading">
    <div class="stat-grid">
      <RouterLink v-for="item in stats" :key="item.key" :to="item.path" class="stat-card">
        <el-icon class="stat-icon" :style="{ color: item.color }">
          <component :is="item.icon" />
        </el-icon>
        <div>
          <p class="stat-value">{{ item.value }}</p>
          <p class="stat-label">{{ item.label }}</p>
        </div>
      </RouterLink>
    </div>

    <el-card class="welcome-card" shadow="never">
      <h3>欢迎使用璞安景管理后台</h3>
      <p>在这里可以管理景点门票、机票、旅游资讯、订单与留言。左侧菜单切换功能模块，数据修改后会即时同步到前台。</p>
    </el-card>
  </div>
</template>

<style scoped>
.stat-grid {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 16px;
  margin-bottom: 24px;
}

.stat-card {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 20px;
  background: #fff;
  border-radius: 14px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.06);
  transition: transform 0.2s ease;
}

.stat-card:hover {
  transform: translateY(-3px);
}

.stat-icon {
  font-size: 30px;
}

.stat-value {
  margin: 0;
  font-size: 24px;
  font-weight: 700;
  color: var(--ink);
}

.stat-label {
  margin: 2px 0 0;
  font-size: 13px;
  color: var(--muted);
}

.welcome-card h3 {
  margin: 0 0 8px;
}

.welcome-card p {
  margin: 0;
  line-height: 1.8;
  color: var(--muted);
}

@media (max-width: 1100px) {
  .stat-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>