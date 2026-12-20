import type {
  Address,
  AddressInput,
  AddressListData,
  Customer,
  FavoriteListData,
  FulfillmentMode,
  LoginResult,
  MenuData,
  OrderDetail,
  OrderListData,
  ProductDetail,
  SlotsData,
  StoreListData,
} from '../types'
import { request } from './http'

export interface CoordsParams {
  lat: number
  lng: number
}

export function sendSMSCode(phone: string): Promise<{ expires_in: number }> {
  return request({
    url: '/api/customer/v1/auth/sms/send',
    method: 'POST',
    data: { phone },
  })
}

export function customerLogin(phone: string, code: string): Promise<LoginResult> {
  return request({
    url: '/api/customer/v1/auth/login',
    method: 'POST',
    data: { phone, code },
  })
}

export function fetchCustomerProfile(token: string): Promise<Customer> {
  return request({ url: '/api/customer/v1/auth/profile', token })
}

export function fetchStores(coords?: CoordsParams): Promise<StoreListData> {
  const query = coords ? `?lat=${coords.lat}&lng=${coords.lng}` : ''
  return request({ url: `/api/customer/v1/stores${query}` })
}

export function fetchStoreMenu(storeId: number): Promise<MenuData> {
  return request({ url: `/api/customer/v1/stores/${storeId}/menu` })
}

export function fetchProductDetail(productId: number): Promise<ProductDetail> {
  return request({ url: `/api/customer/v1/products/${productId}` })
}

export function fetchFavorites(token: string): Promise<FavoriteListData> {
  return request({ url: '/api/customer/v1/favorites', token })
}

export interface FavoriteMutationResult {
  product_id: number
  favorited: boolean
}

export function addFavorite(token: string, productId: number): Promise<FavoriteMutationResult> {
  return request({
    url: `/api/customer/v1/favorites/${productId}`,
    method: 'PUT',
    token,
  })
}

export function removeFavorite(token: string, productId: number): Promise<FavoriteMutationResult> {
  return request({
    url: `/api/customer/v1/favorites/${productId}`,
    method: 'DELETE',
    token,
  })
}

export function fetchSlots(
  storeId: number,
  date: 'today' | 'tomorrow',
  mode: FulfillmentMode,
): Promise<SlotsData> {
  return request({
    url: `/api/customer/v1/stores/${storeId}/slots?date=${date}&mode=${mode}`,
  })
}

export function fetchAddresses(token: string): Promise<AddressListData> {
  return request({ url: '/api/customer/v1/addresses', token })
}

export function createAddress(token: string, input: AddressInput): Promise<Address> {
  return request({
    url: '/api/customer/v1/addresses',
    method: 'POST',
    data: { ...input },
    token,
  })
}

export function updateAddress(token: string, addressId: number, input: AddressInput): Promise<Address> {
  return request({
    url: `/api/customer/v1/addresses/${addressId}`,
    method: 'PUT',
    data: { ...input },
    token,
  })
}

export function deleteAddress(token: string, addressId: number): Promise<{ id: number }> {
  return request({
    url: `/api/customer/v1/addresses/${addressId}`,
    method: 'DELETE',
    token,
  })
}

export function setDefaultAddress(token: string, addressId: number): Promise<Address> {
  return request({
    url: `/api/customer/v1/addresses/${addressId}/default`,
    method: 'PUT',
    token,
  })
}

export function createOrder(
  token: string,
  payload: Record<string, unknown>,
): Promise<OrderDetail> {
  return request({
    url: '/api/customer/v1/orders',
    method: 'POST',
    data: payload,
    token,
  })
}

export function fetchOrderDetail(token: string, orderId: number): Promise<OrderDetail> {
  return request({ url: `/api/customer/v1/orders/${orderId}`, token })
}

export function fetchCustomerOrders(
  token: string,
  page: number,
  pageSize = 10,
): Promise<OrderListData> {
  return request({
    url: `/api/customer/v1/orders?page=${page}&page_size=${pageSize}`,
    token,
  })
}

export function cancelCustomerOrder(token: string, orderId: number): Promise<OrderDetail> {
  return request({
    url: `/api/customer/v1/orders/${orderId}/cancel`,
    method: 'POST',
    token,
  })
}
