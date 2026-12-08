<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useUserStore } from '../stores/user'

const route = useRoute()
const router = useRouter()
const store = useUserStore()
const keyword = ref('')
const navOpen = ref(false)

// 路由变化时收起抽屉，避免跳转后仍挡着页面
watch(
  () => route.fullPath,
  () => {
    navOpen.value = false
  },
)

const menus = [
  { path: '/', label: '首页' },
  { path: '/scenery', label: '景点门票' },
  { path: '/flights', label: '机票' },
  { path: '/news', label: '旅游资讯' },
  { path: '/feedback', label: '留言板' },
  { path: '/about', label: '关于我们' },
]

function isActive(path: string): boolean {
  if (path === '/') return route.path === '/'
  return route.path.startsWith(path)
}

function onSearch() {
  const kw = keyword.value.trim()
  if (!kw) {
    ElMessage.warning('请输入搜索关键词')
    return
  }
  router.push({ path: '/search', query: { kw } })
}

function onLogout() {
  store.clear()
  ElMessage.success('已退出登录')
  router.push('/')
}
</script>

<template>
  <header class="site-header">
    <div class="header-inner">
      <RouterLink to="/" class="brand">
        <img src="/images/logo.png" alt="璞安景旅行" />
        <span>璞安景旅行</span>
      </RouterLink>

      <nav class="main-nav">
        <RouterLink
          v-for="item in menus"
          :key="item.path"
          :to="item.path"
          class="nav-link"
          :class="{ active: isActive(item.path) }"
        >
          {{ item.label }}
        </RouterLink>
      </nav>

      <div class="header-right">
        <button class="nav-toggle" type="button" aria-label="打开导航菜单" @click="navOpen = true">
          <el-icon><Menu /></el-icon>
        </button>

        <div class="search-box">
          <el-input v-model="keyword" placeholder="搜索景点 / 资讯" clearable @keyup.enter="onSearch">
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
          <el-button type="primary" @click="onSearch">搜索</el-button>
        </div>

        <template v-if="store.isLoggedIn">
          <el-dropdown>
            <span class="user-chip">
              <el-icon><User /></el-icon>
              {{ store.user?.nickname || '用户' }}
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item @click="router.push('/orders')">我的订单</el-dropdown-item>
                <el-dropdown-item divided @click="onLogout">退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </template>
        <template v-else>
          <el-button text @click="router.push('/login')">登录</el-button>
          <el-button type="primary" @click="router.push('/register')">注册</el-button>
        </template>
      </div>
    </div>

    <Teleport to="body">
      <el-drawer
        v-model="navOpen"
        direction="rtl"
        size="min(300px, 84vw)"
        title="站内导航"
        class="nav-drawer"
        :with-header="true"
      >
      <nav class="drawer-nav">
        <RouterLink
          v-for="item in menus"
          :key="item.path"
          :to="item.path"
          class="drawer-link"
          :class="{ active: isActive(item.path) }"
        >
          {{ item.label }}
        </RouterLink>
      </nav>

      <div class="drawer-search">
        <el-input v-model="keyword" placeholder="搜索景点 / 资讯" clearable @keyup.enter="onSearch">
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
        <el-button type="primary" @click="onSearch">搜索</el-button>
      </div>

      <div class="drawer-actions">
        <template v-if="store.isLoggedIn">
          <el-button class="drawer-btn" @click="router.push('/orders')">我的订单</el-button>
          <el-button class="drawer-btn" text @click="onLogout">退出登录</el-button>
        </template>
        <template v-else>
          <el-button class="drawer-btn" @click="router.push('/login')">登录</el-button>
          <el-button class="drawer-btn" type="primary" @click="router.push('/register')">注册</el-button>
        </template>
      </div>
      </el-drawer>
    </Teleport>
  </header>
</template>

<style scoped>
.site-header {
  position: sticky;
  top: 0;
  z-index: 100;
  background: rgba(255, 255, 255, 0.96);
  backdrop-filter: blur(8px);
  border-bottom: 1px solid var(--line);
}

.header-inner {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 16px;
  height: 64px;
  display: flex;
  align-items: center;
  gap: 24px;
}

.brand {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 20px;
  font-weight: 700;
  color: var(--brand-dark);
  white-space: nowrap;
}

.brand img {
  height: 36px;
  width: 36px;
  object-fit: contain;
}

.main-nav {
  display: flex;
  gap: 4px;
  flex: 1;
}

.nav-link {
  padding: 8px 14px;
  border-radius: 8px;
  color: #374151;
  font-size: 15px;
  transition: all 0.2s ease;
  white-space: nowrap;
}

.nav-link:hover {
  color: var(--brand);
  background: #eef7f5;
}

.nav-link.active {
  color: var(--brand);
  font-weight: 600;
  background: #e6f4f1;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.search-box {
  display: flex;
  gap: 8px;
  align-items: center;
}

.search-box .el-input {
  width: 200px;
}

.user-chip {
  display: flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
  color: var(--brand-dark);
  font-size: 14px;
  white-space: nowrap;
  flex-shrink: 0;
  outline: none;
}

.nav-toggle {
  display: none;
  align-items: center;
  justify-content: center;
  width: 38px;
  height: 38px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: #fff;
  color: var(--brand-dark);
  font-size: 18px;
  cursor: pointer;
  flex-shrink: 0;
}

.nav-toggle:hover {
  border-color: var(--brand);
  color: var(--brand);
}

.drawer-nav {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.drawer-link {
  padding: 11px 12px;
  border-radius: 10px;
  color: #374151;
  font-size: 15px;
}

.drawer-link:hover {
  background: #eef7f5;
  color: var(--brand);
}

.drawer-link.active {
  background: #e6f4f1;
  color: var(--brand);
  font-weight: 600;
}

.drawer-search {
  display: flex;
  gap: 8px;
  align-items: center;
}

.drawer-search .el-input {
  flex: 1;
  min-width: 0;
}

.drawer-actions {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: 4px;
  padding-top: 12px;
  border-top: 1px solid var(--line);
}

.drawer-btn {
  width: 100%;
  margin-left: 0;
}

.nav-drawer :deep(.el-drawer__body) {
  display: flex;
  flex-direction: column;
  gap: 16px;
  padding: 16px;
  overflow-y: auto;
}

@media (max-width: 1180px) {
  .header-inner {
    gap: 12px;
  }

  .nav-link {
    padding: 8px 10px;
    font-size: 14px;
  }

  .search-box .el-input {
    width: 160px;
  }
}

@media (max-width: 960px) {
  .main-nav {
    display: none;
  }

  .nav-toggle {
    display: flex;
  }

  .search-box {
    display: none;
  }
}

@media (max-width: 480px) {
  .header-inner {
    gap: 8px;
    padding: 0 12px;
  }

  .brand span {
    font-size: 17px;
  }

  .brand img {
    height: 30px;
    width: 30px;
  }
}
</style>