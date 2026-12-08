<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { newsApi, sceneryApi } from '../api'
import type { News, Scenery } from '../types'
import SceneryCard from '../components/SceneryCard.vue'
import NewsCard from '../components/NewsCard.vue'

const router = useRouter()
const sceneryList = ref<Scenery[]>([])
const newsList = ref<News[]>([])
const keyword = ref('')
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const [sceneryRes, newsRes] = await Promise.all([
      sceneryApi.list(1, 8),
      newsApi.list(1, 4),
    ])
    sceneryList.value = sceneryRes.data.list
    newsList.value = newsRes.data.list
  } finally {
    loading.value = false
  }
}

function onSearch() {
  const kw = keyword.value.trim()
  if (!kw) return
  router.push({ path: '/search', query: { kw } })
}

onMounted(load)
</script>

<template>
  <div>
    <section class="hero">
      <div class="hero-inner">
        <h1>璞安景旅行</h1>
        <p>景点门票 · 机票预订 · 旅游资讯，一站式轻松出行</p>
        <div class="hero-search">
          <el-input v-model="keyword" size="large" placeholder="搜索目的地、景点或资讯" clearable @keyup.enter="onSearch">
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
          <el-button type="primary" size="large" @click="onSearch">搜索</el-button>
        </div>
        <div class="hero-actions">
          <el-button type="primary" size="large" @click="router.push('/scenery')">预订景点门票</el-button>
          <el-button size="large" @click="router.push('/flights')">查询机票</el-button>
        </div>
      </div>
    </section>

    <div class="page-container">
      <section>
        <div class="section-title">
          <h2>热门景点</h2>
          <RouterLink class="more-link" to="/scenery">查看全部 →</RouterLink>
        </div>
        <div v-loading="loading" class="scenery-grid">
          <SceneryCard v-for="item in sceneryList" :key="item.id" :scenery="item" />
        </div>
      </section>

      <section class="feature-strip">
        <div class="feature-item">
          <el-icon><Tickets /></el-icon>
          <div>
            <p class="feature-title">景点门票</p>
            <p class="feature-desc">热门景区在线预订</p>
          </div>
        </div>
        <div class="feature-item">
          <el-icon><Promotion /></el-icon>
          <div>
            <p class="feature-title">特价机票</p>
            <p class="feature-desc">覆盖国内主要航线</p>
          </div>
        </div>
        <div class="feature-item">
          <el-icon><ChatDotRound /></el-icon>
          <div>
            <p class="feature-title">游客留言</p>
            <p class="feature-desc">分享真实出行体验</p>
          </div>
        </div>
      </section>

      <section>
        <div class="section-title">
          <h2>旅游资讯</h2>
          <RouterLink class="more-link" to="/news">查看全部 →</RouterLink>
        </div>
        <div class="news-list">
          <NewsCard v-for="item in newsList" :key="item.id" :news="item" />
        </div>
      </section>
    </div>
  </div>
</template>

<style scoped>
.hero {
  background:
    linear-gradient(135deg, rgba(11, 92, 82, 0.82), rgba(14, 159, 143, 0.6)),
    url('/images/hero.jpg?v=20261208') center / cover no-repeat;
  color: #fff;
}

.hero-inner {
  max-width: 1200px;
  margin: 0 auto;
  padding: 96px 16px;
  text-align: center;
}

.hero h1 {
  margin: 0 0 12px;
  font-size: 44px;
  letter-spacing: 4px;
}

.hero p {
  margin: 0 0 28px;
  font-size: 18px;
  opacity: 0.92;
}

.hero-search {
  display: flex;
  gap: 12px;
  max-width: 560px;
  margin: 0 auto 20px;
}

.hero-search .el-input {
  flex: 1;
}

.hero-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
}

.scenery-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
  min-height: 200px;
}

.news-list {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 20px;
}

.feature-strip {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 20px;
  margin: 48px 0;
}

.feature-item {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 24px;
  border-radius: 14px;
  background: #fff;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.06);
}

.feature-item .el-icon {
  font-size: 34px;
  color: var(--brand);
}

.feature-title {
  margin: 0;
  font-size: 16px;
  font-weight: 700;
  color: var(--ink);
}

.feature-desc {
  margin: 4px 0 0;
  font-size: 13px;
  color: var(--muted);
}

@media (max-width: 900px) {
  .scenery-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .news-list,
  .feature-strip {
    grid-template-columns: 1fr;
  }
}
</style>