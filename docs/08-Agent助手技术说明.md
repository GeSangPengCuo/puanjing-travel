# 璞安景 AI 助手 · 技术说明

> 对应代码：`projects/agent-hub/work/agent-hub/app/`（共享 Agent 服务）、`projects/puanjing-travel/github/puanjing-travel/web/src/components/AssistantWidget.vue` 等。
> 部署：agent-hub 为 systemd 服务 `agent-hub.service`（127.0.0.1:8090），nginx `/agent/` 反代；璞安景 Go 服务 8080，nginx `/travel/` 静态站 + `/travel/api/` 反代。

## 1. 整体架构

```
浏览器 Vue3（AssistantWidget）
   │  SSE（fetch + ReadableStream 解析）
   ▼
nginx /agent/v1/*  ──► agent-hub（FastAPI + DeepSeek Function Calling）
                          │  JWT 透传（双密钥自动识别）
                          ├─► 璞安景 Go 后端（景点/机票/订单/反馈）
                          ├─► MySQL（知识库文档/分块、会话、票据、画像）
                          └─► 知识库检索（中文二元组 + 相邻块合并）
```

- 一个 agent-hub 同时服务「拾页」和「璞安景」两个业务域，请求体 `app=travel|reading` 决定工具集、系统提示、知识库隔离与票据归属。
- 前端只与同源 `/agent/v1` 通信，不直接持有模型 Key；DeepSeek Key 仅存服务器 `.env`，不进 git、不写日志。

## 2. 鉴权与多业务域隔离

- 璞安景 JWT claims 为 `uid/role`，密钥在 `puanjing.yaml` 的 `Auth.AccessSecret`；拾页为 `id/username`，密钥在拾页后端 `.env`。
- agent-hub 用 `decode_any` 同时尝试两套密钥，归一化成统一用户对象；并按请求体 `app` 校验业务域，不匹配返回 403，防止 A 站 token 调 B 站工具。
- 知识库四层隔离：文档按 `user_id` 归属；`shared=1` 的共享文档对所有用户可见（`c.user_id=? OR d.shared=1`）；上传时 `app=travel` 且 `role!=1` 拒绝并置共享标记；检索结果带 `source/chunk/citations`。

## 3. 工具与写操作确认机制

- 旅行域共 12 个工具：景点/机票/资讯/订单查询、客服知识检索，以及 `request_create_order`、`request_cancel_order`、`request_submit_feedback` 三个写操作。
- 写操作**不直接执行**：Agent 生成 `action_ticket`（随机 ticket_id、参数 JSON、TTL、状态 pending），通过 SSE `action` 事件推给前端渲染确认卡片；用户点确认后前端带 ticket_id 调确认接口，服务端校验票据归属、状态、过期时间与一次性使用，再调用 Go 后端。
- 票据状态机：`pending → confirmed / rejected / expired`；重复确认、伪造 ticket、跨用户确认均被拒绝。
- 下单参数服务端兜底：金额、项目名由后端按 `item_id` 生成，前端/模型不能改价；`order_token` 幂等防止重复提交；一笔订单一位出行人。
- 取消订单支持订单号：Go 的 `GetOrder/CancelOrder` 只接受数字 id，Agent 侧 `_find_order_by_no` 通过订单列表按 `order_no` 反查 id；仅 `status=1`（待处理）可取消，Go 事务内回补库存。

## 4. 防幻觉设计

1. 系统提示规定：价格、库存、订单状态只能来自工具返回；未调用 `request_*` 不得声称“已生成卡片/已下单/已取消”。
2. 循环内防护：若模型最终回复包含“确认卡片/点击确认”等话术，但本轮没有产生任何 action（`emitted_action=False`），自动追加一条系统校正消息再跑一轮（最多一次），避免“嘴上说有卡片、实际没调工具”。
3. 工具报错以通俗语言返回模型，由模型向用户解释，不暴露堆栈与原始 JSON。

## 5. 流式对话与前端

- 后端 `_llm_reply` 是 Function Calling 循环（最多 5 轮工具调用），模型 token 边生成边通过 SSE 推送；事件类型：`token / tool_call / action / citation / session / done / error`。
- 前端 `api/agent.ts` 用 `fetch` + `ReadableStream` 手动解析 SSE（EventSource 不支持 POST 与自定义头）；`AssistantWidget.vue` 维护消息、工具过程 chip、引用 chip、确认卡片、管理员知识库弹窗。
- 会话本地恢复：`puanjing_assistant_v1` 存 sessionId、最近 40 条消息、uid 与时间，600ms 防抖写入，7 天过期；换账号或退出登录清空。
- 响应式：面板 `min(384px,100vw-32px)`，≤480px 缩小悬浮球；顶栏 ≤960px 改为汉堡抽屉（`el-drawer` + Teleport 到 body，避免被 header 的 `backdrop-filter` 形成的包含块裁剪）。

## 6. 知识库检索

- 文档上传后解析为纯文本，按长度切分入库（`knowledge_document/knowledge_chunk`）。
- 查询采用中文二元组（bigram）重叠打分，长度归一化（`hit/√查询长度`），相邻命中块合并（≤1200 字），返回文件名、段落与片段，前端可点击展开引用。
- 局限：当前是词面匹配，未做语义向量（Embedding）；同义词、口语化表达的召回有限，列为后续优化项。

## 7. 部署与发布

- 后端：`/home/<部署用户>/agent-hub`，systemd `agent-hub.service`（`EnvironmentFile=.env`），更新前备份 `app/*.bak-mN`，重启后看 `/agent/v1/health`。
- 前端：构建 `VITE_BASE=/travel/ VITE_API_BASE=/travel/api/v1 npm run build`，发布只覆盖 `assets/` 与 `index.html`，保留 `images/`；`index.html` 引用带 hash 的 JS，图片用 `?v=日期` 破缓存。
- 数据库：璞安景 MySQL `puanjing_travel`；Agent 自己的 SQLite `data/agent.db`（会话、消息、票据、画像、知识库）。
- 联调证据：`projects/puanjing-travel/logs/2026-12-08-m7.md`、`2026-12-08-m8.md`。

## 8. 后续可优化

- 语义向量检索（Embedding + 向量库）；多轮下单的参数槽位追问更稳定；订单/机票的主动消息推送；Agent 调用量与 Token 成本计量；Docker 化部署。
