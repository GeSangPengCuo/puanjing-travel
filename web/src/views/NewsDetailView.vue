<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { newsApi } from '../api'
import type { News } from '../types'
import { formatDateTime } from '../utils/format'

const route = useRoute()
const news = ref<News | null>(null)
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const id = Number(route.params.id)
    const res = await newsApi.detail(id)
    news.value = res.data
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page-container">
    <div v-loading="loading" class="article">
      <template v-if="news">
        <el-breadcrumb separator="/" class="breadcrumb">
          <el-breadcrumb-item :to="{ path: '/' }">首页</el-breadcrumb-item>
          <el-breadcrumb-item :to="{ path: '/news' }">旅游资讯</el-breadcrumb-item>
          <el-breadcrumb-item>{{ news.title }}</el-breadcrumb-item>
        </el-breadcrumb>
        <article class="article-card">
          <h1>{{ news.title }}</h1>
          <p class="meta">{{ formatDateTime(news.publish_time) }} 发布</p>
          <img :src="news.cover_url" :alt="news.title" class="cover" />
          <div class="content">
            <p>{{ news.content }}</p>
          </div>
        </article>
      </template>
      <div v-else-if="!loading" class="empty-block">资讯不存在或已下架</div>
    </div>
  </div>
</template>

<style scoped>
.breadcrumb {
  margin-bottom: 20px;
}

.article-card {
  padding: 32px;
  background: #fff;
  border-radius: 16px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.06);
}

.article-card h1 {
  margin: 0 0 10px;
  font-size: 28px;
}

.meta {
  margin: 0 0 20px;
  color: var(--muted);
  font-size: 14px;
}

.cover {
  width: 100%;
  max-height: 420px;
  object-fit: cover;
  border-radius: 12px;
  margin-bottom: 24px;
}

.content {
  line-height: 2;
  color: #374151;
}

.content p {
  margin: 0;
}
</style>