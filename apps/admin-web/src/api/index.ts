import type {
  AdminUser,
  Category,
  Envelope,
  MerchantAction,
  MerchantListItem,
  MerchantOrder,
  MerchantOrderListData,
  MerchantOverview,
  MerchantStatus,
  MerchantStoreInfo,
  OrderAction,
  PageData,
  PlatformOverview,
  Product,
  ProductStatus,
  TemperatureType,
  UploadResult,
} from '../types'
import { http } from './http'

export interface LoginResult {
  token: string
  admin: AdminUser
}

export async function login(username: string, password: string): Promise<LoginResult> {
  const { data } = await http.post<Envelope<LoginResult>>('/api/admin/v1/auth/login', {
    username,
    password,
  })
  return data.data
}

export async function merchantLogin(username: string, password: string): Promise<LoginResult> {
  const { data } = await http.post<Envelope<LoginResult>>('/api/merchant/v1/auth/login', {
    username,
    password,
  })
  return data.data
}

export async function fetchMerchantStore(): Promise<MerchantStoreInfo> {
  const { data } = await http.get<Envelope<MerchantStoreInfo>>('/api/merchant/v1/store')
  return data.data
}

export interface UpdateStorePayload {
  merchant_name: string
  store_name: string
  address: string
  open_time: string
  close_time: string
  delivery_fee_cents: number
}

export async function updateMerchantStore(payload: UpdateStorePayload): Promise<MerchantStoreInfo> {
  const { data } = await http.put<Envelope<MerchantStoreInfo>>('/api/merchant/v1/store', payload)
  return data.data
}

export async function merchantAction(
  id: number,
  action: MerchantAction,
): Promise<{ id: number; status: MerchantStatus }> {
  const { data } = await http.post<Envelope<{ id: number; status: MerchantStatus }>>(
    `/api/admin/v1/merchants/${id}/actions`,
    { action },
  )
  return data.data
}

export async function fetchCategories(): Promise<{ list: Category[]; total: number }> {
  const { data } = await http.get<Envelope<{ list: Category[]; total: number }>>(
    '/api/merchant/v1/categories',
  )
  return data.data
}

export interface ProductListParams {
  status?: ProductStatus
  keyword?: string
  page?: number
  page_size?: number
}

export async function fetchProducts(params: ProductListParams): Promise<PageData<Product>> {
  const { data } = await http.get<Envelope<PageData<Product>>>('/api/merchant/v1/products', {
    params,
  })
  return data.data
}

export interface ProductPayload {
  name: string
  flavor_note: string
  category_id: number
  base_price_cents: number
  image_url: string
  temperature_type: TemperatureType
}

export async function createProduct(payload: ProductPayload): Promise<Product> {
  const { data } = await http.post<Envelope<Product>>('/api/merchant/v1/products', payload)
  return data.data
}

export async function updateProduct(id: number, payload: ProductPayload): Promise<Product> {
  const { data } = await http.put<Envelope<Product>>(`/api/merchant/v1/products/${id}`, payload)
  return data.data
}

export async function updateProductStatus(id: number, status: ProductStatus): Promise<Product> {
  const { data } = await http.patch<Envelope<Product>>(`/api/merchant/v1/products/${id}/status`, {
    status,
  })
  return data.data
}

export async function uploadFile(file: File): Promise<UploadResult> {
  const form = new FormData()
  form.append('file', file)
  const { data } = await http.post<Envelope<UploadResult>>('/api/merchant/v1/files', form)
  return data.data
}

export interface MerchantOrderListParams {
  status?: string
  keyword?: string
  page?: number
  page_size?: number
}

export async function fetchMerchantOrders(
  params: MerchantOrderListParams,
): Promise<MerchantOrderListData> {
  const { data } = await http.get<Envelope<MerchantOrderListData>>('/api/merchant/v1/orders', {
    params,
  })
  return data.data
}

export async function fetchMerchantOrder(id: number): Promise<MerchantOrder> {
  const { data } = await http.get<Envelope<MerchantOrder>>(`/api/merchant/v1/orders/${id}`)
  return data.data
}

export async function merchantOrderAction(id: number, action: OrderAction): Promise<MerchantOrder> {
  const { data } = await http.post<Envelope<MerchantOrder>>(
    `/api/merchant/v1/orders/${id}/actions`,
    { action },
  )
  return data.data
}

export interface PlatformOrderListParams {
  status?: string
  merchant_id?: number
  keyword?: string
  page?: number
  page_size?: number
}

export async function fetchPlatformOrders(
  params: PlatformOrderListParams,
): Promise<PageData<MerchantOrder>> {
  const { data } = await http.get<Envelope<PageData<MerchantOrder>>>('/api/admin/v1/orders', {
    params,
  })
  return data.data
}

export async function fetchPlatformOrder(id: number): Promise<MerchantOrder> {
  const { data } = await http.get<Envelope<MerchantOrder>>(`/api/admin/v1/orders/${id}`)
  return data.data
}

export async function fetchMerchantOverview(period: 7 | 30): Promise<MerchantOverview> {
  const { data } = await http.get<Envelope<MerchantOverview>>('/api/merchant/v1/overview', {
    params: { period },
  })
  return data.data
}

export async function fetchPlatformOverview(period: 7 | 30): Promise<PlatformOverview> {
  const { data } = await http.get<Envelope<PlatformOverview>>('/api/admin/v1/overview', {
    params: { period },
  })
  return data.data
}

export async function fetchProfile(): Promise<AdminUser> {
  const { data } = await http.get<Envelope<AdminUser>>('/api/admin/v1/auth/profile')
  return data.data
}

export interface MerchantListParams {
  status?: string
  keyword?: string
  page?: number
  page_size?: number
}

export async function fetchMerchants(params: MerchantListParams): Promise<PageData<MerchantListItem>> {
  const { data } = await http.get<Envelope<PageData<MerchantListItem>>>('/api/admin/v1/merchants', {
    params,
  })
  return data.data
}

export interface CreateMerchantPayload {
  name: string
  contact_name: string
  contact_phone: string
  owner_username: string
  owner_password: string
  store_name: string
  store_address: string
  open_time: string
  close_time: string
  delivery_fee_cents: number
}

export interface CreateMerchantResult {
  id: number
  store_id: number
  owner_user_id: number
  owner_username: string
  status: string
}

export async function createMerchant(payload: CreateMerchantPayload): Promise<CreateMerchantResult> {
  const { data } = await http.post<Envelope<CreateMerchantResult>>('/api/admin/v1/merchants', payload)
  return data.data
}
