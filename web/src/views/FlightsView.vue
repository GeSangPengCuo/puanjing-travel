<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { flightApi } from '../api'
import type { Flight } from '../types'
import { useUserStore } from '../stores/user'
import { formatDateTime } from '../utils/format'
import BookingDialog from '../components/BookingDialog.vue'

const router = useRouter()
const store = useUserStore()
const list = ref<Flight[]>([])
const total = ref(0)
const page = ref(1)
const size = 10
const route = ref('')
const loading = ref(false)
const dialog = reactive({ visible: false, flight: null as Flight | null })

async function load() {
  loading.value = true
  try {
    const res = await flightApi.list(route.value.trim(), page.value, size)
    list.value = res.data.list
    total.value = res.data.total
  } finally {
    loading.value = false
  }
}

function onSearch() {
  page.value = 1
  load()
}

function onBook(flight: Flight) {
  if (!store.isLoggedIn) {
    ElMessage.warning('请先登录后再预订')
    router.push({ path: '/login', query: { redirect: '/flights' } })
    return
  }
  dialog.flight = flight
  dialog.visible = true
}

onMounted(load)
</script>

<template>
  <div class="page-container">
    <div class="section-title">
      <h2>机票预订</h2>
      <div class="filter">
        <el-input
          v-model="route"
          placeholder="输入航线，如：北京-成都"
          clearable
          style="width: 240px"
          @keyup.enter="onSearch"
        />
        <el-button type="primary" @click="onSearch">查询</el-button>
      </div>
    </div>

    <el-table v-loading="loading" :data="list" stripe>
      <el-table-column prop="flight_no" label="航班号" width="110" />
      <el-table-column prop="route" label="航线" min-width="130" />
      <el-table-column prop="airline" label="航空公司" width="130" />
      <el-table-column label="起飞时间" width="150">
        <template #default="{ row }">{{ formatDateTime(row.depart_time) }}</template>
      </el-table-column>
      <el-table-column label="到达时间" width="150">
        <template #default="{ row }">{{ formatDateTime(row.arrive_time) }}</template>
      </el-table-column>
      <el-table-column label="票价" width="120">
        <template #default="{ row }">
          <span class="price">¥{{ (row.price + row.tax).toFixed(0) }}</span>
        </template>
      </el-table-column>
      <el-table-column prop="stock" label="余票" width="80" />
      <el-table-column label="操作" width="110" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" size="small" :disabled="row.stock <= 0" @click="onBook(row)">
            {{ row.stock <= 0 ? '售罄' : '预订' }}
          </el-button>
        </template>
      </el-table-column>
    </el-table>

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

    <BookingDialog
      v-if="dialog.flight"
      v-model="dialog.visible"
      :order-type="1"
      :item-id="dialog.flight.id"
      :item-name="dialog.flight.route"
      :amount="dialog.flight.price + dialog.flight.tax"
      :stock="dialog.flight.stock"
      @success="load"
    />
  </div>
</template>

<style scoped>
.filter {
  display: flex;
  gap: 8px;
}

.price {
  color: #e8590c;
  font-weight: 700;
}

.pager {
  display: flex;
  justify-content: center;
  margin-top: 32px;
}
</style>