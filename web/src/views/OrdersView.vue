<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { orderApi } from '../api'
import type { Order } from '../types'
import { ORDER_STATUS, formatDateTime, orderTypeText } from '../utils/format'

const list = ref<Order[]>([])
const total = ref(0)
const page = ref(1)
const size = 10
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const res = await orderApi.list(page.value, size)
    list.value = res.data.list
    total.value = res.data.total
  } finally {
    loading.value = false
  }
}

async function onCancel(order: Order) {
  try {
    await ElMessageBox.confirm(`确定取消订单 ${order.order_no} 吗？取消后将释放库存。`, '取消订单', {
      confirmButtonText: '确定取消',
      cancelButtonText: '再想想',
      type: 'warning',
    })
  } catch {
    return
  }
  await orderApi.cancel(order.id)
  ElMessage.success('订单已取消')
  load()
}

onMounted(load)
</script>

<template>
  <div class="page-container">
    <div class="section-title">
      <h2>我的订单</h2>
      <span class="sub-tip">共 {{ total }} 个订单</span>
    </div>

    <el-table v-loading="loading" :data="list" stripe>
      <el-table-column prop="order_no" label="订单号" width="210" />
      <el-table-column label="类型" width="110">
        <template #default="{ row }">{{ orderTypeText(row) }}</template>
      </el-table-column>
      <el-table-column prop="item_name" label="预订项目" min-width="140" />
      <el-table-column prop="traveler_name" label="出行人" width="100" />
      <el-table-column prop="travel_date" label="出行日期" width="120" />
      <el-table-column label="金额" width="110">
        <template #default="{ row }">
          <span class="price">¥{{ row.amount.toFixed(2) }}</span>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="ORDER_STATUS[row.status]?.type || 'info'">
            {{ ORDER_STATUS[row.status]?.text || '未知' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="下单时间" width="160">
        <template #default="{ row }">{{ formatDateTime(row.create_time) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="100" fixed="right">
        <template #default="{ row }">
          <el-button v-if="row.status === 1" size="small" type="danger" plain @click="onCancel(row)">
            取消
          </el-button>
          <span v-else class="none">-</span>
        </template>
      </el-table-column>
    </el-table>

    <div v-if="!loading && list.length === 0" class="empty-block">暂无订单，快去预订吧</div>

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

.price {
  color: #e8590c;
  font-weight: 700;
}

.none {
  color: #c0c4cc;
}

.pager {
  display: flex;
  justify-content: center;
  margin-top: 32px;
}
</style>