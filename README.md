# 璞安景旅行社（Go 版）

基于 Go + go-zero + Vue 3 的前后端分离旅行社平台，在原有 PHP 项目基础上重新架构。包含旅游资讯、景点展示、机票/门票在线预订、订单管理、在线留言与管理后台等功能，并引入 Redis 缓存、分布式锁防超卖、下单幂等、接口限流等高并发与分布式能力。

## 技术栈

- 后端：Go 1.27 + go-zero + GORM + MySQL 8 + Redis + JWT
- 前端：Vue 3 + TypeScript + Vite + Pinia + Vue Router + Element Plus + Axios
- 部署：Docker Compose / nginx / systemd

## 目录结构

```
├── docs/     需求、架构、数据库、API 设计、项目说明、使用报告
├── server/   Go 后端（go-zero）
├── web/      Vue 3 前端（前台 + 管理后台）
├── sql/      数据库建表与种子数据
├── deploy/   Docker / nginx / systemd 部署配置
└── README.md
```

## 开发进度

- [x] 需求分析、架构设计、数据库设计、API 设计
- [x] 数据库 schema 与种子数据
- [x] 后端服务（认证 / 内容 / 订单 / 留言）
- [x] 前端页面（前台 12 页）
- [x] 管理后台（仪表盘 / 景点 / 机票 / 资讯 / 订单 / 留言管理）
- [x] 分布式能力（Redis 缓存 / 分布式锁防超卖 / 下单幂等 / 限流）
- [x] 部署配置（Docker Compose / nginx / systemd）
- [ ] GitHub 发布

## 快速开始

### 后端

```bash
cd server
go run .          # 默认读取 etc/puanjing.yaml，监听 :8080
```

首次运行前请准备 MySQL 与 Redis，执行 `sql/schema.sql`、`sql/seed.sql` 初始化数据，并将 `server/etc/puanjing.example.yaml` 复制为 `server/etc/puanjing.yaml` 后填写连接信息。

### 前端

```bash
cd web
npm install
npm run dev       # http://localhost:5173，/api 自动代理到 127.0.0.1:8080
```

## 演示账号

- 管理员：`admin` / `123456`（可访问 `/admin` 管理后台）

> 本项目为学习 / 演示用途，公司名称、联系方式与资质编号均为示例内容，请勿用于真实业务。