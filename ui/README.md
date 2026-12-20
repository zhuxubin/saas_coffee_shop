# Doppio 咖啡点单与 SaaS 管理原型

直接在浏览器打开 [index.html](index.html)。无需启动服务，移动端饮品图、图标和页面样式均保存在本地。移动文件时请保留整个 `ui` 目录。

[查看原型流程图](flow.html) · [打开全部设计图](screens/)

## 演示步骤

1. 在顾客端点击顶部店名选择商家。购买饮品时可切换杯型、温度、加料，并在购物袋增减数量。每次结算限一家店，购物袋有商品时换店会提示清空。
2. 在确认订单页选择到店自取或预约配送。自取可选择尽快取餐或预约时间，配送需填写地址并选择今天或明天的送达时段。
3. 提交订单后，通过底部切换栏进入商家后台。演示商家跟随顾客当前选择的门店。找到最新订单，依次操作接单、制作完成、确认取餐。配送订单则操作接单、开始配送、确认送达。
4. 每次操作后，通过后台顶部的角色切换栏返回顾客端即可查看状态变化。顾客也可以点击底部的订单图标，在「我的订单」里打开任意订单查看进度和详情。
5. 商家可在商品管理中新增、编辑、上下架商品，在店铺设置中修改门店地址、营业时间和配送费。总管理员可审核入驻、停用或恢复商家、查看各商家订单。

左右方向键可切换角色。可通过 `index.html?variant=app`、`index.html?variant=shop`、`index.html?variant=admin` 分别打开三个角色的初始页面。顾客端以 390 × 844 为设计基准，后台按桌面浏览器设计。

## PNG 设计图

| 页面 | 文件 |
| --- | --- |
| 顾客 · 咖啡菜单、定制饮品、购物袋、取餐进度 | [01-mobile.png](screens/01-mobile.png) |
| 顾客 · 门店、预约配送、送达时段、配送进度 | [02-delivery.png](screens/02-delivery.png) |
| 商家 · 经营概览 | [03-shop-overview.png](screens/03-shop-overview.png) |
| 商家 · 订单管理 | [04-shop-orders.png](screens/04-shop-orders.png) |
| 商家 · 商品管理 | [05-shop-products.png](screens/05-shop-products.png) |
| 商家 · 店铺设置 | [06-shop-store.png](screens/06-shop-store.png) |
| 总管理员 · 平台概览 | [07-admin-overview.png](screens/07-admin-overview.png) |
| 总管理员 · 商家管理 | [08-admin-shops.png](screens/08-admin-shops.png) |
| 总管理员 · 平台订单 | [09-admin-orders.png](screens/09-admin-orders.png) |
| 低保真线框、履约分支与角色说明 | [10-flow.png](screens/10-flow.png) |
| 顾客 · 我的订单、进度、订单详情 | [11-customer-orders.png](screens/11-customer-orders.png) |

## 演示范围

品牌、门店、价格、营业数据和时间均为示例。原型以 09:41 为演示时间，营业趋势和排名是模拟数据。三个角色在同一标签页内共享临时数据，刷新即重置。角色切换仅用于预览，未接入实际账号权限、支付、定位、配送或数据库，取餐条码为示意图。

顾客端界面位于 `mobile.js` 和 `style.css`，共用数据与入口位于 `common.js` 和 `prototype.js`。饮品、咖啡豆和外带包装使用 Blender 本地渲染，透明 PNG 位于 `assets/`。


## 后台源码和构建

商家后台和总管理员后台使用 [Ant Design](https://ant.design/docs/spec/introduce-cn) 6、React 19 和 Ant Design Charts。桌面端使用侧边导航，小屏点击顶部菜单按钮展开导航。后台中的角色切换栏用于演示，设计图中已隐藏。

后台源文件为 [admin-src/dashboard.jsx](admin-src/dashboard.jsx)，离线包为 `admin.js`。日常查看无需安装依赖。修改后台源码时，在 `ui/admin-src` 下执行 `npm ci` 和 `npm run build`，然后刷新原型。
