<template>
  <view class="app-page has-footer detail-page">
    <view class="top-bar">
      <view class="icon-btn" @click="goBack">
        <AppIcon name="back" :size="24" />
      </view>
    </view>

    <text class="t-title">订单详情</text>

    <view v-if="!auth.isLoggedIn" class="empty-state">
      <AppIcon name="cup" :size="47" />
      <text class="empty-title">登录后查看订单详情</text>
      <view class="primary-btn" @click="goLogin">
        <text>去登录</text>
        <view class="btn-arrow"><AppIcon name="arrow" :size="23" /></view>
      </view>
    </view>

    <view v-else-if="loading && !order" class="state-box">
      <AppIcon name="cup" :size="47" />
      <text>订单加载中…</text>
    </view>

    <view v-else-if="loadError" class="state-box">
      <AppIcon name="cup" :size="47" />
      <text>{{ loadError }}</text>
      <view class="retry-btn" @click="loadOrder">重新加载</view>
    </view>

    <template v-else-if="order">
      <view class="glass info-card">
        <text class="info-store">{{ order.merchant_name }} · {{ order.store_name }}</text>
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
        <view class="bill-row">
          <text>{{ order.fulfillment_mode === 'delivery' ? '配送费' : '门店自取' }}</text>
          <text class="bill-value">
            {{
              order.fulfillment_mode === 'delivery'
                ? formatMoney(order.delivery_fee_cents)
                : '免费'
            }}
          </text>
        </view>
        <view class="bill-row total">
          <text>合计</text>
          <text class="bill-value">{{ formatMoney(order.total_amount_cents) }}</text>
        </view>
      </view>

      <view class="bill-row">
        <text class="meta-label">订单编号</text>
        <text class="meta-value">{{ order.order_no }}</text>
      </view>
      <view class="bill-row">
        <text class="meta-label">订单状态</text>
        <text class="meta-value">{{ statusLabels[order.status] }}</text>
      </view>
      <view class="bill-row">
        <text class="meta-label">{{ order.fulfillment_mode === 'delivery' ? '预约配送' : '到店自取' }}</text>
        <text class="meta-value">{{ timeSummary }}</text>
      </view>
      <view class="bill-row">
        <text class="meta-label">{{ order.fulfillment_mode === 'delivery' ? '配送地址' : '取餐地址' }}</text>
        <text class="meta-value">
          {{ order.fulfillment_mode === 'delivery' ? order.address_detail : order.store_address }}
        </text>
      </view>
      <view v-if="order.note" class="bill-row">
        <text class="meta-label">备注</text>
        <text class="meta-value">{{ order.note }}</text>
      </view>

      <view v-if="order.status === 'pending_accept'" class="cancel-link" @click="confirmCancel">
        <text>{{ cancelling ? '取消中…' : '取消订单' }}</text>
      </view>

      <view class="footer-bar">
        <view class="primary-btn" @click="goMenu">
          <text>返回菜单</text>
          <view class="btn-arrow"><AppIcon name="arrow" :size="23" /></view>
        </view>
      </view>
    </template>
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onLoad, onShow } from '@dcloudio/uni-app'
import AppIcon from '../../components/AppIcon.vue'
import { cancelCustomerOrder, fetchOrderDetail } from '../../api'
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
const orderId = ref(0)
const order = ref<OrderDetail | null>(null)
const loading = ref(false)
const loadError = ref('')
const cancelling = ref(false)

onLoad((options) => {
  const raw = options?.id
  const id = raw ? Number(raw) : NaN
  if (!raw || !Number.isInteger(id) || id <= 0) {
    loadError.value = '订单参数无效'
    return
  }
  orderId.value = id
})

const loadOrder = async () => {
  if (orderId.value <= 0 || !auth.token) return
  loading.value = true
  loadError.value = ''
  try {
    order.value = await fetchOrderDetail(auth.token, orderId.value)
  } catch (err) {
    if (err instanceof ApiError && err.statusCode === 401) {
      auth.logout()
      return
    }
    loadError.value = err instanceof Error ? err.message : '加载订单失败'
  } finally {
    loading.value = false
  }
}

onShow(() => {
  void loadOrder()
})

const timeSummary = computed(() => {
  if (!order.value) return ''
  const o = order.value
  const day = formatDateLabel(o.expected_start_at)
  if (o.fulfillment_mode === 'delivery') {
    return `${day} ${formatClockHM(o.expected_start_at)}–${formatClockHM(o.expected_end_at)}`
  }
  if (o.time_mode === 'asap') {
    return `${day} 尽快取餐 · 预计 ${formatClockHM(o.expected_start_at)}`
  }
  return `${day} ${formatClockHM(o.expected_start_at)}`
})

const confirmCancel = () => {
  if (!order.value) return
  uni.showModal({
    title: '取消订单',
    content: '确定取消该订单吗？取消后不可恢复。',
    confirmText: '取消订单',
    cancelText: '再想想',
    success: (res) => {
      if (res.confirm) void doCancel()
    },
  })
}

const doCancel = async () => {
  if (!order.value || !auth.token || cancelling.value) return
  cancelling.value = true
  try {
    order.value = await cancelCustomerOrder(auth.token, order.value.id)
    uni.showToast({ title: '订单已取消', icon: 'none' })
  } catch (err) {
    if (err instanceof ApiError && err.statusCode === 401) {
      auth.logout()
      return
    }
    uni.showToast({ title: err instanceof Error ? err.message : '取消订单失败', icon: 'none' })
    void loadOrder()
  } finally {
    cancelling.value = false
  }
}

const goLogin = () => uni.navigateTo({ url: '/pages/login/index' })
const goMenu = () => uni.switchTab({ url: '/pages/menu/index' })

const goBack = () => {
  if (getCurrentPages().length > 1) {
    uni.navigateBack()
  } else {
    uni.switchTab({ url: '/pages/orders/index' })
  }
}
</script>

<style scoped>
.info-card {
  margin: 18px 0;
  padding: 20px;
}

.info-store {
  display: block;
  margin-bottom: 6px;
  font-size: 20px;
  font-weight: 650;
  letter-spacing: -0.5px;
  line-height: 1.35;
}

.meta-label {
  flex: none;
  font-weight: 550;
}

.meta-value {
  flex: 1;
  min-width: 0;
  font-weight: 550;
  text-align: right;
}
</style>
