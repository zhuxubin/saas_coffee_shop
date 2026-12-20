# Doppio 咖啡点单与 SaaS 管理平台

面向咖啡商家的多租户点单与履约系统：顾客在线选店、定制饮品、到店自取或预约配送；商家处理订单、维护商品与门店；平台管理员审核商家并跨商家查看订单与经营数据。

## 功能概览

### 顾客端（H5，移动端优先）

- **门店**：授权定位后按距离排序，未授权时按默认顺序展示；展示评分、配送费、营业时间与门店配图；切换门店且购物袋非空时二次确认。
- **菜单与商品**：按分类筛选饮品，展示风味描述、售价与服务端返回的商品配图；商品详情支持杯型、温度（随冷热属性过滤）、加料选择并实时计价；支持收藏与取消收藏。
- **购物袋**：本地持久化，同商品同规格合并数量，可增减数量、查看小计/配送费/合计，并提供「再来一杯」加购推荐。
- **下单**：支持「到店自取」（尽快取餐或预约时点）与「预约配送」（多条收货地址、默认地址、今天/明天的 30 分钟送达时段）；提交前校验商品状态、价格、门店与时段变化。
- **订单履约**：展示取餐码、条形码、配送进度与四步状态；待接单阶段可取消；支持历史订单列表与订单详情。
- **账户**：手机号验证码登录（演示环境固定验证码 `123456`，需先获取验证码）。

### 商家工作台

- 账号密码登录，按商家租户隔离数据。
- **经营概览**：营业额、订单数、待接单、在售商品及环比，近 7 / 30 天营业额趋势、热销饮品与最新订单。
- **订单管理**：按状态筛选、按订单号/商品/顾客搜索、分页；推进订单状态（接单 → 制作完成 → 确认取餐 / 接单 → 开始配送 → 确认送达），待接单阶段可拒单。
- **商品管理**：搜索、按上下架状态筛选、分页；新增/编辑商品名称、风味描述、分类、售价、温度类型与配图；图片上传与一键上下架。
- **店铺设置**：修改商家名称、门店名称、地址、营业时间与配送费。

### 平台管理中心

- **平台概览**：交易总额、订单数、营业商家、待审核商家及环比，近 7 / 30 天交易额趋势、商家交易排行与最新订单。
- **商家管理**：创建商家（含负责人账号与门店）、审核入驻（通过/不予通过）、停用或恢复商家、搜索筛选。
- **平台订单**：跨商家查看、筛选、搜索平台订单与详情（只读，不推进履约状态）。

### 通用能力

- 多租户隔离（业务表携带 `merchant_id` + 服务端令牌注入过滤）、角色路由与 JWT 鉴权。
- Redis 承担验证码、订单流水号与概览缓存；RabbitMQ 已编排就绪，事件当前走进程内发布。
- 商品图片支持管理端上传（`/uploads/:name`），内置种子配图随仓库版本管理。

## 端与应用

| 端 | 目录 | 本地地址 | 说明 |
| --- | --- | --- | --- |
| 顾客端 | `apps/customer-uniapp` | http://127.0.0.1:5174 | uni-app 多端工程，一期交付 H5，保留小程序 / App 打包能力 |
| 管理端 | `apps/admin-web` | http://127.0.0.1:5173 | 商家工作台（`/merchant/*`）与平台管理中心（`/admin/*`）合并为一个 SPA |
| 后端 API | `apps/server` | http://127.0.0.1:8888 | go-zero 模块化单体，按 `/api/customer`、`/api/merchant`、`/api/admin` 分组 |
| 设计原型 | `ui/` | 直接打开 `ui/index.html` | 三端交互原型、设计截图（`ui/screens/`）与素材 |

```text
.
├── apps/
│   ├── customer-uniapp/   # 顾客端 uni-app（Vue3 + TS + Pinia）
│   ├── admin-web/         # 商家工作台 + 平台管理中心（React + Ant Design）
│   └── server/            # 后端 API（Go + go-zero）
├── deploy/                # docker-compose 与 MySQL 初始化 / 种子数据
├── ui/                    # 原型源码、素材与设计截图
├── docs/                  # ADR、开发运行手册、领域文档
├── CONTEXT.md             # 领域术语表
├── CODING_STANDARDS.md    # 实现与 Review 硬规则
└── README.md
```

## 技术栈

| 层次 | 技术 |
| --- | --- |
| 顾客端 | uni-app（Vue 3.4 + TypeScript 5.4 + Pinia 2 + Vite 5），自定义玻璃拟态组件与内联 SVG 图标 |
| 管理端 | React 19 + TypeScript 5.9 + Ant Design 6 + React Router 7 + Axios + dayjs + Vite 7 |
| 后端 | Go 1.25 + go-zero 1.11 + go-sql-driver/mysql + golang-jwt v5 + bcrypt，按领域分包的模块化单体 |
| 数据与中间件 | MySQL 8.0（宿主机 `3307`）、Redis 7（`6380`）、RabbitMQ 3.13（`5672` / 管理台 `15672`，首期预留） |
| 运行环境 | Docker Compose 编排依赖；三端本地 Vite / go run 联调 |

## 快速开始

### 环境要求

- Docker（运行 MySQL / Redis / RabbitMQ）
- Go 1.25+（如本机工具链版本较新，可使用 `GOTOOLCHAIN=local`）
- Node.js 20+ 与 npm

### 1. 启动依赖

```bash
docker compose -f deploy/docker-compose.yml up -d
```

| 服务 | 地址 | 账号 |
| --- | --- | --- |
| MySQL | `127.0.0.1:3307`，库 `doppio` | 应用 `doppio / doppio_pass`，root `root / doppio_root` |
| Redis | `127.0.0.1:6380` | 无密码 |
| RabbitMQ | `127.0.0.1:5672`，管理台 `http://127.0.0.1:15672` | `guest / guest` |

`deploy/mysql/init.sql` 仅首次初始化数据卷时执行；需要按种子数据从零重建时：

```bash
docker compose -f deploy/docker-compose.yml down -v
docker compose -f deploy/docker-compose.yml up -d
```

### 2. 启动后端

```bash
cd apps/server
GOTOOLCHAIN=local go run coffee.go -f etc/coffee-api.yaml
```

### 3. 启动顾客端与管理端

```bash
# 顾客端 H5 → http://127.0.0.1:5174/#/pages/menu/index
cd apps/customer-uniapp && npm install && npm run dev:h5

# 管理端 → http://127.0.0.1:5173
cd apps/admin-web && npm install && npm run dev
```

两端 Vite 已将 `/api`、`/uploads` 代理到 `http://127.0.0.1:8888`。

### 演示账号

- **顾客端**：任意 11 位手机号，先点击「获取验证码」，再输入固定码 `123456`（验证码由后端写入 Redis）。
- **平台管理员**：`admin / admin123`。
- **商家负责人**：`shiguang`、`shanye`、`baizhou`、`qianbei`，密码均为 `secret123`。

更多端口、种子数据与排障说明见 [docs/dev-runbook.md](docs/dev-runbook.md)。

## 开发与校验

```bash
# 顾客端
cd apps/customer-uniapp && npm run typecheck && npm run build:h5

# 管理端
cd apps/admin-web && npm run typecheck && npm run build

# 后端
cd apps/server && GOTOOLCHAIN=local go test ./...
```

开发约定：

- 领域术语以 [CONTEXT.md](CONTEXT.md) 为准；架构与范围决策见 [docs/adr/](docs/adr/)。
- 实现与 Review 的硬规则见 [CODING_STANDARDS.md](CODING_STANDARDS.md)。
- 顾客端视觉与交互以 [ui/](ui/) 原型为权威设计源，改动后按 390×844 视口对照 `ui/screens/` 截图并回归主流程。
- 本地启动、演示账号与常见问题见 [docs/dev-runbook.md](docs/dev-runbook.md)。

## 项目截图

以下截图来自 `ui/screens/` 设计原型，完整列表见 [ui/README.md](ui/README.md)。

### 顾客端 · 咖啡菜单 / 定制饮品 / 购物袋 / 取餐进度

![顾客端 · 咖啡菜单 / 定制饮品 / 购物袋 / 取餐进度](./ui/screens/01-mobile.png)

### 顾客端 · 选择门店 / 预约配送 / 送达时段 / 配送进度

![顾客端 · 选择门店 / 预约配送 / 送达时段 / 配送进度](./ui/screens/02-delivery.png)

### 顾客端 · 我的订单 / 查看进度 / 订单详情

![顾客端 · 我的订单 / 查看进度 / 订单详情](./ui/screens/11-customer-orders.png)

### 商家工作台 · 经营概览

![商家工作台 · 经营概览](./ui/screens/03-shop-overview.png)

### 商家工作台 · 订单管理

![商家工作台 · 订单管理](./ui/screens/04-shop-orders.png)

### 商家工作台 · 商品管理

![商家工作台 · 商品管理](./ui/screens/05-shop-products.png)

### 平台管理中心 · 平台概览

![平台管理中心 · 平台概览](./ui/screens/07-admin-overview.png)

### 平台管理中心 · 商家管理

![平台管理中心 · 商家管理](./ui/screens/08-admin-shops.png)

更多截图：

- [商家工作台 · 店铺设置](./ui/screens/06-shop-store.png)
- [平台管理中心 · 平台订单](./ui/screens/09-admin-orders.png)
- [业务流程图](./ui/screens/10-flow.png)
