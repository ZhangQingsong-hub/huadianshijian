# 🌸 花点时间 (Flower Time)

> 鲜花电商全栈项目 — Vue 3 + Go (Gin) + MySQL + Docker

在线演示：http://121.41.93.250

---

## ✨ 功能特性

### 用户端
- 🏠 首页 — 分类浏览、推荐花卉、搜索
- 🛒 购物车 — 加入购物车、修改数量、结算
- 📦 下单 — 选择地址、配送日期、贺卡留言
- 💰 支付 — 积分抵扣、模拟支付
- 📋 订单管理 — 查看订单、确认收货、取消、评价
- 👤 个人中心 — 修改资料、地址管理、我的评价

### 管理端
- 📊 数据看板 — 今日营收/订单/新增用户、近7天趋势图、热销TOP5
- 🌺 花卉管理 — 上下架、增删改查、库存管理
- 📂 分类管理 — 两级分类（父分类 + 子分类）
- 📦 订单管理 — 发货、取消订单
- 👥 用户管理 — 积分调整、会员等级
- ⭐ 评价管理 — 审核删除评价

---

## 📸 界面预览

### 登录页

![统一登录界面](image/统一登录界面.png)

### 用户主页

![用户主页](image/用户主页.png)

### 管理端

![管理员界面](image/管理员界面.png)

---

## 🛠 技术栈

| 层级 | 技术 |
|------|------|
| 前端 | Vue 3 (Composition API) + Vite + Pinia + Vue Router + ECharts + Axios |
| 后端 | Go 1.25 + Gin + GORM + JWT |
| 数据库 | MySQL 8.0 |
| 部署 | Docker + Docker Compose + Nginx |

---

## 🚀 快速开始

### 前提条件

- Go 1.21+
- Node.js 20+
- MySQL 8.0+
- Docker & Docker Compose（可选）

### 本地开发

```bash
# 1. 克隆项目
git clone https://github.com/ZhangQingsong-hub/huadianshijian.git
cd huadianshijian

# 2. 配置环境变量
cp .env.example .env
# 编辑 .env，填写你的数据库密码和 JWT 密钥

# 3. 启动后端（自动建库建表 + 种子数据）
cd backend
go run main.go
# 后端运行在 http://localhost:8080

# 4. 启动前端（新终端）
cd frontend-new
npm install
npm run dev
# 前端运行在 http://localhost:5173
```

### Docker 部署

```bash
cp .env.example .env
# 编辑 .env 填写密码
docker compose up -d
# 访问 http://localhost
```

---

## 📁 项目结构

```
├── backend/                # Go 后端
│   ├── config/             # 数据库配置 + 种子数据
│   ├── controllers/        # 控制器（API 逻辑）
│   ├── middleware/         # JWT 认证 + CORS 中间件
│   ├── models/             # GORM 数据模型
│   ├── routes/             # 路由注册
│   ├── utils/              # 工具函数
│   └── main.go             # 入口
├── frontend-new/           # Vue 3 前端
│   ├── src/
│   │   ├── api/            # Axios 封装
│   │   ├── components/     # 公共组件
│   │   ├── stores/         # Pinia 状态管理
│   │   ├── views/          # 页面组件
│   │   │   ├── user/       # 用户端页面
│   │   │   └── admin/      # 管理端页面
│   │   └── router/         # 路由配置
│   ├── nginx.conf          # Nginx 配置
│   └── Dockerfile
├── docker-compose.yml      # Docker 编排
├── init.sql                # 数据库初始化脚本
└── API.md                  # API 接口文档
```

---

## 📡 API 文档

详见 [API.md](API.md)

---

## 🔑 默认账号

| 角色 | 手机号 | 密码 |
|------|--------|------|
| 管理员 | 18272813432 | 88888888 |

---

## 📄 License

MIT License — 详见 [LICENSE](LICENSE)
