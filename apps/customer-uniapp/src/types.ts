export interface ApiEnvelope<T> {
  code: number
  message: string
  data: T
}

export interface Customer {
  id: number
  phone: string
  name: string
}

export interface LoginResult {
  token: string
  customer: Customer
}

export interface PublicStore {
  store_id: number
  merchant_id: number
  merchant_name: string
  store_name: string
  address: string
  rating: number | null
  delivery_fee_cents: number
  open_time: string
  close_time: string
  latitude: number | null
  longitude: number | null
  distance_meters: number | null
  cover_image_url: string
}

export interface StoreListData {
  list: PublicStore[]
  total: number
}

export interface BagItem {
  productId: number
  storeId: number
  name: string
  spec: string
  priceCents: number
  imageUrl?: string
  qty: number
  optionIds: number[]
}

export interface MenuCategory {
  id: number
  name: string
}

export type TemperatureType = 'hot' | 'cold' | 'both'

export interface MenuProduct {
  id: number
  category_id: number
  name: string
  flavor_note: string
  base_price_cents: number
  image_url: string
  temperature_type: TemperatureType
}

export interface MenuData {
  store_id: number
  categories: MenuCategory[]
  products: MenuProduct[]
}

export interface SpecOption {
  id: number
  name: string
  spec_label: string
  price_delta_cents: number
}

export interface SpecGroup {
  id: number
  code: string
  name: string
  select_type: 'single' | 'multi'
  required: boolean
  options: SpecOption[]
}

export type ProductStatus = 'on_sale' | 'off_shelf'

export interface ProductDetail {
  id: number
  merchant_id: number
  store_id: number
  merchant_name: string
  store_name: string
  category_id: number
  category_name: string
  name: string
  flavor_note: string
  base_price_cents: number
  image_url: string
  temperature_type: TemperatureType
  status: ProductStatus
  spec_groups: SpecGroup[]
}

export interface FavoriteItem {
  product_id: number
  merchant_id: number
  store_id: number
  merchant_name: string
  store_name: string
  name: string
  flavor_note: string
  base_price_cents: number
  image_url: string
  temperature_type: TemperatureType
  status: ProductStatus
}

export interface FavoriteListData {
  list: FavoriteItem[]
  total: number
}

export type FulfillmentMode = 'pickup' | 'delivery'
export type TimeMode = 'asap' | 'reserved'
export type OrderStatus =
  | 'pending_accept'
  | 'preparing'
  | 'ready'
  | 'delivering'
  | 'completed'
  | 'cancelled'

export interface SlotItem {
  start_at: string
  end_at: string
  label: string
}

export interface SlotsData {
  date: 'today' | 'tomorrow'
  business_date: string
  mode: FulfillmentMode
  is_open_now: boolean
  asap_available: boolean
  asap_expected_start_at: string
  slots: SlotItem[]
}

export interface Address {
  id: number
  contact_name: string
  contact_phone: string
  detail_address: string
  is_default: boolean
}

export interface AddressListData {
  list: Address[]
  total: number
}

export interface AddressInput {
  contact_name: string
  contact_phone: string
  detail_address: string
  is_default: boolean
}

export interface OrderItem {
  product_id: number
  product_name: string
  image_url: string
  spec_text: string
  unit_price_cents: number
  qty: number
  line_amount_cents: number
}

export interface OrderDetail {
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

export interface OrderListData {
  list: OrderDetail[]
  total: number
  page: number
  page_size: number
}
