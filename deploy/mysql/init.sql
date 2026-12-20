-- Doppio 咖啡点单 SaaS · 初始化脚本
-- 表结构、规格模板与平台管理员种子数据

SET NAMES utf8mb4;

-- ========== 商家与门店 ==========

CREATE TABLE IF NOT EXISTS merchants (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  name VARCHAR(32) NOT NULL COMMENT '商家名称',
  contact_name VARCHAR(32) NOT NULL COMMENT '负责人姓名',
  contact_phone VARCHAR(20) NOT NULL DEFAULT '' COMMENT '联系电话',
  status VARCHAR(16) NOT NULL DEFAULT 'pending' COMMENT 'pending|active|disabled',
  reviewed_by BIGINT UNSIGNED NULL COMMENT '审核人 admin_users.id',
  reviewed_at DATETIME NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  PRIMARY KEY (id),
  KEY idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商家（租户）';

CREATE TABLE IF NOT EXISTS stores (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  merchant_id BIGINT UNSIGNED NOT NULL,
  name VARCHAR(32) NOT NULL COMMENT '门店名称（如 静安寺店）',
  address VARCHAR(64) NOT NULL COMMENT '店铺地址',
  open_time TIME NOT NULL COMMENT '营业开始',
  close_time TIME NOT NULL COMMENT '营业结束',
  delivery_fee_cents BIGINT NOT NULL DEFAULT 0 COMMENT '每单配送费（分）',
  rating DECIMAL(2,1) NULL COMMENT '评分（平台录入）',
  latitude DECIMAL(10,7) NULL,
  longitude DECIMAL(10,7) NULL,
  sort_order INT NOT NULL DEFAULT 0 COMMENT '未定位时的默认排序',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  PRIMARY KEY (id),
  KEY idx_merchant (merchant_id),
  KEY idx_sort (sort_order)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='门店';

CREATE TABLE IF NOT EXISTS admin_users (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  merchant_id BIGINT UNSIGNED NULL COMMENT '商家负责人所属商家；平台管理员为 NULL',
  username VARCHAR(32) NOT NULL,
  password_hash VARCHAR(255) NOT NULL,
  role VARCHAR(24) NOT NULL COMMENT 'platform_admin|merchant_owner',
  name VARCHAR(32) NOT NULL DEFAULT '',
  phone VARCHAR(20) NOT NULL DEFAULT '',
  status VARCHAR(16) NOT NULL DEFAULT 'enabled' COMMENT 'enabled|disabled',
  last_login_at DATETIME NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_username (username),
  KEY idx_merchant (merchant_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='管理端账号';

-- ========== 顾客与账户 ==========

CREATE TABLE IF NOT EXISTS customers (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  phone VARCHAR(20) NOT NULL COMMENT '登录唯一标识',
  name VARCHAR(32) NOT NULL DEFAULT '',
  status VARCHAR(16) NOT NULL DEFAULT 'active' COMMENT 'active|disabled',
  last_login_at DATETIME NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_phone (phone)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='顾客';

CREATE TABLE IF NOT EXISTS customer_identities (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  customer_id BIGINT UNSIGNED NOT NULL,
  provider VARCHAR(24) NOT NULL COMMENT 'wechat_mini（一期预留，不写入）',
  openid VARCHAR(64) NOT NULL,
  unionid VARCHAR(64) NOT NULL DEFAULT '',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_provider_openid (provider, openid),
  KEY idx_customer (customer_id),
  KEY idx_unionid (unionid)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='顾客第三方身份（一期预留，不写入）';

CREATE TABLE IF NOT EXISTS customer_addresses (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  customer_id BIGINT UNSIGNED NOT NULL,
  contact_name VARCHAR(32) NOT NULL COMMENT '联系人',
  contact_phone VARCHAR(20) NOT NULL COMMENT '手机号码',
  detail_address VARCHAR(128) NOT NULL COMMENT '详细地址',
  is_default TINYINT(1) NOT NULL DEFAULT 0,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_customer (customer_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='顾客收货地址';

CREATE TABLE IF NOT EXISTS customer_favorites (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  customer_id BIGINT UNSIGNED NOT NULL,
  merchant_id BIGINT UNSIGNED NOT NULL,
  store_id BIGINT UNSIGNED NOT NULL,
  product_id BIGINT UNSIGNED NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_customer_product (customer_id, product_id),
  KEY idx_store (store_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='顾客商品收藏';

-- ========== 商品目录 ==========

CREATE TABLE IF NOT EXISTS categories (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  merchant_id BIGINT UNSIGNED NOT NULL,
  store_id BIGINT UNSIGNED NOT NULL,
  name VARCHAR(32) NOT NULL,
  sort_order INT NOT NULL DEFAULT 0,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_store_name (store_id, name),
  KEY idx_merchant (merchant_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='门店商品分类';

CREATE TABLE IF NOT EXISTS products (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  merchant_id BIGINT UNSIGNED NOT NULL,
  store_id BIGINT UNSIGNED NOT NULL,
  category_id BIGINT UNSIGNED NOT NULL,
  name VARCHAR(64) NOT NULL,
  flavor_note VARCHAR(64) NOT NULL DEFAULT '' COMMENT '风味描述',
  base_price_cents BIGINT NOT NULL COMMENT '基础售价（分）',
  image_url VARCHAR(255) NOT NULL DEFAULT '',
  temperature_type VARCHAR(16) NOT NULL DEFAULT 'hot' COMMENT 'hot|cold|both',
  status VARCHAR(16) NOT NULL DEFAULT 'on_sale' COMMENT 'on_sale|off_shelf',
  sort_order INT NOT NULL DEFAULT 0,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  PRIMARY KEY (id),
  KEY idx_store_status (store_id, status, category_id),
  KEY idx_merchant (merchant_id),
  KEY idx_category (category_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品';

CREATE TABLE IF NOT EXISTS spec_groups (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  code VARCHAR(32) NOT NULL COMMENT 'cup_size|temperature|addon',
  name VARCHAR(32) NOT NULL COMMENT '杯型|温度|加料',
  select_type VARCHAR(16) NOT NULL COMMENT 'single|multi',
  required TINYINT(1) NOT NULL DEFAULT 1,
  sort_order INT NOT NULL DEFAULT 0,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_code (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='规格组（平台内置模板）';

CREATE TABLE IF NOT EXISTS spec_options (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  group_id BIGINT UNSIGNED NOT NULL,
  name VARCHAR(32) NOT NULL COMMENT '如 中杯 / 热 / 加一份浓缩',
  spec_label VARCHAR(32) NOT NULL DEFAULT '' COMMENT '如 360ml',
  price_delta_cents BIGINT NOT NULL DEFAULT 0 COMMENT '加价（分）',
  applicable_temperature VARCHAR(16) NOT NULL DEFAULT 'any' COMMENT 'any|hot|cold',
  status VARCHAR(16) NOT NULL DEFAULT 'active' COMMENT 'active|disabled',
  sort_order INT NOT NULL DEFAULT 0,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_group_sort (group_id, sort_order)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='规格选项';

CREATE TABLE IF NOT EXISTS product_spec_groups (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  product_id BIGINT UNSIGNED NOT NULL,
  group_id BIGINT UNSIGNED NOT NULL,
  sort_order INT NOT NULL DEFAULT 0,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_product_group (product_id, group_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品绑定的规格组';

CREATE TABLE IF NOT EXISTS files (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  merchant_id BIGINT UNSIGNED NULL,
  uploader_type VARCHAR(16) NOT NULL COMMENT 'merchant|platform',
  uploader_id BIGINT UNSIGNED NOT NULL,
  original_name VARCHAR(128) NOT NULL DEFAULT '',
  storage_path VARCHAR(255) NOT NULL COMMENT '本地存储相对路径，后续可切对象存储',
  mime_type VARCHAR(64) NOT NULL DEFAULT '',
  size_bytes BIGINT UNSIGNED NOT NULL DEFAULT 0,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_merchant (merchant_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='上传文件';

-- ========== 订单与履约 ==========

CREATE TABLE IF NOT EXISTS orders (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  order_no VARCHAR(32) NOT NULL COMMENT '业务订单号：yyyyMMdd + 6 位日流水',
  merchant_id BIGINT UNSIGNED NOT NULL,
  store_id BIGINT UNSIGNED NOT NULL,
  customer_id BIGINT UNSIGNED NOT NULL,
  fulfillment_mode VARCHAR(16) NOT NULL COMMENT 'pickup|delivery',
  status VARCHAR(24) NOT NULL DEFAULT 'pending_accept'
    COMMENT 'pending_accept|preparing|ready|delivering|completed|cancelled',
  time_mode VARCHAR(16) NOT NULL COMMENT 'asap|reserved',
  expected_start_at DATETIME NOT NULL COMMENT '预计取餐时点或送达时段开始',
  expected_end_at DATETIME NOT NULL COMMENT '预计取餐点或送达时段结束',
  pickup_code VARCHAR(8) NOT NULL DEFAULT '' COMMENT '取餐码 A001 / 配送码 D001',
  business_date DATE NOT NULL COMMENT '下单自然日，用于取餐码重置',
  contact_name VARCHAR(32) NOT NULL DEFAULT '' COMMENT '配送联系人快照',
  contact_phone VARCHAR(20) NOT NULL DEFAULT '' COMMENT '配送电话快照',
  address_detail VARCHAR(128) NOT NULL DEFAULT '' COMMENT '配送地址快照',
  note VARCHAR(64) NOT NULL DEFAULT '' COMMENT '订单备注',
  items_amount_cents BIGINT NOT NULL COMMENT '商品小计（分）',
  delivery_fee_cents BIGINT NOT NULL DEFAULT 0 COMMENT '配送费（分）',
  total_amount_cents BIGINT NOT NULL COMMENT '合计（分）',
  pay_status VARCHAR(16) NOT NULL DEFAULT 'unpaid' COMMENT 'unpaid|paid|refunded（二期启用）',
  cancelled_at DATETIME NULL,
  cancelled_by VARCHAR(16) NOT NULL DEFAULT '' COMMENT 'customer|merchant',
  cancel_reason VARCHAR(128) NOT NULL DEFAULT '',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_order_no (order_no),
  UNIQUE KEY uk_store_date_code (store_id, business_date, pickup_code),
  KEY idx_store_status_created (store_id, status, created_at),
  KEY idx_merchant_created (merchant_id, created_at),
  KEY idx_customer_created (customer_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单';

CREATE TABLE IF NOT EXISTS order_items (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  order_id BIGINT UNSIGNED NOT NULL,
  merchant_id BIGINT UNSIGNED NOT NULL,
  store_id BIGINT UNSIGNED NOT NULL,
  product_id BIGINT UNSIGNED NOT NULL,
  product_name VARCHAR(64) NOT NULL COMMENT '下单时商品名快照',
  image_url VARCHAR(255) NOT NULL DEFAULT '' COMMENT '下单时配图快照',
  spec_text VARCHAR(128) NOT NULL DEFAULT '' COMMENT '规格文本快照，如 中杯 · 热 · 加一份浓缩',
  options_snapshot JSON NULL COMMENT '规格选项明细（组名/选项名/加价）',
  unit_price_cents BIGINT NOT NULL COMMENT '成交单价（分）',
  qty INT NOT NULL,
  line_amount_cents BIGINT NOT NULL COMMENT '行金额（分）',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_order (order_id),
  KEY idx_store_product (store_id, product_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单行';

CREATE TABLE IF NOT EXISTS order_status_logs (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  order_id BIGINT UNSIGNED NOT NULL,
  from_status VARCHAR(24) NOT NULL DEFAULT '',
  to_status VARCHAR(24) NOT NULL,
  operator_type VARCHAR(16) NOT NULL COMMENT 'customer|merchant|platform|system',
  operator_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
  remark VARCHAR(128) NOT NULL DEFAULT '',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_order (order_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单状态流转日志';

CREATE TABLE IF NOT EXISTS payments (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  order_no VARCHAR(32) NOT NULL,
  merchant_id BIGINT UNSIGNED NOT NULL,
  channel VARCHAR(24) NOT NULL DEFAULT '' COMMENT 'wechat 等（二期启用）',
  amount_cents BIGINT NOT NULL,
  status VARCHAR(24) NOT NULL DEFAULT 'pending' COMMENT 'pending|paid|refunded|closed',
  transaction_no VARCHAR(64) NOT NULL DEFAULT '',
  paid_at DATETIME NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_order_no (order_no),
  KEY idx_merchant (merchant_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='支付记录（一期预留，不写入）';

-- ========== 初始化数据 ==========

-- 规格组（平台内置模板）
INSERT INTO spec_groups (id, code, name, select_type, required, sort_order) VALUES
(1, 'cup_size',    '杯型', 'single', 1, 1),
(2, 'temperature', '温度', 'single', 1, 2),
(3, 'addon',       '加料', 'multi',  0, 3)
ON DUPLICATE KEY UPDATE name = VALUES(name);

-- 杯型选项
INSERT INTO spec_options (group_id, name, spec_label, price_delta_cents, applicable_temperature, sort_order) VALUES
(1, '中杯',   '360ml', 0,   'any', 1),
(1, '大杯',   '480ml', 300, 'any', 2),
(1, '超大杯', '600ml', 600, 'any', 3)
ON DUPLICATE KEY UPDATE name = VALUES(name);

-- 温度选项（按商品 temperature_type 过滤）
INSERT INTO spec_options (group_id, name, price_delta_cents, applicable_temperature, sort_order) VALUES
(2, '热',     0, 'hot',  1),
(2, '温热',   0, 'hot',  2),
(2, '冰',     0, 'hot',  3),
(2, '正常冰', 0, 'cold', 4),
(2, '少冰',   0, 'cold', 5),
(2, '去冰',   0, 'cold', 6)
ON DUPLICATE KEY UPDATE name = VALUES(name);

-- 加料选项
INSERT INTO spec_options (group_id, name, price_delta_cents, applicable_temperature, sort_order) VALUES
(3, '加一份浓缩', 400, 'any', 1),
(3, '加燕麦奶',   300, 'any', 2)
ON DUPLICATE KEY UPDATE name = VALUES(name);

-- 平台管理员种子账号：admin / admin123（上线前请修改密码）
INSERT INTO admin_users (merchant_id, username, password_hash, role, name, status) VALUES
(NULL, 'admin', '$2a$10$lS/2YZ8.4o5eLJQEYV7rGenNNZ9aNFc/mTAY5LlGrVqIOv1w4NXAO', 'platform_admin', '平台管理员', 'enabled')
ON DUPLICATE KEY UPDATE username = VALUES(username);

-- ========== 示例商家、门店、负责人账号与商品（演示数据，上线前请清理） ==========

INSERT INTO merchants (id, name, contact_name, contact_phone, status, reviewed_by, reviewed_at) VALUES
(1, '拾光咖啡', '林屿', '13800000001', 'active', 1, NOW()),
(2, '山野制所', '方晓', '13800000002', 'active', 1, NOW()),
(3, '白昼咖啡', '陈嘉', '13800000003', 'active', 1, NOW()),
(4, '浅焙日记', '周澄', '13800000004', 'pending', NULL, NULL)
ON DUPLICATE KEY UPDATE name = VALUES(name), status = VALUES(status);

INSERT INTO stores (id, merchant_id, name, address, open_time, close_time, delivery_fee_cents, rating, latitude, longitude, sort_order) VALUES
(1, 1, '静安寺店', '愚园路 168 号 1 层 A 室', '08:00:00', '20:00:00', 500, 4.9, 31.2230000, 121.4450000, 1),
(2, 2, '愚园路店', '愚园路 518 号', '08:30:00', '19:00:00', 600, 4.8, 31.2255000, 121.4480000, 2),
(3, 3, '安福路店', '安福路 96 号', '09:00:00', '21:00:00', 500, 4.9, 31.2150000, 121.4530000, 3),
(4, 4, '长乐路店', '长乐路 88 号', '09:00:00', '18:00:00', 500, NULL, NULL, NULL, 4)
ON DUPLICATE KEY UPDATE name = VALUES(name), address = VALUES(address);

-- 示例商家负责人账号：shiguang / shanye / baizhou / qianbei，密码均为 secret123（上线前请修改）
INSERT INTO admin_users (merchant_id, username, password_hash, role, name, phone, status) VALUES
(1, 'shiguang', '$2a$10$Au2ZyhpCR1PyKiQn.32IW.iJL71lbUZuXBkKC3Jlz6q8SwA6UQ4Gi', 'merchant_owner', '林屿', '13800000001', 'enabled'),
(2, 'shanye',   '$2a$10$Au2ZyhpCR1PyKiQn.32IW.iJL71lbUZuXBkKC3Jlz6q8SwA6UQ4Gi', 'merchant_owner', '方晓', '13800000002', 'enabled'),
(3, 'baizhou',  '$2a$10$Au2ZyhpCR1PyKiQn.32IW.iJL71lbUZuXBkKC3Jlz6q8SwA6UQ4Gi', 'merchant_owner', '陈嘉', '13800000003', 'enabled'),
(4, 'qianbei',  '$2a$10$Au2ZyhpCR1PyKiQn.32IW.iJL71lbUZuXBkKC3Jlz6q8SwA6UQ4Gi', 'merchant_owner', '周澄', '13800000004', 'enabled')
ON DUPLICATE KEY UPDATE name = VALUES(name), phone = VALUES(phone);

-- 每个门店默认分类（拿铁 / 美式 / 特调）
INSERT INTO categories (id, merchant_id, store_id, name, sort_order) VALUES
(1, 1, 1, '拿铁', 1), (2, 1, 1, '美式', 2), (3, 1, 1, '特调', 3),
(4, 2, 2, '拿铁', 1), (5, 2, 2, '美式', 2), (6, 2, 2, '特调', 3),
(7, 3, 3, '拿铁', 1), (8, 3, 3, '美式', 2), (9, 3, 3, '特调', 3),
(10, 4, 4, '拿铁', 1), (11, 4, 4, '美式', 2), (12, 4, 4, '特调', 3)
ON DUPLICATE KEY UPDATE name = VALUES(name);

-- 示例商品
INSERT INTO products (id, merchant_id, store_id, category_id, name, flavor_note, base_price_cents, image_url, temperature_type, status, sort_order) VALUES
(1, 1, 1, 1, '燕麦拿铁', '燕麦奶 · 双份浓缩', 2800, '/uploads/latte.png', 'hot', 'on_sale', 1),
(2, 1, 1, 2, '柚香冰美式', '西柚 · 中浅烘焙', 2400, '/uploads/orange.png', 'cold', 'on_sale', 2),
(3, 1, 1, 1, '抹茶拿铁', '宇治抹茶 · 鲜奶', 3000, '/uploads/matcha.png', 'hot', 'on_sale', 3),
(4, 2, 2, 5, '山野冷萃', '冷萃 · 柑橘尾韵', 2600, '/uploads/cold.png', 'cold', 'on_sale', 1),
(5, 2, 2, 4, '桂花拿铁', '桂花 · 鲜奶', 2900, '/uploads/latte.png', 'hot', 'on_sale', 2),
(6, 3, 3, 8, '白昼美式', '坚果 · 黑巧', 2200, '/uploads/black.png', 'hot', 'on_sale', 1),
(7, 3, 3, 7, '燕麦 Dirty', '燕麦奶 · 浓缩', 3200, '/uploads/iced.png', 'both', 'on_sale', 2),
(8, 3, 3, 9, '栀子气泡美式', '栀子 · 气泡美式', 2800, '/uploads/orange.png', 'cold', 'on_sale', 3)
ON DUPLICATE KEY UPDATE name = VALUES(name), base_price_cents = VALUES(base_price_cents), image_url = VALUES(image_url);

-- 示例商品自动绑定全部内置规格组
INSERT INTO product_spec_groups (product_id, group_id, sort_order)
SELECT p.id, g.id, g.sort_order
FROM products p
CROSS JOIN spec_groups g
WHERE p.id BETWEEN 1 AND 8
ON DUPLICATE KEY UPDATE sort_order = VALUES(sort_order);
