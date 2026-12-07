<script setup lang="ts">
import type { News } from '../types'
import { formatDateTime } from '../utils/format'

defineProps<{ news: News }>()
</script>

<template>
  <RouterLink :to="`/news/${news.id}`" class="news-card">
    <div class="cover">
      <img :src="news.cover_url" :alt="news.title" loading="lazy" />
    </div>
    <div class="body">
      <h3 class="title">{{ news.title }}</h3>
      <p class="summary">{{ news.summary }}</p>
      <p class="time">{{ formatDateTime(news.publish_time) }}</p>
    </div>
  </RouterLink>
</template>

<style scoped>
.news-card {
  display: flex;
  gap: 16px;
  background: #fff;
  border-radius: 14px;
  overflow: hidden;
  padding: 12px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.06);
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.news-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 10px 24px rgba(0, 0, 0, 0.12);
}

.cover {
  flex-shrink: 0;
  width: 180px;
  height: 120px;
  border-radius: 10px;
  overflow: hidden;
}

.cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.body {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.title {
  margin: 4px 0 8px;
  font-size: 17px;
  color: var(--ink);
}

.summary {
  margin: 0 0 auto;
  font-size: 14px;
  line-height: 1.6;
  color: var(--muted);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.time {
  margin: 8px 0 0;
  font-size: 12px;
  color: #9ca3af;
}
</style>