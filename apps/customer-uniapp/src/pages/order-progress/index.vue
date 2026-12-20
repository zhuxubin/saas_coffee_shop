<template>
  <view class="app-page paper-mint has-footer progress-page">
    <view class="top-bar">
      <view class="icon-btn" @click="goOrders">
        <AppIcon name="back" :size="24" />
      </view>
      <text v-if="order" class="text-btn" @click="refreshOrder">
        {{ loading ? '刷新中…' : '刷新' }}
      </text>
    </view>

    <view v-if="!auth.isLoggedIn" class="empty-state">
      <AppIcon name="cup" :size="47" />
      <text class="empty-title">登录后查看订单进度</text>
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
      <text class="t-title progress-title">
        {{ order.fulfillment_mode === 'delivery' ? '配送进度' : '取餐进度' }}
      </text>

      <view class="pack">
        <image class="drink-img pack-img" :src="PACK_IMAGE" mode="aspectFit" />
      </view>

      <view class="glass receipt">
        <text class="receipt-state">{{ headline }}</text>
        <text class="receipt-sub">{{ subtitle }}</text>

        <text v-if="order.status === 'cancelled'" class="cancelled-tip">
          订单已取消，如需下单请重新选择商品。
        </text>
        <view v-else class="steps">
          <view
            v-for="(label, index) in stepLabels"
            :key="label"
            :class="['step', stepClass(index)]"
          >
            <view class="step-dot">
              <AppIcon
                v-if="index < stepIndex || order.status === 'completed'"
                name="check"
                :size="14"
              />
            </view>
            <text class="step-label">{{ label }}</text>
          </view>
        </view>

        <template v-if="order.status !== 'cancelled'">
          <view v-if="order.fulfillment_mode === 'delivery'" class="delivery-block">
            <view class="delivery-addr">
              <AppIcon name="pin" :size="21" />
              <text>{{ order.address_detail }}</text>
            </view>
            <text class="delivery-contact">
              {{ order.contact_name }}　{{ order.contact_phone }}
            </text>
          </view>
          <template v-else>
            <text class="pickup-code">{{ order.pickup_code }}</text>
            <view class="barcode">
              <view
                v-for="(width, index) in barcodeBars"
                :key="index"
                class="barcode-bar"
                :style="{ width: width + 'px' }"
              />
            </view>
          </template>
        </template>

        <view class="shoplink" @click="showStoreSheet = true">
          <AppIcon name="pin" :size="18" />
          <text>{{ order.store_name }}</text>
          <view class="shoplink-tail"><AppIcon name="send" :size="20" /></view>
        </view>
      </view>

      <view v-if="order.status === 'pending_accept'" class="cancel-link" @click="confirmCancel">
        <text>{{ cancelling ? '取消中…' : '取消订单' }}</text>
      </view>

      <view class="footer-bar">
        <view class="primary-btn" @click="goDetail">
          <text>查看订单详情</text>
          <view class="btn-arrow"><AppIcon name="arrow" :size="23" /></view>
        </view>
      </view>

      <BottomSheet v-if="showStoreSheet" @close="showStoreSheet = false">
        <text class="sheet-title">{{ order.merchant_name }} · {{ order.store_name }}</text>
        <text class="sheet-text">{{ order.store_address }}</text>
        <text v-if="storeInfo" class="sheet-text">
          营业时间　{{ storeInfo.open_time }} – {{ storeInfo.close_time }}
        </text>
        <view class="primary-btn" @click="showStoreSheet = false">
          <text>知道了</text>
        </view>
      </BottomSheet>
    </template>
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onLoad, onShow } from '@dcloudio/uni-app'
import AppIcon from '../../components/AppIcon.vue'
import BottomSheet from '../../components/BottomSheet.vue'
import { cancelCustomerOrder, fetchOrderDetail, fetchStores } from '../../api'
import { ApiError } from '../../api/http'
import { useAuthStore } from '../../stores/auth'
import type { OrderDetail, PublicStore } from '../../types'
import { formatClockHM, formatDateLabel } from '../../utils/format'
import { PACK_IMAGE } from '../../utils/images'

const auth = useAuthStore()
const orderId = ref(0)
const order = ref<OrderDetail | null>(null)
const loading = ref(false)
const loadError = ref('')
const cancelling = ref(false)
const showStoreSheet = ref(false)
const storeInfo = ref<PublicStore | null>(null)

const barcodeBars = Array.from({ length: 68 }, (_, index) => 1 + (((index * 13) % 7) % 4))

onLoad((options) => {
  const raw = options?.id
  const id = raw ? Number(raw) : NaN
  if (!raw || !Number.isInteger(id) || id <= 0) {
    loadError.value = '订单参数无效'
    return
  }
  orderId.value = id
})

const loadStoreInfo = async (storeId: number) => {
  if (storeInfo.value?.store_id === storeId) return
  try {
    const data = await fetchStores()
    storeInfo.value = data.list.find((item) => item.store_id === storeId) ?? null
  } catch {
    storeInfo.value = null
  }
}

const loadOrder = async () => {
  if (orderId.value <= 0 || !auth.token) return
  loading.value = true
  loadError.value = ''
  try {
    order.value = await fetchOrderDetail(auth.token, orderId.value)
    void loadStoreInfo(order.value.store_id)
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

const refreshOrder = async () => {
  if (!auth.token || loading.value) return
  await loadOrder()
  if (!loadError.value && order.value) {
    uni.showToast({ title: '进度已刷新', icon: 'none' })
  }
}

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

const goOrders = () => {
  uni.switchTab({ url: '/pages/orders/index' })
}

const goDetail = () => {
  if (order.value) {
    uni.navigateTo({ url: `/pages/order-detail/index?id=${order.value.id}` })
  }
}

const headline = computed(() => {
  if (!order.value) return ''
  switch (order.value.status) {
    case 'pending_accept':
      return '等待接单'
    case 'preparing':
      return '正在制作'
    case 'ready':
      return '可以取餐了'
    case 'delivering':
      return '正在配送'
    case 'completed':
      return '订单已完成'
    case 'cancelled':
      return '订单已取消'
    default:
      return ''
  }
})

const subtitle = computed(() => {
  if (!order.value) return ''
  const o = order.value
  if (o.status === 'completed') return '感谢光临，期待下次见面'
  if (o.status === 'cancelled') return '订单未完成履约'
  const day = formatDateLabel(o.expected_start_at)
  if (o.fulfillment_mode === 'delivery') {
    return `预约送达 ${day} ${formatClockHM(o.expected_start_at)}–${formatClockHM(o.expected_end_at)}`
  }
  if (o.time_mode === 'asap') {
    return `尽快取餐 · 预计 ${formatClockHM(o.expected_start_at)}`
  }
  return `预计取餐 ${day} ${formatClockHM(o.expected_start_at)}`
})

const stepLabels = computed(() =>
  order.value?.fulfillment_mode === 'delivery'
    ? ['已下单', '制作中', '配送中', '已送达']
    : ['已下单', '制作中', '可取餐', '已取餐'],
)

const stepIndex = computed(() => {
  switch (order.value?.status) {
    case 'pending_accept':
      return 0
    case 'preparing':
      return 1
    case 'ready':
    case 'delivering':
      return 2
    case 'completed':
      return 3
    default:
      return -1
  }
})

const stepClass = (index: number) => {
  if (!order.value) return ''
  if (order.value.status === 'completed') return 'done'
  if (index < stepIndex.value) return 'done'
  if (index === stepIndex.value) return 'now'
  return ''
}

const goLogin = () => uni.navigateTo({ url: '/pages/login/index' })
</script>

<style scoped>
.progress-title {
  margin-bottom: 0;
}

.pack {
  position: relative;
  z-index: -1;
  height: 260px;
}

.pack-img {
  width: 99%;
  height: 98%;
  margin: auto;
  filter: drop-shadow(1px 14px 11px #37290e52);
}

.receipt {
  margin: 0 -6px;
  padding: 14px 20px 0;
  border-radius: 31px;
  text-align: center;
}

.receipt-state {
  display: block;
  font-size: 29px;
  font-weight: 650;
  letter-spacing: -1px;
  line-height: 1.35;
}

.receipt-sub {
  display: block;
  margin: 3px 0;
  font-size: 16px;
}

.cancelled-tip {
  display: block;
  margin: 18px 0 8px;
  font-size: 14px;
  color: var(--muted);
}

.steps {
  display: flex;
  justify-content: space-around;
  margin: 23px -6px 15px;
  font-size: 13px;
  font-weight: 600;
}

.step {
  position: relative;
  display: flex;
  flex: 1;
  flex-direction: column;
  align-items: center;
}

.step + .step::before {
  content: '';
  position: absolute;
  top: 11px;
  right: calc(50% + 11px);
  width: calc(100% - 22px);
  height: 1px;
  background: #191712;
}

.step-dot {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  margin: 0 auto 7px;
  border: 1px solid #161613;
  border-radius: 50%;
  color: #ffffff;
}

.step.done .step-dot {
  border-color: #121211;
  background: #121211;
}

.step.now .step-dot::before {
  content: '';
  display: block;
  width: 14px;
  height: 14px;
  border-radius: 50%;
  background: #121211;
}

.step-label {
  display: block;
}

.pickup-code {
  display: block;
  font-size: 47px;
  font-weight: 650;
  letter-spacing: -2px;
  line-height: 1.2;
}

.barcode {
  display: flex;
  justify-content: center;
  gap: 1.5px;
  height: 40px;
  margin: 8px 0 16px;
}

.barcode-bar {
  flex: none;
  height: 100%;
  background: #151515;
}

.delivery-block {
  padding: 20px 0 30px;
}

.delivery-addr {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  margin-bottom: 9px;
  font-size: 18px;
  font-weight: 650;
  letter-spacing: -0.4px;
  line-height: 1.35;
}

.delivery-contact {
  display: block;
  font-size: 14px;
  color: #554f48;
}
</style>
