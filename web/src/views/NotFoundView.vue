<template>
  <div class="not-found">
    <h1>404</h1>
    <p>页面不存在或已被移除</p>
    <el-button type="primary" @click="$router.push('/')">返回首页</el-button>
  </div>
</template>

<style scoped>
.not-found {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 60vh;
  gap: 12px;
}

.not-found h1 {
  margin: 0;
  font-size: 72px;
  color: var(--brand);
}

.not-found p {
  margin: 0 0 12px;
  color: var(--muted);
}
</style>