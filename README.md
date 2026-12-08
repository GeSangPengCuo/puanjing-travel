# 璞安景旅行 · 一站式旅游预订平台（Go + Vue 3）

基于 **Go + go-zero + Vue 3** 的前后端分离旅游预订平台，由原 PHP 网站重新架构而来。项目覆盖「旅游资讯 → 景点/机票浏览 → 在线预订 → 订单管理 → 游客留言」的完整业务闭环，并配套管理后台，实现内容与订单的日常运营。

项目在技术栈选型、业务完整度与工程能力上均有完整落地：Redis 缓存、分布式锁防超卖、下单幂等、接口限流等高并发与分布式能力均有实现与验证。

在此基础上接入了**共享 AI 旅行助手**（独立 agent-hub 服务，FastAPI + DeepSeek Function Calling）：支持景点/机票/订单查询、客服知识库 RAG 问答（带引用来源）、确认式下单与取消、反馈提交，写操作全部经过一次性确认票据，真实下单→取消→库存回补链路已联调通过。

> 本项目为学习 / 演示用途，公司名称、联系方式与资质编号均为示例内容，请勿用于真实业务。

## 功能特性

**前台（用户端）**

- 首页：品牌展示、关键词搜索、热门景点、旅游资讯、功能入口
- 景点门票：列表分页、详情展示、在线预订（库存实时扣减）
- 机票预订：航线筛选、航班列表、在线预订
- 旅游资讯：列表分页、详情阅读
- 搜索：景点 + 资讯聚合搜索
- 注册 / 登录：JWT 鉴权、登录态持久化
- 我的订单：订单列表、订单取消（自动回补库存）
- 留言板：留言提交与展示
- AI 旅行助手：右下角悬浮球，流式回答、工具调用过程、知识库引用、下单/取消确认卡片、会话本地恢复；手机端汉堡抽屉导航
- 关于我们：技术栈与架构亮点说明

**管理后台**

- 仪表盘：景点 / 航班 / 资讯 / 订单 / 留言数量概览
- 景点管理：增删改查、上下架、价格与库存维护
- 机票管理：增删改查、在售/停售、票价与余票维护
- 资讯管理：增删改查、发布 / 草稿
- 订单管理：状态筛选、状态流转（取消自动回补库存）
- 留言管理：列表查看与删除

**工程能力**

- Redis 缓存：热点数据读写分离，编辑 / 下单 / 取消时按前缀失效
- 分布式锁 + 原子扣减：并发抢票不超卖
- 下单幂等：`order_token` + Redis `SetNX` 防重复提交
- 令牌桶限流：按客户端 IP 限流，超限返回 HTTP 429
- JWT 无状态鉴权 + 角色权限：前台登录态、后台 `role=1` 校验
- AI 助手：SSE 流式输出、Function Calling 调用 12 个业务工具、RAG 引用溯源、写操作确认票据（TTL + 一次性 + 归属校验）、订单号反查 ID、模型“幻觉卡片”自动校正
- 响应式：≤960px 汉堡抽屉导航，面板与弹窗适配手机屏幕

## 技术栈

| 端 | 技术 |
| --- | --- |
| 后端 | Go 1.27 · go-zero · GORM · MySQL · Redis · JWT · bcrypt · rate-limit |
| 前端 | Vue 3 · TypeScript · Vite · Pinia · Vue Router · Element Plus · Axios |
| AI 助手 | FastAPI · DeepSeek（OpenAI 兼容）· Function Calling · SSE · RAG（中文二元组检索） |
| 部署 | Docker Compose · nginx · systemd |

## 系统架构

```
浏览器（Vue 3 SPA + AI 助手悬浮球）
      │  /api/**（业务）  /agent/v1/**（SSE 对话）
      ▼
Nginx（静态资源 + 反向代理，SSE 关闭缓冲）
      ├──► Go 后端（go-zero REST）
      │      ├── MySQL    业务数据持久化
      │      ├── Redis    缓存 / 分布式锁 / 幂等标记
      │      └── JWT      无状态身份认证
      └──► agent-hub（FastAPI + DeepSeek）
             ├── 透传 JWT 调用 Go 接口
             ├── SQLite   会话 / 票据 / 知识库 / 画像
             └── RAG 检索 + Function Calling
```


## 界面预览

| 首页 | 景点门票 |
| --- | --- |
| ![首页](docs/images/home.jpg) | ![景点门票](docs/images/scenery.jpg) |

| 机票预订 | 登录 |
| --- | --- |
| ![机票预订](docs/images/flights.png) | ![登录](docs/images/login.png) |

| 管理后台 |
| --- |
| ![管理后台](docs/images/admin.png) |

## 目录结构

```
├── docs/        需求、架构、数据库、API 设计、项目说明、使用报告
├── server/      Go 后端（go-zero）
│   └── internal/
│       ├── config       配置结构
│       ├── response     统一响应
│       ├── middleware   JWT / 限流
│       ├── model        GORM 模型
│       ├── svc          服务上下文
│       ├── handler      HTTP 处理器
│       └── logic        业务逻辑
├── web/         Vue 3 前端
│   └── src/
│       ├── api          接口封装（含 agent.ts SSE 客户端）
│       ├── stores       状态管理
│       ├── router       路由守卫
│       ├── components   通用组件（AssistantWidget 助手、AppHeader 等）
│       ├── utils        Markdown 渲染等
│       └── views        前台 + 管理后台页面
├── sql/         建表与种子数据
└── deploy/      Docker / nginx / systemd 部署配置
```

## 快速开始

### 1. 初始化数据库

```bash
mysql -uroot -p < sql/schema.sql
mysql -uroot -p < sql/seed.sql
```

### 2. 启动后端

```bash
cd server
cp etc/puanjing.example.yaml etc/puanjing.yaml
# 编辑 etc/puanjing.yaml，填写 MySQL / Redis 连接信息与 JWT AccessSecret
go run .          # 监听 :8080
```

### 3. 启动前端

```bash
cd web
npm install
npm run dev       # http://localhost:5173，/api 自动代理到 :8080
```

### 4. 子路径部署构建（可选）

```bash
cd web
VITE_BASE=/travel/ VITE_API_BASE=/travel/api/v1 npm run build
```

## 演示账号

| 角色 | 用户名 | 密码 | 说明 |
| --- | --- | --- | --- |
| 管理员 | admin | 123456 | 可访问 `/admin` 管理后台 |
| 普通用户 | 自行注册 | - | 前台预订、留言 |

## 部署

Docker Compose 与裸机 systemd 两种方式见 [`deploy/README.md`](deploy/README.md)。

## 文档

- [`docs/01-需求分析.md`](docs/01-需求分析.md)
- [`docs/02-架构设计.md`](docs/02-架构设计.md)
- [`docs/03-数据库设计.md`](docs/03-数据库设计.md)
- [`docs/04-API设计.md`](docs/04-API设计.md)
- [`docs/05-项目说明.md`](docs/05-项目说明.md)
- [`docs/06-使用报告.md`](docs/06-使用报告.md)
- [`docs/07-使用说明.md`](docs/07-使用说明.md)（线上功能与 AI 助手操作手册）
- [`docs/08-Agent助手技术说明.md`](docs/08-Agent助手技术说明.md)（Agent 架构、确认票据、RAG、部署）

## AI 助手说明

AI 助手由独立的 agent-hub 服务提供（FastAPI + DeepSeek），前端通过同源 `/agent/v1` 访问。agent-hub 不在本仓库内，部署时需单独运行并配置：

- 业务后端地址与 JWT 密钥（双密钥自动识别）；
- 模型供应商 API Key（仅存服务端环境变量，不入库）；
- nginx 对 `/agent/` 关闭 `proxy_buffering`、放宽读取超时与上传体积。

未部署 agent-hub 时，网站其余功能（浏览、下单、管理后台）不受影响。