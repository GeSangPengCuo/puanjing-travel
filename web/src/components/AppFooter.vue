<template>
  <footer class="site-footer">
    <div class="footer-inner">
      <div class="footer-brand">
        <img src="/images/logo.png" alt="璞安景旅行" />
        <div>
          <p class="footer-title">璞安景旅行社</p>
          <p class="footer-desc">一站式旅游预订平台 · 景点门票 / 机票 / 旅游资讯</p>
        </div>
      </div>
      <div class="footer-meta">
        <p>Go + go-zero · MySQL 8 · Redis · Vue 3 · Element Plus</p>
        <p>© 2026 璞安景旅行社 · 仅供学习与演示使用</p>
      </div>
    </div>
  </footer>
</template>

<style scoped>
.site-footer {
  background: #16302c;
  color: #cfe4df;
}

.footer-inner {
  max-width: 1200px;
  margin: 0 auto;
  padding: 32px 16px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  flex-wrap: wrap;
}

.footer-brand {
  display: flex;
  align-items: center;
  gap: 12px;
}

.footer-brand img {
  width: 48px;
  height: 48px;
  object-fit: contain;
}

.footer-title {
  margin: 0;
  font-size: 18px;
  font-weight: 700;
  color: #fff;
}

.footer-desc {
  margin: 4px 0 0;
  font-size: 13px;
}

.footer-meta {
  text-align: right;
  font-size: 13px;
}

.footer-meta p {
  margin: 4px 0;
}
</style>