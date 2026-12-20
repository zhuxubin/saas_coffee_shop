<template>
  <view class="app-page paper-soft has-footer checkout-page">
    <view class="top-bar">
      <view class="icon-btn" @click="goBack">
        <AppIcon name="back" :size="24" />
      </view>
    </view>

    <text class="t-title">确认订单</text>

    <template v-if="!bag.isEmpty && store">
      <view class="segment">
        <view
          :class="['segment-item', bag.mode === 'pickup' ? 'on' : '']"
          @click="changeMode('pickup')"
        >
          <text>到店自取</text>
        </view>
        <view
          :class="['segment-item', bag.mode === 'delivery' ? 'on' : '']"
          @click="changeMode('delivery')"
        >
          <text>预约配送</text>
        </view>
      </view>

      <view class="glass destination">
        <view
          class="dest-row"
          @click="bag.mode === 'delivery' ? chooseAddress() : (showStoreSheet = true)"
        >
          <AppIcon :name="bag.mode === 'delivery' ? 'pin' : 'store'" :size="22" />
          <view class="dest-body">
            <template v-if="bag.mode === 'delivery'">
              <template v-if="selectedAddress">
                <text class="dest-title">{{ selectedAddress.detail_address }}</text>
                <text class="small-text">
                  {{ selectedAddress.contact_name }}　{{ selectedAddress.contact_phone }}
                </text>
              </template>
              <template v-else>
                <text class="dest-title">请选择收货地址</text>
                <text class="small-text">点击添加或选择配送地址</text>
              </template>
            </template>
            <template v-else>
              <text class="dest-title">{{ store.merchant_name }} · {{ store.store_name }}</text>
              <text class="small-text">{{ store.address }}{{ distanceSuffix(store) }}</text>
            </template>
          </view>
          <AppIcon name="next" :size="18" />
        </view>

        <view class="dest-row" @click="openTimeSheet">
          <AppIcon name="time" :size="21" />
          <text class="dest-time-label">{{ bag.mode === 'delivery' ? '送达时间' : '取餐时间' }}</text>
          <text class="dest-time-value">{{ timeDisplay }}</text>
          <AppIcon name="next" :size="17" />
        </view>
      </view>

      <text class="t-section checkout-store">
        {{ store.merchant_name }} · {{ store.store_name }}
      </text>

      <view v-for="item in bag.items" :key="`${item.productId}-${item.spec}`" class="compact-row">
        <image
          v-if="item.imageUrl"
          class="drink-img compact-img"
          :src="item.imageUrl"
          mode="aspectFit"
        />
        <view v-else class="img-placeholder compact-img">
          <AppIcon name="cup" :size="22" />
        </view>
        <view class="compact-body">
          <text class="compact-name">{{ item.name }}</text>
          <text class="small-text">{{ item.spec }} × {{ item.qty }}</text>
        </view>
        <text class="compact-amount">{{ formatMoney(item.priceCents * item.qty) }}</text>
      </view>

      <view class="bill-row">
        <text>商品小计</text>
        <text class="bill-value">{{ formatMoney(bag.subtotalCents) }}</text>
      </view>
      <view class="bill-row">
        <text>{{ bag.mode === 'delivery' ? '配送费' : '门店自取' }}</text>
        <text class="bill-value">
          {{ bag.mode === 'delivery' ? formatMoney(deliveryFeeCents) : '免费' }}
        </text>
      </view>

      <view class="row note-row">
        <text class="note-label">订单备注</text>
        <input v-model="note" class="note-input" maxlength="64" placeholder="口味偏好、配送说明" />
      </view>

      <view class="bill-row total">
        <text>合计</text>
        <text class="bill-value">{{ formatMoney(totalCents) }}</text>
      </view>

      <text v-if="!auth.isLoggedIn" class="login-tip">提交订单前需登录手机号账号</text>
    </template>

    <view v-else-if="bag.isEmpty" class="empty-state">
      <AppIcon name="cup" :size="47" />
      <text class="empty-title">购物袋还是空的</text>
      <view class="primary-btn" @click="goMenu">
        <text>去点咖啡</text>
        <view class="btn-arrow"><AppIcon name="arrow" :size="23" /></view>
      </view>
    </view>

    <view v-else class="empty-state">
      <AppIcon name="store" :size="47" />
      <text class="empty-title">尚未选择门店</text>
      <view class="primary-btn" @click="goStores">
        <text>选择门店</text>
        <view class="btn-arrow"><AppIcon name="arrow" :size="23" /></view>
      </view>
    </view>

    <view v-if="!bag.isEmpty && store" class="footer-bar">
      <view :class="['primary-btn', submitting ? 'disabled' : '']" @click="submitOrder">
        <text>{{ submitting ? '提交中…' : `提交订单 · ${formatMoney(totalCents)}` }}</text>
        <view class="btn-arrow"><AppIcon name="arrow" :size="23" /></view>
      </view>
    </view>

    <BottomSheet v-if="showTimeSheet" @close="showTimeSheet = false">
      <text class="sheet-title">{{ bag.mode === 'delivery' ? '选择送达时段' : '选择取餐时间' }}</text>
      <view class="segment">
        <view
          :class="['segment-item', slotDate === 'today' ? 'on' : '']"
          @click="switchSlotDate('today')"
        >
          <text>今天</text>
        </view>
        <view
          :class="['segment-item', slotDate === 'tomorrow' ? 'on' : '']"
          @click="switchSlotDate('tomorrow')"
        >
          <text>明天</text>
        </view>
      </view>

      <view v-if="slotsLoading" class="sheet-state">时段加载中…</view>
      <view v-else-if="slotsError" class="sheet-state">
        <text>{{ slotsError }}</text>
        <view>
          <view class="retry-btn" @click="loadSlotsFor(slotDate)">重新加载</view>
        </view>
      </view>
      <view v-else-if="slots" class="times-list">
        <view
          v-if="slots.asap_available && bag.mode === 'pickup' && slotDate === 'today'"
          :class="['times-item', timeSelection?.timeMode === 'asap' ? 'on' : '']"
          @click="selectAsap"
        >
          <view class="times-asap">
            <text>尽快取餐</text>
            <text class="times-asap-sub">
              约 15 分钟 · 预计 {{ formatClockHM(slots.asap_expected_start_at) }}
            </text>
          </view>
          <AppIcon :name="timeSelection?.timeMode === 'asap' ? 'check' : 'next'" :size="18" />
        </view>
        <view v-if="slots.slots.length === 0" class="sheet-state">
          {{
            bag.mode === 'delivery'
              ? '今日暂无可选送达时段，请选择明天'
              : '今日暂无可选取餐时段，请选择明天'
          }}
        </view>
        <view
          v-for="slot in slots.slots"
          :key="slot.start_at"
          :class="['times-item', isSlotSelected(slot) ? 'on' : '']"
          @click="selectSlot(slot)"
        >
          <text>{{ slot.label }}</text>
          <AppIcon :name="isSlotSelected(slot) ? 'check' : 'next'" :size="18" />
        </view>
      </view>
    </BottomSheet>

    <BottomSheet v-if="showStoreSheet && store" @close="showStoreSheet = false">
      <text class="sheet-title">{{ store.merchant_name }} · {{ store.store_name }}</text>
      <text class="sheet-text">{{ store.address }}</text>
      <text class="sheet-text">营业时间　{{ store.open_time }} – {{ store.close_time }}</text>
      <view class="primary-btn" @click="showStoreSheet = false">
        <text>知道了</text>
      </view>
    </BottomSheet>
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import AppIcon from '../../components/AppIcon.vue'
import BottomSheet from '../../components/BottomSheet.vue'
import { createOrder, fetchAddresses, fetchProductDetail, fetchSlots } from '../../api'
import { ApiError } from '../../api/http'
import { useAuthStore } from '../../stores/auth'
import { useBagStore } from '../../stores/bag'
import { useShopStore } from '../../stores/shop'
import type {
  Address,
  BagItem,
  FulfillmentMode,
  PublicStore,
  SlotItem,
  SlotsData,
} from '../../types'
import { formatClockHM, formatDistance, formatMoney } from '../../utils/format'

interface TimeSelection {
  timeMode: 'asap' | 'reserved'
  date: 'today' | 'tomorrow'
  startAt: string
  endAt: string
}

const auth = useAuthStore()
const bag = useBagStore()
const shop = useShopStore()

const store = computed(() => shop.selectedStore)
const addresses = ref<Address[]>([])
const selectedAddress = computed(
  () => addresses.value.find((item) => item.is_default) ?? addresses.value[0] ?? null,
)

const slots = ref<SlotsData | null>(null)
const slotDate = ref<'today' | 'tomorrow'>('today')
const slotsLoading = ref(false)
const slotsError = ref('')
const showTimeSheet = ref(false)
const showStoreSheet = ref(false)
const timeSelection = ref<TimeSelection | null>(null)
const note = ref('')
const submitting = ref(false)
const pendingSubmit = ref(false)
let lastMode: FulfillmentMode | null = null

const deliveryFeeCents = computed(() => {
  if (bag.mode !== 'delivery') return 0
  return store.value?.delivery_fee_cents ?? 0
})

const totalCents = computed(() => bag.subtotalCents + deliveryFeeCents.value)

const timeDisplay = computed(() => {
  if (!timeSelection.value) {
    if (bag.mode === 'delivery') return '请选择送达时段'
    return slots.value?.asap_available ? '尽快取餐 · 约 15 分钟' : '请选择取餐时间'
  }
  const sel = timeSelection.value
  if (sel.timeMode === 'asap') {
    return `尽快取餐 · 预计 ${formatClockHM(sel.startAt)}`
  }
  const dayLabel = sel.date === 'today' ? '今天' : '明天'
  if (bag.mode === 'delivery') {
    return `${dayLabel} ${formatClockHM(sel.startAt)}–${formatClockHM(sel.endAt)}`
  }
  return `${dayLabel} ${formatClockHM(sel.startAt)}`
})

const distanceSuffix = (target: PublicStore) =>
  target.distance_meters === null ? '' : ` · ${formatDistance(target.distance_meters)}`

const goMenu = () => uni.switchTab({ url: '/pages/menu/index' })
const goStores = () => uni.navigateTo({ url: '/pages/stores/index' })

const goBack = () => {
  if (getCurrentPages().length > 1) {
    uni.navigateBack()
  } else {
    uni.switchTab({ url: '/pages/menu/index' })
  }
}

const loadAddresses = async () => {
  if (!auth.token) {
    addresses.value = []
    return
  }
  try {
    const data = await fetchAddresses(auth.token)
    addresses.value = data.list
  } catch (err) {
    if (err instanceof ApiError && err.statusCode === 401) {
      auth.logout()
      addresses.value = []
      return
    }
    uni.showToast({ title: err instanceof Error ? err.message : '加载地址失败', icon: 'none' })
  }
}

const loadSlotsFor = async (date: 'today' | 'tomorrow'): Promise<SlotsData | null> => {
  if (!store.value) return null
  slotsLoading.value = true
  slotsError.value = ''
  try {
    const data = await fetchSlots(store.value.store_id, date, bag.mode)
    slots.value = data
    slotDate.value = date
    return data
  } catch (err) {
    slotsError.value = err instanceof Error ? err.message : '时段加载失败'
    return null
  } finally {
    slotsLoading.value = false
  }
}

const resetTimeForMode = async () => {
  timeSelection.value = null
  slotDate.value = 'today'
  slots.value = null
  const data = await loadSlotsFor('today')
  if (bag.mode === 'pickup' && data?.asap_available) {
    timeSelection.value = {
      timeMode: 'asap',
      date: 'today',
      startAt: data.asap_expected_start_at,
      endAt: data.asap_expected_start_at,
    }
  }
}

const changeMode = (mode: FulfillmentMode) => {
  if (bag.mode === mode) return
  bag.setMode(mode)
  lastMode = mode
  if (mode === 'delivery' && auth.isLoggedIn) void loadAddresses()
  void resetTimeForMode()
}

const chooseAddress = () => {
  if (!auth.isLoggedIn) {
    uni.showToast({ title: '请先登录后选择收货地址', icon: 'none' })
    pendingSubmit.value = false
    setTimeout(() => uni.navigateTo({ url: '/pages/login/index' }), 350)
    return
  }
  uni.navigateTo({ url: '/pages/address/index?select=1' })
}

const openTimeSheet = () => {
  showTimeSheet.value = true
  void loadSlotsFor(slotDate.value)
}

const switchSlotDate = (date: 'today' | 'tomorrow') => {
  if (slotDate.value === date && slots.value?.date === date) return
  void loadSlotsFor(date)
}

const isSlotSelected = (slot: SlotItem) => {
  const sel = timeSelection.value
  return Boolean(
    sel &&
      sel.timeMode === 'reserved' &&
      sel.date === slotDate.value &&
      sel.startAt === slot.start_at &&
      sel.endAt === slot.end_at,
  )
}

const selectSlot = (slot: SlotItem) => {
  timeSelection.value = {
    timeMode: 'reserved',
    date: slotDate.value,
    startAt: slot.start_at,
    endAt: slot.end_at,
  }
  showTimeSheet.value = false
}

const selectAsap = () => {
  if (!slots.value?.asap_available) return
  timeSelection.value = {
    timeMode: 'asap',
    date: 'today',
    startAt: slots.value.asap_expected_start_at,
    endAt: slots.value.asap_expected_start_at,
  }
  showTimeSheet.value = false
}

const refreshBagAndSlots = async () => {
  const currentStoreId = store.value?.store_id
  const nextItems: BagItem[] = []
  let removed = 0
  for (const item of bag.items) {
    try {
      const detail = await fetchProductDetail(item.productId)
      if (detail.status !== 'on_sale' || detail.store_id !== currentStoreId) {
        removed += 1
        continue
      }
      const selectedIds = item.optionIds ?? []
      let price = detail.base_price_cents
      const names: string[] = []
      const validIds: number[] = []
      let specValid = true
      for (const group of detail.spec_groups) {
        let count = 0
        for (const option of group.options) {
          if (selectedIds.includes(option.id)) {
            price += option.price_delta_cents
            names.push(option.name)
            validIds.push(option.id)
            count += 1
          }
        }
        if (group.required && count === 0) {
          specValid = false
          break
        }
      }
      if (!specValid) {
        removed += 1
        continue
      }
      nextItems.push({
        productId: detail.id,
        storeId: detail.store_id,
        name: detail.name,
        spec: names.join(' · '),
        priceCents: price,
        imageUrl: detail.image_url || undefined,
        qty: item.qty,
        optionIds: validIds,
      })
    } catch {
      removed += 1
    }
  }
  bag.replaceItems(nextItems)
  await resetTimeForMode()
  if (bag.mode === 'delivery' && auth.isLoggedIn) await loadAddresses()
  if (removed > 0) {
    uni.showToast({ title: `已移除 ${removed} 件失效商品`, icon: 'none' })
  } else {
    uni.showToast({ title: '购物袋已刷新', icon: 'none' })
  }
}

const submitOrder = async () => {
  if (submitting.value) return
  if (!auth.isLoggedIn) {
    pendingSubmit.value = true
    uni.showToast({ title: '请先登录后提交订单', icon: 'none' })
    setTimeout(() => uni.navigateTo({ url: '/pages/login/index' }), 350)
    return
  }
  if (!store.value) {
    uni.showToast({ title: '请先选择门店', icon: 'none' })
    return
  }
  if (bag.isEmpty) {
    uni.showToast({ title: '购物袋还是空的', icon: 'none' })
    return
  }
  if (bag.mode === 'delivery' && !selectedAddress.value) {
    uni.showToast({ title: '请选择收货地址', icon: 'none' })
    uni.navigateTo({ url: '/pages/address/index?select=1' })
    return
  }
  if (!timeSelection.value) {
    uni.showToast({
      title: bag.mode === 'delivery' ? '请选择送达时段' : '请选择取餐时间',
      icon: 'none',
    })
    openTimeSheet()
    return
  }

  const payload: Record<string, unknown> = {
    store_id: store.value.store_id,
    fulfillment_mode: bag.mode,
    time_mode: timeSelection.value.timeMode,
    expected_start_at: timeSelection.value.startAt,
    expected_end_at: timeSelection.value.endAt,
    note: note.value.trim(),
    expected_total_amount_cents: totalCents.value,
    items: bag.items.map((item) => ({
      product_id: item.productId,
      spec_option_ids: item.optionIds ?? [],
      qty: item.qty,
    })),
  }
  if (bag.mode === 'delivery' && selectedAddress.value) {
    payload.address_id = selectedAddress.value.id
  }

  submitting.value = true
  try {
    const order = await createOrder(auth.token, payload)
    bag.clear()
    uni.redirectTo({ url: `/pages/order-progress/index?id=${order.id}` })
  } catch (err) {
    if (err instanceof ApiError && err.statusCode === 401) {
      auth.logout()
      pendingSubmit.value = true
      uni.showToast({ title: '请重新登录后下单', icon: 'none' })
      setTimeout(() => uni.navigateTo({ url: '/pages/login/index' }), 350)
      return
    }
    const message = err instanceof Error ? err.message : '提交订单失败，请稍后重试'
    if (err instanceof ApiError && [40000, 40400, 40900].includes(err.code)) {
      const content = message.includes('刷新购物袋')
        ? message
        : `${message}，请刷新购物袋后重试`
      uni.showModal({
        title: '下单失败',
        content,
        confirmText: '刷新购物袋',
        showCancel: false,
        success: () => {
          void refreshBagAndSlots()
        },
      })
      return
    }
    uni.showToast({ title: message, icon: 'none' })
  } finally {
    submitting.value = false
  }
}

const handleShow = async () => {
  if (bag.isEmpty || !store.value) return
  if (auth.isLoggedIn && bag.mode === 'delivery') {
    await loadAddresses()
  }
  if (lastMode !== bag.mode || slots.value === null) {
    lastMode = bag.mode
    await resetTimeForMode()
  }
  if (auth.isLoggedIn && pendingSubmit.value) {
    pendingSubmit.value = false
    await submitOrder()
  }
}

onShow(() => {
  void handleShow()
})
</script>

<style scoped>
.destination {
  margin-top: 13px;
  padding: 8px 17px;
}

.dest-row {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  gap: 11px;
  width: 100%;
  padding: 12px 0;
  text-align: left;
}

.dest-row + .dest-row {
  border-top: var(--line);
}

.dest-body {
  flex: 1;
  min-width: 0;
}

.dest-title {
  display: block;
  font-size: 17px;
  font-weight: 650;
  letter-spacing: -0.3px;
  line-height: 1.35;
}

.dest-body .small-text {
  margin: 3px 0 0;
  font-size: 13px;
}

.dest-time-label {
  flex: none;
  font-size: 16px;
  font-weight: 600;
}

.dest-time-value {
  flex: 1;
  min-width: 0;
  font-size: 14px;
  font-weight: 500;
  text-align: right;
}

.checkout-page .compact-row {
  padding: 8px 0;
}

.checkout-page .bill-row {
  padding: 7px 0;
}

.checkout-page .bill-row.total {
  margin-top: 1px;
  padding-top: 12px;
}

.checkout-store {
  margin: 14px 0 6px;
  font-size: 18px;
}

.note-row {
  margin-top: 5px;
  padding: 12px 0;
  border-top: var(--line);
}

.note-label {
  flex: none;
  font-size: 15px;
  font-weight: 550;
}

.note-input {
  flex: 1;
  min-width: 0;
  height: 24px;
  min-height: 24px;
  margin-left: auto;
  padding: 0;
  border: 0;
  background: none;
  font-size: 15px;
  text-align: right;
}

.login-tip {
  display: block;
  margin-top: 4px;
  padding-top: 10px;
  border-top: var(--line);
  font-size: 13px;
  color: #93512c;
}

.times-list {
  max-height: 42vh;
  margin-top: 14px;
  overflow-y: auto;
}

.times-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  width: 100%;
  height: 54px;
  padding: 0 5px;
  border-bottom: var(--line);
  font-size: 17px;
  font-weight: 500;
}

.times-item.on {
  font-weight: 700;
  color: #93512c;
}

.times-asap {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
}

.times-asap-sub {
  font-size: 12px;
  font-weight: 400;
  color: var(--muted);
}

.times-item.on .times-asap-sub {
  color: #93512c;
}
</style>
