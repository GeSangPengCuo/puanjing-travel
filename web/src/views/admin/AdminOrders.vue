<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminApi } from '../../api'
import type { Order } from '../../types'
import { ORDER_STATUS, formatDateTime, orderTypeText } from '../../utils/format'

const list = ref<Order[]>([])
const total = ref(0)
const page = ref(1)
const size = 10
const status = ref(0)
const loading = ref(false)

const statusOptions = [
  { value: 0, label: '全部状态' },
  { value: 1, label: '已预订' },
  { value: 2, label: '已支付' },
  { value: 3, label: '已取消' },
  { value: 4, label: '已完成' },
]

async function load() {
  loading.value = true
  try {
    const res = await adminApi.listOrders(page.value, size, status.value)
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

async function onChangeStatus(order: Order, nextStatus: number) {
  if (order.status === nextStatus) return
  const label = ORDER_STATUS[nextStatus]?.text || nextStatus
  try {
    await ElMessageBox.confirm(`将订单 ${order.order_no} 状态改为「${label}」？`, '修改状态', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })
  } catch {
    return
  }
  await adminApi.updateOrderStatus(order.id, nextStatus)
  ElMessage.success('订单状态已更新')
  load()
}

onMounted(load)
</script>

<template>
  <div>
    <div class="toolbar">
      <el-select v-model="status" style="width: 160px" @change="onSearch">
        <el-option v-for="o in statusOptions" :key="o.value" :label="o.label" :value="o.value" />
      </el-select>
      <el-button type="primary" @click="onSearch">查询</el-button>
    </div>

    <el-table v-loading="loading" :data="list" stripe>
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="order_no" label="订单号" width="200" />
      <el-table-column label="类型" width="100">
        <template #default="{ row }">{{ orderTypeText(row) }}</template>
      </el-table-column>
      <el-table-column prop="item_name" label="预订项目" min-width="130" />
      <el-table-column prop="traveler_name" label="出行人" width="90" />
      <el-table-column prop="travel_date" label="出行日期" width="110" />
      <el-table-column label="金额" width="100">
        <template #default="{ row }">¥{{ row.amount.toFixed(2) }}</template>
      </el-table-column>
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <el-tag :type="ORDER_STATUS[row.status]?.type || 'info'">{{ ORDER_STATUS[row.status]?.text || '未知' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="下单时间" width="150">
        <template #default="{ row }">{{ formatDateTime(row.create_time) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="110" fixed="right">
        <template #default="{ row }">
          <el-dropdown @command="onChangeStatus(row, $event)">
            <el-button size="small">修改状态<el-icon class="el-icon--right"><ArrowDown /></el-icon></el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item v-for="v in [1, 2, 3, 4]" :key="v" :command="v">
                  {{ ORDER_STATUS[v]?.text }}
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </template>
      </el-table-column>
    </el-table>

    <div v-if="total > size" class="pager">
      <el-pagination v-model:current-page="page" :page-size="size" :total="total" layout="prev, pager, next" background @current-change="load" />
    </div>
  </div>
</template>

<style scoped>
.toolbar {
  display: flex;
  gap: 8px;
  margin-bottom: 16px;
}

.pager {
  display: flex;
  justify-content: center;
  margin-top: 20px;
}
</style>