# 花点时间 - API 接口文档

## 基础信息

| 项目 | 说明 |
|------|------|
| 云端地址 | `http://121.41.93.250` |
| 本地地址 | `http://localhost:8080` |
| API 前缀 | `/api/v1` |
| 认证方式 | JWT Bearer Token（Header: `Authorization: Bearer <token>`） |
| 响应格式 | JSON |

### 统一响应结构

```json
{
  "code": 200,
  "message": "success",
  "data": { }
}
```

| code | 含义 |
|------|------|
| 200 | 成功 |
| 400 | 参数错误 |
| 401 | 未登录 / Token 过期 |
| 403 | 无权限 |
| 404 | 资源不存在 |
| 500 | 服务器错误 |

---

## 一、公开接口（无需登录）

### 1.1 获取验证码

```
GET /api/v1/public/captcha
```

**响应示例：**

```json
{
  "code": 200,
  "data": {
    "captcha_id": "a1b2c3d4e5f6...",
    "svg": "<svg xmlns=...>...</svg>"
  }
}
```

> 验证码有效期 **5 分钟**，一次性使用，验证后立即销毁。

---

### 1.2 用户注册

```
POST /api/v1/public/register
```

**请求体：**

```json
{
  "phone": "13800138000",
  "username": "张三",
  "password": "123456",
  "captcha_id": "从 /captcha 获取",
  "captcha_ans": "AB3K"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| phone | string | ✅ | 手机号（唯一） |
| username | string | ✅ | 用户名 |
| password | string | ✅ | 密码（最少 6 位） |
| captcha_id | string | ✅ | 验证码 ID |
| captcha_ans | string | ✅ | 验证码答案（不区分大小写） |

**响应示例：**

```json
{
  "code": 200,
  "data": { "message": "注册成功" }
}
```

**错误码：**
- `400` — 手机号已注册 / 验证码错误或已过期 / 参数不完整

---

### 1.3 用户登录

```
POST /api/v1/public/login
```

**请求体：**

```json
{
  "phone": "13800138000",
  "password": "123456",
  "captcha_id": "从 /captcha 获取",
  "captcha_ans": "XY92"
}
```

**响应示例：**

```json
{
  "code": 200,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "role": "user",
    "username": "张三"
  }
}
```

> 后续请求需在 Header 中携带：`Authorization: Bearer <token>`

---

### 1.4 检查管理员

```
GET /api/v1/public/check-admin?phone=13800138000
```

**响应：**

```json
{
  "code": 200,
  "data": { "is_admin": true }
}
```

---

### 1.5 鲜花列表

```
GET /api/v1/public/flowers
```

**查询参数：**

| 参数 | 类型 | 默认 | 说明 |
|------|------|------|------|
| page | int | 1 | 页码 |
| size | int | 10 | 每页数量（最大 50） |
| category | int | — | 分类 ID（含子分类） |
| keyword | string | — | 搜索关键词（匹配名称/花语） |
| sort | string | default | `default` / `price_asc` / `price_desc` / `sales` |
| status | int | 1 | 1=上架，0=下架 |

**响应示例：**

```json
{
  "code": 200,
  "data": {
    "list": [
      {
        "id": 1,
        "name": "红玫瑰",
        "category_id": 1,
        "category_name": "玫瑰",
        "main_image": "/uploads/real_rose.jpg",
        "price": 299.00,
        "meaning": "热烈的爱情",
        "stock": 50,
        "sales_count": 128,
        "status": 1,
        "is_recommended": 1,
        "created_at": "2024-01-01T00:00:00Z"
      }
    ],
    "total": 58,
    "page": 1,
    "size": 10
  }
}
```

---

### 1.6 推荐鲜花

```
GET /api/v1/public/flowers/recommended
```

> 返回所有 `status=1` 且 `is_recommended=1` 的鲜花。

---

### 1.7 鲜花详情

```
GET /api/v1/public/flowers/:id
```

**示例：** `GET /api/v1/public/flowers/1`

---

### 1.8 分类列表

```
GET /api/v1/public/categories
```

**响应示例：**

```json
{
  "code": 200,
  "data": [
    {
      "id": 1,
      "name": "玫瑰",
      "description": "浪漫之选",
      "parent_id": null,
      "sort_order": 1,
      "children": [
        { "id": 5, "name": "红玫瑰", "parent_id": 1, "sort_order": 1 }
      ]
    }
  ]
}
```

> 返回嵌套结构：父分类包含 `children` 子分类数组。

---

## 二、用户接口（需要登录）

> **所有接口需携带 Header：** `Authorization: Bearer <token>`

### 2.1 个人信息

#### 获取

```
GET /api/v1/user/profile
```

#### 更新

```
PUT /api/v1/user/profile
```

**请求体：**

```json
{
  "username": "新昵称",
  "avatar": "/uploads/avatar.jpg"
}
```

---

### 2.2 收货地址

#### 列表

```
GET /api/v1/user/addresses
```

> 默认地址排在最前。

#### 新增

```
POST /api/v1/user/addresses
```

**请求体：**

```json
{
  "name": "张三",
  "phone": "13800138000",
  "province": "浙江省",
  "city": "杭州市",
  "district": "西湖区",
  "detail": "文三路 123 号",
  "is_default": true
}
```

> 首条地址自动设为默认；设为默认时自动取消旧默认地址。

#### 更新

```
PUT /api/v1/user/addresses/:id
```

> 可部分更新，只传需要修改的字段。

#### 删除

```
DELETE /api/v1/user/addresses/:id
```

#### 设为默认

```
PUT /api/v1/user/addresses/:id/default
```

---

### 2.3 购物车

#### 查看

```
GET /api/v1/user/cart
```

**响应：** 返回购物车列表，每条包含 `flower_name`、`flower_image`、`price`、`stock` 等联表字段。

#### 添加

```
POST /api/v1/user/cart
```

**请求体：**

```json
{
  "flower_id": 1,
  "quantity": 2
}
```

> 若已存在同商品，累加数量。

#### 修改数量

```
PUT /api/v1/user/cart/:id
```

```json
{ "quantity": 5 }
```

> 数量 ≤ 0 时自动删除该条。

#### 删除单项

```
DELETE /api/v1/user/cart/:id
```

#### 清空

```
DELETE /api/v1/user/cart
```

---

### 2.4 订单

#### 创建订单

```
POST /api/v1/user/orders
```

**请求体：**

```json
{
  "address_id": 1,
  "cart_item_ids": [3, 5, 7],
  "delivery_date": "2024-06-25",
  "greeting_msg": "生日快乐！",
  "use_points": 200
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| address_id | int | ✅ | 收货地址 ID |
| cart_item_ids | []int | ✅ | 购物车项 ID 列表 |
| delivery_date | string | — | 期望送达日期（YYYY-MM-DD） |
| greeting_msg | string | — | 贺卡留言 |
| use_points | int | — | 使用积分（100 积分 = 1 元） |

> 创建成功后自动删除对应购物车项，扣减库存，累加销量。

#### 订单列表

```
GET /api/v1/user/orders
```

> 每个订单包含 `items` 商品明细和 `status_text` 状态文本。

#### 订单详情

```
GET /api/v1/user/orders/:id
```

#### 取消订单

```
PUT /api/v1/user/orders/:id/cancel
```

> 仅 `待付款` 状态可取消，取消后恢复库存。

#### 确认收货

```
PUT /api/v1/user/orders/:id/confirm
```

> 仅 `待收货` 状态可确认。

#### 支付订单

```
PUT /api/v1/user/orders/:id/pay
```

> 仅 `待付款` 状态可支付。支付后赠送积分（1 元 = 1 积分），自动更新会员等级。

#### 订单状态码

| 状态码 | 文本 |
|--------|------|
| 0 | 待付款 |
| 1 | 待发货 |
| 2 | 待收货 |
| 3 | 已完成 |
| 4 | 已评价 |
| 5 | 已取消 |

---

### 2.5 评价

#### 发表评价

```
POST /api/v1/user/orders/:id/review
```

**请求体：**

```json
{
  "flower_id": 1,
  "rating": 5,
  "content": "鲜花很新鲜，包装精美！"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| flower_id | int | ✅ | 鲜花 ID |
| rating | int | ✅ | 评分（1-5） |
| content | string | — | 评价内容 |

> 仅 `已完成` 状态订单可评价，评价后订单状态变为「已评价」。

#### 我的评价

```
GET /api/v1/user/reviews
```

---

### 会员等级

| 等级 | 所需积分 |
|------|----------|
| 0 (普通会员) | 0 - 499 |
| 1 (银卡会员) | 500 - 1999 |
| 2 (金卡会员) | 2000 - 4999 |
| 3 (钻石会员) | ≥ 5000 |

---

## 三、管理端接口（需要管理员权限）

> **需携带 Header：** `Authorization: Bearer <admin_token>`  
> 普通用户 token 访问会返回 `403 Forbidden`

### 3.1 仪表盘

#### 概览数据

```
GET /api/v1/admin/dashboard
```

**响应：**

```json
{
  "code": 200,
  "data": {
    "today_revenue": 15800.00,
    "today_orders": 23,
    "pending_orders": 5,
    "new_users": 8,
    "low_stock": 3,
    "revenue_growth": 12.5
  }
}
```

#### 图表数据

```
GET /api/v1/admin/dashboard/charts
```

**响应：**

```json
{
  "code": 200,
  "data": {
    "revenue_days": ["06-18", "06-19", "06-20", "06-21", "06-22", "06-23", "06-24"],
    "revenue_values": [12800, 15200, 11000, 16500, 14800, 13200, 15800],
    "top_flowers": [
      { "name": "红玫瑰", "value": 45 },
      { "name": "康乃馨", "value": 38 }
    ]
  }
}
```

---

### 3.2 鲜花管理

#### 列表

```
GET /api/v1/admin/flowers
```

> 返回所有鲜花（含下架）。

#### 新增

```
POST /api/v1/admin/flowers
```

**请求体（全部字段可选填）：**

```json
{
  "name": "新品鲜花",
  "category_id": 1,
  "main_image": "/uploads/xxx.jpg",
  "detail_images": "["/uploads/a.jpg","/uploads/b.jpg"]",
  "price": 199.00,
  "meaning": "花语描述",
  "stock": 100,
  "status": 1,
  "is_recommended": 0
}
```

#### 更新

```
PUT /api/v1/admin/flowers/:id
```

> 可部分更新。

#### 删除

```
DELETE /api/v1/admin/flowers/:id
```

#### 上架/下架

```
PUT /api/v1/admin/flowers/:id/status
```

```json
{ "status": 0 }
```

> `1` = 上架，`0` = 下架。

---

### 3.3 分类管理

#### 列表

```
GET /api/v1/admin/categories
```

> 扁平列表，按 `sort_order` 排序。

#### 新增

```
POST /api/v1/admin/categories
```

```json
{
  "name": "新品分类",
  "description": "描述",
  "parent_id": null,
  "sort_order": 10
}
```

#### 更新

```
PUT /api/v1/admin/categories/:id
```

#### 删除

```
DELETE /api/v1/admin/categories/:id
```

---

### 3.4 订单管理

#### 列表

```
GET /api/v1/admin/orders
```

> 包含用户信息（`username`、`user_phone`）。

#### 发货

```
PUT /api/v1/admin/orders/:id/ship
```

```json
{
  "express_company": "顺丰速运",
  "express_no": "SF1234567890"
}
```

> 仅 `待发货` 状态可操作。

#### 取消订单

```
PUT /api/v1/admin/orders/:id/cancel
```

> 管理员取消会恢复库存，`已发货`/`已完成`/`已评价`/`已取消` 状态不可取消。

---

### 3.5 用户管理

#### 列表

```
GET /api/v1/admin/users
```

> 仅返回 `role=user` 的普通用户。

#### 更新用户

```
PUT /api/v1/admin/users/:id
```

```json
{
  "username": "新昵称",
  "phone": "13900001111",
  "points": 500,
  "member_level": 1,
  "add_points": 100
}
```

| 字段 | 说明 |
|------|------|
| points | 直接设置积分值 |
| add_points | 增量调整（正数增加，负数扣减） |
| member_level | 手动设置会员等级 |

---

### 3.6 评价管理

#### 列表

```
GET /api/v1/admin/reviews
```

> 包含评价人 `username`。

#### 删除

```
DELETE /api/v1/admin/reviews/:id
```

---

### 3.7 图片上传

```
POST /api/v1/admin/upload
```

**请求：** `multipart/form-data`

| 字段 | 类型 | 说明 |
|------|------|------|
| file | File | 图片文件 |

**响应：**

```json
{
  "code": 200,
  "data": { "url": "/uploads/1719234567890123456.jpg" }
}
```

---

## 四、认证说明

### Token 获取

登录成功后返回 JWT Token，在后续请求中通过 Header 传递：

```
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
```

### Token 载荷

```json
{
  "user_id": 1,
  "phone": "13800138000",
  "role": "user"
}
```

### 接口权限矩阵

| 前缀 | 需要登录 | 需要管理员 |
|------|----------|------------|
| `/api/v1/public/*` | ❌ | ❌ |
| `/api/v1/user/*` | ✅ | ❌ |
| `/api/v1/admin/*` | ✅ | ✅ |

---

## 五、测试用例

### 5.1 注册流程

```bash
# 1. 获取验证码
curl -s http://localhost:8080/api/v1/public/captcha | jq

# 2. 注册（替换 captcha_id 和 captcha_ans）
curl -X POST http://localhost:8080/api/v1/public/register \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "13800138000",
    "username": "测试用户",
    "password": "123456",
    "captcha_id": "<captcha_id>",
    "captcha_ans": "<验证码>"
  }'
```

### 5.2 登录并获取 Token

```bash
# 1. 获取验证码
curl -s http://localhost:8080/api/v1/public/captcha | jq

# 2. 登录
curl -X POST http://localhost:8080/api/v1/public/login \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "13800138000",
    "password": "123456",
    "captcha_id": "<captcha_id>",
    "captcha_ans": "<验证码>"
  }'
```

### 5.3 用户操作（携带 Token）

```bash
TOKEN="<从登录接口获取的token>"

# 查看鲜花列表
curl -s http://localhost:8080/api/v1/public/flowers?page=1&size=10 | jq

# 查看分类
curl -s http://localhost:8080/api/v1/public/categories | jq

# 查看个人信息
curl -s http://localhost:8080/api/v1/user/profile \
  -H "Authorization: Bearer $TOKEN" | jq

# 添加收货地址
curl -X POST http://localhost:8080/api/v1/user/addresses \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "张三",
    "phone": "13800138000",
    "province": "浙江省",
    "city": "杭州市",
    "district": "西湖区",
    "detail": "文三路 123 号",
    "is_default": true
  }'

# 添加到购物车
curl -X POST http://localhost:8080/api/v1/user/cart \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"flower_id": 1, "quantity": 2}'

# 查看购物车
curl -s http://localhost:8080/api/v1/user/cart \
  -H "Authorization: Bearer $TOKEN" | jq

# 创建订单
curl -X POST http://localhost:8080/api/v1/user/orders \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "address_id": 1,
    "cart_item_ids": [1, 2],
    "delivery_date": "2024-06-25",
    "greeting_msg": "生日快乐！",
    "use_points": 0
  }'

# 查看订单
curl -s http://localhost:8080/api/v1/user/orders \
  -H "Authorization: Bearer $TOKEN" | jq

# 支付订单
curl -X PUT http://localhost:8080/api/v1/user/orders/1/pay \
  -H "Authorization: Bearer $TOKEN"

# 确认收货
curl -X PUT http://localhost:8080/api/v1/user/orders/1/confirm \
  -H "Authorization: Bearer $TOKEN"

# 评价
curl -X POST http://localhost:8080/api/v1/user/orders/1/review \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"flower_id": 1, "rating": 5, "content": "非常好！"}'
```

### 5.4 管理员操作

```bash
ADMIN_TOKEN="<管理员的token>"

# 仪表盘
curl -s http://localhost:8080/api/v1/admin/dashboard \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq

# 图表
curl -s http://localhost:8080/api/v1/admin/dashboard/charts \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq

# 发货
curl -X PUT http://localhost:8080/api/v1/admin/orders/1/ship \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"express_company": "顺丰速运", "express_no": "SF1234567890"}'

# 上传图片
curl -X POST http://localhost:8080/api/v1/admin/upload \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -F "file=@/path/to/image.jpg"
```
