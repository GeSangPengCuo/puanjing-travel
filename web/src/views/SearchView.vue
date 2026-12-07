<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { searchApi } from '../api'
import type { News, Scenery } from '../types'
import SceneryCard from '../components/SceneryCard.vue'
import NewsCard from '../components/NewsCard.vue'

const route = useRoute()
const kw = ref('')
const scenery = ref<Scenery[]>([])
const news = ref<News[]>([])
const loading = ref(false)

async function load() {
  const keyword = String(route.query.kw || '').trim()
  if (!keyword) return
  kw.value = keyword
  loading.value = true
  try {
    const res = await searchApi.search(keyword)
    scenery.value = res.data.scenery
    news.value = res.data.news
  } finally {
    loading.value = false
  }
}

watch(() => route.query.kw, load)
onMounted(load)
</script>

<template>
  <div class="page-container">
    <div class="search-head">
      <h2>搜索“{{ kw }}”的结果</h2>
      <p class="sub">共找到 {{ scenery.length }} 个景点、{{ news.length }} 条资讯</p>
    </div>

    <section v-if="scenery.length">
      <div class="section-title">
        <h2>相关景点</h2>
      </div>
      <div class="scenery-grid">
        <SceneryCard v-for="item in scenery" :key="item.id" :scenery="item" />
      </div>
    </section>

    <section v-if="news.length" class="news-section">
      <div class="section-title">
        <h2>相关资讯</h2>
      </div>
      <div class="news-grid">
        <NewsCard v-for="item in news" :key="item.id" :news="item" />
      </div>
    </section>

    <div v-if="!loading && scenery.length === 0 && news.length === 0" class="empty-block">
      没有找到相关内容，换个关键词试试
    </div>
  </div>
</template>

<style scoped>
.search-head h2 {
  margin: 0 0 6px;
  font-size: 24px;
}

.sub {
  margin: 0 0 8px;
  color: var(--muted);
  font-size: 14px;
}

.scenery-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
}

.news-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 20px;
}

.news-section {
  margin-top: 40px;
}

@media (max-width: 900px) {
  .scenery-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .news-grid {
    grid-template-columns: 1fr;
  }
}
</style>