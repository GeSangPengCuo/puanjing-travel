# 璞安景旅行 · 前端

Vue 3 + TypeScript + Vite + Pinia + Vue Router + Element Plus 构建的旅游预订平台前端。

## 技术栈

- Vue 3（Composition API + `<script setup>`）
- TypeScript
- Vite 8
- Pinia（用户状态 / Token 持久化）
- Vue Router 5（动态路由 + 登录守卫）
- Element Plus + @element-plus/icons-vue
- Axios（统一拦截器：鉴权注入 / 错误提示 / 401 跳转）

## 目录结构

```
web/
├── public/images/      景点、资讯图片与 logo
├── src/
│   ├── api/            axios 实例与接口封装
│   ├── stores/         Pinia 用户状态
│   ├── router/         路由与登录守卫
│   ├── components/     头部 / 页脚 / 卡片 / 预订弹窗
│   ├── views/          各业务页面
│   ├── types/          TypeScript 类型
│   ├── utils/          格式化与状态映射工具
│   ├── App.vue         应用骨架
│   ├── main.ts         应用入口
│   └── style.css       全局样式与主题变量
└── vite.config.ts      Vite 配置（含 /api 代理）
```

## 本地开发

```bash
npm install
npm run dev
```

开发服务器默认运行在 `http://localhost:5173`，并将 `/api` 请求代理到 `http://127.0.0.1:8080`（后端服务）。

## 生产构建

```bash
npm run build
npm run preview
```

构建产物输出到 `dist/`，可由 nginx 托管，并将 `/api` 反向代理到后端。

## 页面清单

- 首页：搜索、热门景点、旅游资讯、功能入口
- 景点门票：列表 / 分页 / 详情 / 在线预订
- 机票：航线筛选 / 预订
- 旅游资讯：列表 / 详情
- 搜索：景点 + 资讯聚合结果
- 登录 / 注册：JWT 登录态管理
- 我的订单：订单列表 / 取消（需登录）
- 留言板：留言提交与展示
- 关于我们：技术栈与架构亮点说明