<script setup lang="ts">
const features = [
  { icon: 'Search', title: '智能检索', desc: '景点、资讯、机票多维度搜索，秒级响应' },
  { icon: 'ShoppingCart', title: '在线预订', desc: '景点门票与机票一站式预订，库存实时扣减' },
  { icon: 'Lock', title: '安全认证', desc: 'JWT 无状态鉴权，密码 BCrypt 加密存储' },
  { icon: 'Cpu', title: '高并发支撑', desc: 'Redis 缓存 + 分布式锁 + 令牌桶限流' },
]

const stack = [
  { name: 'Go 1.27', desc: '后端核心语言' },
  { name: 'go-zero', desc: '微服务框架' },
  { name: 'GORM', desc: '数据库 ORM' },
  { name: 'MySQL 8', desc: '关系型数据库' },
  { name: 'Redis', desc: '缓存 / 分布式锁' },
  { name: 'JWT', desc: '身份认证' },
  { name: 'Vue 3 + TS', desc: '前端框架' },
  { name: 'Element Plus', desc: 'UI 组件库' },
]
</script>

<template>
  <div class="page-container">
    <section class="about-hero">
      <h1>关于璞安景旅行</h1>
      <p>璞安景旅行是一套面向真实业务场景的旅游预订平台，由传统 PHP 网站重构而来，采用当前主流的 Go 后端与 Vue 3 前端技术栈。</p>
    </section>

    <section>
      <div class="section-title">
        <h2>核心能力</h2>
      </div>
      <div class="feature-grid">
        <div v-for="item in features" :key="item.title" class="feature-card">
          <el-icon class="feature-icon"><component :is="item.icon" /></el-icon>
          <h3>{{ item.title }}</h3>
          <p>{{ item.desc }}</p>
        </div>
      </div>
    </section>

    <section class="stack-section">
      <div class="section-title">
        <h2>技术栈</h2>
      </div>
      <div class="stack-grid">
        <div v-for="item in stack" :key="item.name" class="stack-chip">
          <span class="stack-name">{{ item.name }}</span>
          <span class="stack-desc">{{ item.desc }}</span>
        </div>
      </div>
    </section>

    <section class="stack-section">
      <div class="section-title">
        <h2>架构亮点</h2>
      </div>
      <el-collapse>
        <el-collapse-item title="Redis 缓存：热点数据读多写少，降低数据库压力" name="1">
          <p class="collapse-text">景点 / 资讯列表与详情接入 Redis 缓存，命中时直接返回，有效降低 MySQL 查询负载；下单、取消时主动失效缓存，保证数据一致性。</p>
        </el-collapse-item>
        <el-collapse-item title="分布式锁 + 原子扣减：解决并发抢票超卖问题" name="2">
          <p class="collapse-text">下单时按「订单类型 + 商品」粒度加 Redis 分布式锁串行化库存操作，并在事务内用条件更新（stock > 0）原子扣减，确保高并发下不超卖。</p>
        </el-collapse-item>
        <el-collapse-item title="幂等防重：order_token + SetNX，防止重复下单" name="3">
          <p class="collapse-text">客户端每次进入预订页生成唯一 order_token，服务端用 Redis SetNX 记录，重复提交直接返回「重复提交」错误，避免网络重试造成多单。</p>
        </el-collapse-item>
        <el-collapse-item title="令牌桶限流：保护接口不被恶意刷" name="4">
          <p class="collapse-text">基于 golang.org/x/time/rate 实现 IP 级令牌桶限流，超限返回 429，保障服务在高流量下的稳定性。</p>
        </el-collapse-item>
      </el-collapse>
    </section>
  </div>
</template>

<style scoped>
.about-hero {
  padding: 48px 24px;
  background: linear-gradient(135deg, #0b5c52, #0e9f8f);
  border-radius: 16px;
  color: #fff;
  text-align: center;
  margin-bottom: 40px;
}

.about-hero h1 {
  margin: 0 0 12px;
  font-size: 32px;
}

.about-hero p {
  margin: 0 auto;
  max-width: 720px;
  line-height: 1.8;
  opacity: 0.95;
}

.feature-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
}

.feature-card {
  padding: 24px;
  background: #fff;
  border-radius: 14px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.06);
}

.feature-icon {
  font-size: 32px;
  color: var(--brand);
}

.feature-card h3 {
  margin: 12px 0 6px;
  font-size: 17px;
}

.feature-card p {
  margin: 0;
  font-size: 13px;
  line-height: 1.7;
  color: var(--muted);
}

.stack-section {
  margin-top: 40px;
}

.stack-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}

.stack-chip {
  display: flex;
  align-items: baseline;
  gap: 10px;
  padding: 12px 18px;
  background: #fff;
  border-radius: 12px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.06);
}

.stack-name {
  font-weight: 700;
  color: var(--brand-dark);
}

.stack-desc {
  font-size: 13px;
  color: var(--muted);
}

.collapse-text {
  margin: 0;
  line-height: 1.8;
  color: #374151;
}

@media (max-width: 900px) {
  .feature-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>