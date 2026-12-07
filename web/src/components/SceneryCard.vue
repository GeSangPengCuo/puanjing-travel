<script setup lang="ts">
import type { Scenery } from '../types'

defineProps<{ scenery: Scenery }>()
</script>

<template>
  <RouterLink :to="`/scenery/${scenery.id}`" class="scenery-card">
    <div class="cover">
      <img :src="scenery.cover_url" :alt="scenery.name" loading="lazy" />
      <span class="price-tag">{{ scenery.price === 0 ? '免费' : `¥${scenery.price}` }}</span>
    </div>
    <div class="body">
      <h3 class="name">{{ scenery.name }}</h3>
      <p class="location">
        <el-icon><Location /></el-icon>
        {{ scenery.location }}
      </p>
      <p class="desc">{{ scenery.description }}</p>
      <div class="meta">
        <span>库存 {{ scenery.stock }}</span>
        <span class="more">查看详情 →</span>
      </div>
    </div>
  </RouterLink>
</template>

<style scoped>
.scenery-card {
  display: block;
  background: #fff;
  border-radius: 14px;
  overflow: hidden;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.06);
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.scenery-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 10px 24px rgba(0, 0, 0, 0.12);
}

.cover {
  position: relative;
  height: 180px;
  overflow: hidden;
}

.cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s ease;
}

.scenery-card:hover .cover img {
  transform: scale(1.06);
}

.price-tag {
  position: absolute;
  right: 12px;
  top: 12px;
  padding: 4px 10px;
  border-radius: 999px;
  background: rgba(14, 159, 143, 0.92);
  color: #fff;
  font-size: 14px;
  font-weight: 700;
}

.body {
  padding: 14px 16px 16px;
}

.name {
  margin: 0 0 6px;
  font-size: 18px;
  color: var(--ink);
}

.location {
  margin: 0 0 8px;
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
  color: var(--muted);
}

.desc {
  margin: 0 0 12px;
  font-size: 13px;
  line-height: 1.6;
  color: var(--muted);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 13px;
  color: var(--muted);
}

.more {
  color: var(--brand);
  font-weight: 600;
}
</style>