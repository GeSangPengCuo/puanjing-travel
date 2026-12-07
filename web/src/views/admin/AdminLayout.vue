<script setup lang="ts">
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '../../stores/user'

const route = useRoute()
const router = useRouter()
const store = useUserStore()

const menus = [
  { path: '/admin/dashboard', label: '仪表盘', icon: 'DataBoard' },
  { path: '/admin/scenery', label: '景点管理', icon: 'Location' },
  { path: '/admin/flights', label: '机票管理', icon: 'Promotion' },
  { path: '/admin/news', label: '资讯管理', icon: 'Document' },
  { path: '/admin/orders', label: '订单管理', icon: 'Tickets' },
  { path: '/admin/feedback', label: '留言管理', icon: 'ChatDotRound' },
]

function onLogout() {
  store.clear()
  router.push('/login')
}
</script>

<template>
  <el-container class="admin-layout">
    <el-aside width="220px" class="admin-aside">
      <div class="admin-brand">
        <img src="/images/logo.png" alt="logo" />
        <span>璞安景 · 管理后台</span>
      </div>
      <el-menu
        :default-active="route.path"
        router
        background-color="transparent"
        text-color="#cfe4df"
        active-text-color="#ffffff"
      >
        <el-menu-item v-for="m in menus" :key="m.path" :index="m.path">
          <el-icon><component :is="m.icon" /></el-icon>
          <span>{{ m.label }}</span>
        </el-menu-item>
      </el-menu>
    </el-aside>

    <el-container>
      <el-header class="admin-header">
        <span class="page-name">{{ route.meta.title || '管理后台' }}</span>
        <div class="header-actions">
          <RouterLink to="/" class="back-link">返回前台</RouterLink>
          <el-dropdown>
            <span class="user-chip">{{ store.user?.nickname || '管理员' }}</span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item @click="onLogout">退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>
      <el-main class="admin-main">
        <RouterView />
      </el-main>
    </el-container>
  </el-container>
</template>

<style scoped>
.admin-layout {
  min-height: 100vh;
}

.admin-aside {
  background: #16302c;
  display: flex;
  flex-direction: column;
}

.admin-brand {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 20px 18px;
  color: #fff;
  font-weight: 700;
}

.admin-brand img {
  width: 34px;
  height: 34px;
  object-fit: contain;
}

.admin-aside :deep(.el-menu) {
  border-right: none;
}

.admin-aside :deep(.el-menu-item.is-active) {
  background: rgba(14, 159, 143, 0.6);
}

.admin-aside :deep(.el-menu-item:hover) {
  background: rgba(255, 255, 255, 0.08);
}

.admin-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: #fff;
  border-bottom: 1px solid var(--line);
}

.page-name {
  font-size: 18px;
  font-weight: 700;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 16px;
}

.back-link {
  color: var(--muted);
  font-size: 14px;
}

.back-link:hover {
  color: var(--brand);
}

.user-chip {
  cursor: pointer;
  color: var(--brand-dark);
  font-size: 14px;
}

.admin-main {
  background: #f5f7f8;
}
</style>