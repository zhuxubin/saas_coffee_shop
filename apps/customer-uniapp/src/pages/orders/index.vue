<template>
  <view class="app-page has-nav orders-page">
    <view class="top-bar">
      <view class="icon-btn" @click="goMenu">
        <AppIcon name="back" :size="24" />
      </view>
      <text v-if="auth.isLoggedIn" class="text-btn" @click="loadOrders(true)">
        {{ loading ? '刷新中…' : '刷新' }}
      </text>
    </view>

    <text class="t-title">我的订单</text>

    <view v-if="!auth.isLoggedIn" class="empty-state">
      <AppIcon name="cup" :size="47" />
      <text class="empty-title">登录后查看我的订单</text>
      <view class="primary-btn" @click="goLogin">
        <text>去登录</text>
        <view class="btn-arrow"><AppIcon name="arrow" :size="23" /></view>
      </view>
    </view>

    <template v-else>
      <view v-if="loading && orders.length === 0" class="state-box">
        <AppIcon name="cup" :size="47" />
        <text>订单加载中…</text>
      </view>

      <view v-else-if="loadError" class="state-box">
        <AppIcon name="cup" :size="47" />
        <text>{{ loadError }}</text>
        <view class="retry-btn" @click="loadOrders(true)">重新加载</view>
      </view>

      <view v-else-if="orders.length === 0" class="empty-state">
        <AppIcon name="cup" :size="47" />
        <text class="empty-title">还没有订单</text>
        <view class="primary-btn" @click="goMenu">
          <text>去点咖啡</text>
          <view class="btn-arrow"><AppIcon name="arrow" :size="23" /></view>
        </view>
      </view>

      <view v-else class="order-list">
        <view
          v-for="order in orders"
          :key="order.id"
          class="glass order-card"
          @click="openProgress(order.id)"
        >
          <view class="bill-row order-head">
            <text class="order-store">{{ order.merchant_name }} · {{ order.store_name }}</text>
            <text class="order-status">{{ statusLabels[order.status] }}</text>
          </view>

          <view
            v-for="(item, index) in order.items"
            :key="`${item.product_id}-${index}`"
            class="compact-row"
          >
            <image
              v-if="item.image_url"
              class="drink-img compact-img"
              :src="item.image_url"
              mode="aspectFit"
            />
            <view v-else class="img-placeholder compact-img">
              <AppIcon name="cup" :size="22" />
            </view>
            <view class="compact-body">
              <text class="compact-name">{{ item.product_name }}</text>
              <text class="small-text">{{ item.spec_text }} × {{ item.qty }}</text>
            </view>
            <text class="compact-amount">{{ formatMoney(item.line_amount_cents) }}</text>
          </view>

          <view class="bill-row order-foot">
            <text class="order-time">
              {{ order.fulfillment_mode === 'delivery' ? '配送' : '自取' }} ·
              {{ orderTimeText(order) }}
            </text>
            <text class="order-total">{{ formatMoney(order.total_amount_cents) }}</text>
          </view>

          <view v-if="order.status === 'pending_accept'" class="order-cancel-row">
            <text class="text-btn danger" @click.stop="confirmCancel(order)">
              {{ cancellingId === order.id ? '取消中…' : '取消订单' }}
            </text>
          </view>
        </view>

        <view v-if="orders.length < total" class="load-more" @click="loadOrders(false)">
          <text>{{ loadingMore ? '加载中…' : `加载更多（共 ${total} 单）` }}</text>
        </view>
      </view>
    </template>

    <TabNav current="orders" />
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import AppIcon from '../../components/AppIcon.vue'
import TabNav from '../../components/TabNav.vue'
import { cancelCustomerOrder, fetchCustomerOrders } from '../../api'
import { ApiError } from '../../api/http'
import { useAuthStore } from '../../stores/auth'
import type { OrderDetail, OrderStatus } from '../../types'
import { formatClockHM, formatDateLabel, formatMoney } from '../../utils/format'

const statusLabels: Record<OrderStatus, string> = {
  pending_accept: '待接单',
  preparing: '制作中',
  ready: '待取餐',
  delivering: '配送中',
  completed: '已完成',
  cancelled: '已取消',
}

const auth = useAuthStore()
const orders = ref<OrderDetail[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const loading = ref(false)
const loadingMore = ref(false)
const loadError = ref('')
const cancellingId = ref<number | null>(null)

const orderTimeText = (order: OrderDetail) => {
  const start = order.expected_start_at
  const end = order.expected_end_at
  const day = formatDateLabel(start)
  if (order.fulfillment_mode === 'delivery') {
    return `${day} ${formatClockHM(start)}–${formatClockHM(end)}`
  }
  if (order.time_mode === 'asap') {
    return `尽快取餐 · 预计 ${formatClockHM(start)}`
  }
  return `${day} ${formatClockHM(start)}`
}

const loadOrders = async (reset = true) => {
  if (!auth.isLoggedIn || !auth.token) {
    orders.value = []
    total.value = 0
    return
  }
  const targetPage = reset ? 1 : page.value + 1
  if (reset) {
    loading.value = true
  } else {
    loadingMore.value = true
  }
  loadError.value = ''
  try {
    const data = await fetchCustomerOrders(auth.token, targetPage, pageSize)
    if (reset) {
      orders.value = data.list
      page.value = 1
    } else {
      orders.value = [...orders.value, ...data.list]
      page.value = targetPage
    }
    total.value = data.total
  } catch (err) {
    if (err instanceof ApiError && err.statusCode === 401) {
      auth.logout()
      orders.value = []
      total.value = 0
      return
    }
    if (reset) {
      loadError.value = err instanceof Error ? err.message : '加载订单失败'
    } else {
      uni.showToast({ title: err instanceof Error ? err.message : '加载更多失败', icon: 'none' })
    }
  } finally {
    loading.value = false
    loadingMore.value = false
  }
}

onShow(() => {
  void loadOrders(true)
})

const goLogin = () => uni.navigateTo({ url: '/pages/login/index' })
const goMenu = () => uni.switchTab({ url: '/pages/menu/index' })
const openProgress = (orderId: number) => {
  uni.navigateTo({ url: `/pages/order-progress/index?id=${orderId}` })
}

const confirmCancel = (order: OrderDetail) => {
  uni.showModal({
    title: '取消订单',
    content: `确定取消订单 #${order.order_no} 吗？取消后不可恢复。`,
    confirmText: '取消订单',
    cancelText: '再想想',
    success: (res) => {
      if (res.confirm) void doCancel(order)
    },
  })
}

const doCancel = async (order: OrderDetail) => {
  if (!auth.token || cancellingId.value !== null) return
  cancellingId.value = order.id
  try {
    const updated = await cancelCustomerOrder(auth.token, order.id)
    orders.value = orders.value.map((item) => (item.id === updated.id ? updated : item))
    uni.showToast({ title: '订单已取消', icon: 'none' })
  } catch (err) {
    if (err instanceof ApiError && err.statusCode === 401) {
      auth.logout()
      return
    }
    uni.showToast({ title: err instanceof Error ? err.message : '取消订单失败', icon: 'none' })
    void loadOrders(true)
  } finally {
    cancellingId.value = null
  }
}
</script>

<style scoped>
.order-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.order-card {
  display: block;
  width: 100%;
  padding: 15px;
  text-align: left;
}

.order-head {
  padding-top: 0;
}

.order-store {
  flex: 1;
  min-width: 0;
  font-size: 17px;
  font-weight: 650;
  letter-spacing: -0.3px;
}

.order-status {
  flex: none;
  font-size: 15px;
  font-weight: 550;
  white-space: nowrap;
}

.order-foot {
  border-bottom: 0;
}

.order-time {
  flex: 1;
  min-width: 0;
  font-size: 16px;
  font-weight: 550;
}

.order-total {
  flex: none;
  font-size: 17px;
  font-weight: 650;
  white-space: nowrap;
}

.order-cancel-row {
  display: flex;
  justify-content: flex-end;
  padding-top: 2px;
}

.load-more {
  padding: 6px 0 2px;
  font-size: 14px;
  font-weight: 600;
  text-align: center;
}
</style>
