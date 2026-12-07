# API 设计

## 1. 约定
- Base URL：`/api/v1`
- 认证：除注册/登录/公开列表外，均需 `Authorization: Bearer <token>`
- 响应结构统一：
```json
{ "code": 0, "msg": "ok", "data": {} }
```
- 分页统一参数：`page`（从 1 开始）、`size`；返回 `list` + `total`。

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
### 3.1 认证 auth
| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | /auth/register | 注册 |
| POST | /auth/login | 登录，返回 JWT |
| POST | /auth/logout | 退出 |

### 3.2 景点 scenery
| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | /scenery | 景点分页列表（可缓存） |
| GET | /scenery/detail?id= | 景点详情 |
| GET | /scenery/search?kw= | 搜索景点 |

### 3.3 资讯 news
| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | /news | 资讯分页列表 |
| GET | /news/detail?id= | 资讯详情 |
| GET | /news/search?kw= | 搜索资讯 |

### 3.4 机票 flight
| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | /flights | 航班列表（可按航线/日期筛选） |

### 3.5 订单 order（需登录）
| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | /orders | 创建订单（幂等键 order_token） |
| GET | /orders | 我的订单分页列表 |
| GET | /orders/detail?id= | 订单详情 |
| POST | /orders/cancel?id= | 取消订单（回补库存） |

### 3.6 留言 feedback
| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | /feedback | 留言分页列表 |
| POST | /feedback | 提交留言 |

### 3.7 管理端 admin（需管理员权限）
| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | /admin/news | 新增资讯 |
| PUT | /admin/news/:id | 编辑资讯 |
| DELETE | /admin/news/:id | 删除资讯 |
| POST | /admin/scenery | 新增景点 |
| PUT | /admin/scenery/:id | 编辑景点（含价格/库存） |
| DELETE | /admin/scenery/:id | 删除景点 |
| GET | /admin/orders | 订单管理列表 |
| PUT | /admin/orders/:id/status | 修改订单状态 |
| GET | /admin/feedback | 留言管理列表 |
| DELETE | /admin/feedback/:id | 删除留言 |