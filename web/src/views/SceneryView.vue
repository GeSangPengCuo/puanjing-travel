<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { sceneryApi } from '../api'
import type { Scenery } from '../types'
import SceneryCard from '../components/SceneryCard.vue'

const list = ref<Scenery[]>([])
const total = ref(0)
const page = ref(1)
const size = 8
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const res = await sceneryApi.list(page.value, size)
    list.value = res.data.list
    total.value = res.data.total
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page-container">
    <div class="section-title">
      <h2>景点门票</h2>
      <span class="sub-tip">共 {{ total }} 个景点</span>
    </div>
    <div v-loading="loading" class="scenery-grid">
      <SceneryCard v-for="item in list" :key="item.id" :scenery="item" />
    </div>
    <div v-if="!loading && list.length === 0" class="empty-block">暂无景点数据</div>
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
</template>

<style scoped>
.sub-tip {
  color: var(--muted);
  font-size: 14px;
}

.scenery-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
  min-height: 200px;
}

.pager {
  display: flex;
  justify-content: center;
  margin-top: 32px;
}

@media (max-width: 900px) {
  .scenery-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>