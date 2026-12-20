export interface AdminUser {
  id: number
  username: string
  name: string
  role: 'platform_admin' | 'merchant_owner'
  merchant_id: number | null
  status: string
}

export type MerchantStatus = 'pending' | 'active' | 'disabled'

export interface MerchantListItem {
  id: number
  name: string
  status: MerchantStatus
  contact_name: string
  contact_phone: string
  store_id: number | null
  store_name: string
  store_address: string
  on_sale_count: number
  open_time: string
  close_time: string
  delivery_fee_cents: number
  rating: number | null
  created_at: string
}

export interface PageData<T> {
  list: T[]
  total: number
  page: number
  page_size: number
}

export interface MerchantStoreInfo {
  merchant_id: number
  merchant_name: string
  merchant_status: MerchantStatus
  contact_name: string
  store_id: number
  store_name: string
  address: string
  open_time: string
  close_time: string
  delivery_fee_cents: number
}

export type MerchantAction = 'approve' | 'reject' | 'disable' | 'enable'

export interface Category {
  id: number
  name: string
}

export type ProductStatus = 'on_sale' | 'off_shelf'

export type TemperatureType = 'hot' | 'cold' | 'both'

export interface Product {
  id: number
  name: string
  flavor_note: string
  category_id: number
  category_name: string
  base_price_cents: number
  image_url: string
  temperature_type: TemperatureType
  status: ProductStatus
  sold_7d: number
}

export interface UploadResult {
  file_id: number
  url: string
}

export interface Envelope<T> {
  code: number
  message: string
  data: T
}

export type OrderStatus =
  | 'pending_accept'
  | 'preparing'
  | 'ready'
  | 'delivering'
  | 'completed'
  | 'cancelled'

export type FulfillmentMode = 'pickup' | 'delivery'
export type TimeMode = 'asap' | 'reserved'

export interface OrderItem {
  product_id: number
  product_name: string
  image_url: string
  spec_text: string
  unit_price_cents: number
  qty: number
  line_amount_cents: number
}

export interface MerchantOrder {
  id: number
  order_no: string
  status: OrderStatus
  fulfillment_mode: FulfillmentMode
  time_mode: TimeMode
  expected_start_at: string
  expected_end_at: string
  pickup_code: string
  business_date: string
  merchant_id: number
  merchant_name: string
  store_id: number
  store_name: string
  store_address: string
  customer_name: string
  customer_phone: string
  contact_name: string
  contact_phone: string
  address_detail: string
  note: string
  items_amount_cents: number
  delivery_fee_cents: number
  total_amount_cents: number
  created_at: string
  items: OrderItem[]
}

export interface MerchantOrderListData extends PageData<MerchantOrder> {
  pending_count: number
}

export type OrderAction =
  | 'accept'
  | 'reject'
  | 'ready'
  | 'start_delivery'
  | 'complete_pickup'
  | 'complete_delivery'

export interface OverviewTrendPoint {
  date: string
  amount_cents: number
}

export interface OverviewTopProduct {
  product_id: number
  name: string
  image_url: string
  sold_qty: number
}

export interface OverviewMerchantRanking {
  merchant_id: number
  merchant_name: string
  amount_cents: number
  order_count: number
}

export interface OverviewLatestOrder {
  id: number
  order_no: string
  status: OrderStatus
  fulfillment_mode: FulfillmentMode
  time_mode: TimeMode
  expected_start_at: string
  expected_end_at: string
  created_at: string
  total_amount_cents: number
  merchant_id: number
  merchant_name: string
  store_name: string
  first_product_name: string
  total_qty: number
  item_count: number
}

export interface MerchantOverview {
  period: 7 | 30
  start_date: string
  end_date: string
  revenue_cents: number
  revenue_change_percent: number
  order_count: number
  order_count_change_percent: number
  pending_count: number
  on_sale_count: number
  trend: OverviewTrendPoint[]
  top_products: OverviewTopProduct[]
  latest_orders: OverviewLatestOrder[]
}

export interface PlatformOverview {
  period: 7 | 30
  start_date: string
  end_date: string
  total_amount_cents: number
  total_amount_change_percent: number
  order_count: number
  order_count_change_percent: number
  active_merchant_count: number
  pending_merchant_count: number
  trend: OverviewTrendPoint[]
  merchant_ranking: OverviewMerchantRanking[]
  latest_orders: OverviewLatestOrder[]
}
