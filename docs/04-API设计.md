# API 设计

## 1. 约定
- Base URL：`/api/v1`
- 认证：除注册/登录与公开 GET 列表外，均需 `Authorization: Bearer <token>`
- 响应结构统一：
```json
{ "code": 0, "msg": "ok", "data": {} }
```
- 分页统一参数：`page`（从 1 开始）、`size`；返回 `list` + `total`。
- 更新/删除接口统一通过 `?id=` 传主键。

## 2. 错误码
| code | 含义 |
| --- | --- |
| 0 | 成功 |
| 1001 | 参数错误 |
| 1002 | 未登录/凭证失效 |
| 1003 | 无权限 |
| 1004 | 资源不存在 |
| 1005 | 库存不足 |
| 1006 | 重复提交 |
| 1007 | 限流 |
| 2000 | 服务器内部错误 |

## 3. 接口列表

### 3.1 健康检查
| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | /health | 服务健康检查 |

### 3.2 认证 auth
| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | /auth/register | 注册 |
| POST | /auth/login | 登录，返回 JWT 与用户信息 |

> 退出登录由前端清除本地 Token 实现，无独立后端接口。

### 3.3 景点 scenery
| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | /scenery | 景点分页列表（仅上架，Redis 缓存） |
| GET | /scenery/detail?id= | 景点详情（Redis 缓存） |

### 3.4 资讯 news
| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | /news | 资讯分页列表（仅已发布，Redis 缓存） |
| GET | /news/detail?id= | 资讯详情（Redis 缓存） |

### 3.5 机票 flight
| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | /flights?route=&page=&size= | 航班列表（可按航线模糊筛选，仅显示在售） |

### 3.6 搜索 search
| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | /search?kw= | 聚合搜索，返回 `{ scenery: [], news: [] }` |

### 3.7 订单 order（需登录）
| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | /orders | 创建订单（幂等键 `order_token`） |
| GET | /orders | 我的订单分页列表 |
| GET | /orders/detail?id= | 订单详情 |
| POST | /orders/cancel?id= | 取消订单（回补库存） |

### 3.8 留言 feedback
| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | /feedback | 留言分页列表 |
| POST | /feedback | 提交留言（登录可选） |

### 3.9 管理端 admin（需管理员权限）

#### 景点
| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | /admin/scenery | 景点列表（含下架） |
| POST | /admin/scenery | 新增景点 |
| PUT | /admin/scenery?id= | 编辑景点（含价格/库存） |
| DELETE | /admin/scenery?id= | 删除景点 |

#### 机票
| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | /admin/flights?route= | 航班列表（含停售） |
| POST | /admin/flights | 新增航班 |
| PUT | /admin/flights?id= | 编辑航班 |
| DELETE | /admin/flights?id= | 删除航班 |

#### 资讯
| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | /admin/news | 资讯列表（含草稿） |
| POST | /admin/news | 新增资讯 |
| PUT | /admin/news?id= | 编辑资讯 |
| DELETE | /admin/news?id= | 删除资讯 |

#### 订单
| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | /admin/orders?status=&page=&size= | 订单列表（可按状态筛选） |
| PUT | /admin/orders/status?id= | 修改订单状态（body：`{ "status": 1 }`，标记取消自动回补库存） |

#### 留言
| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | /admin/feedback | 留言列表 |
| DELETE | /admin/feedback?id= | 删除留言 |