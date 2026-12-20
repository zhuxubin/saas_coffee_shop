<template>
  <view class="app-page paper-soft stores-page">
    <view class="top-bar">
      <view class="icon-btn" @click="goMenu">
        <AppIcon name="back" :size="24" />
      </view>
    </view>

    <text class="t-title">附近门店</text>

    <view class="segment mode-segment">
      <view
        :class="['segment-item', bag.mode === 'pickup' ? 'on' : '']"
        @click="setMode('pickup')"
      >
        <text>到店自取</text>
      </view>
      <view
        :class="['segment-item', bag.mode === 'delivery' ? 'on' : '']"
        @click="setMode('delivery')"
      >
        <text>预约配送</text>
      </view>
    </view>

    <view class="subline-row">
      <view class="subline-left">
        <AppIcon name="pin" :size="17" />
        <text>{{ locationText }}</text>
      </view>
      <text class="text-btn relocate" @click="locate">
        {{ locationStatus === 'granted' ? '刷新定位' : '重新定位' }}
      </text>
    </view>

    <view v-if="loading && stores.length === 0" class="state-box">
      <AppIcon name="cup" :size="47" />
      <text>门店加载中…</text>
    </view>
    <view v-else-if="stores.length === 0" class="empty-state">
      <AppIcon name="cup" :size="47" />
      <text class="empty-title">暂无营业中的门店</text>
      <view class="primary-btn" @click="loadStores()">
        <text>刷新</text>
        <view class="btn-arrow"><AppIcon name="arrow" :size="23" /></view>
      </view>
    </view>

    <view v-else>
      <view
        v-for="(store, index) in stores"
        :key="store.store_id"
        :class="[
          'glass store-item',
          shop.selectedStore?.store_id === store.store_id ? 'picked' : '',
        ]"
        @click="chooseStore(store)"
      >
        <view :class="['avatar', 'a' + ((index % 5) + 1)]">
          <image
            v-if="store.cover_image_url"
            class="drink-img avatar-img"
            :src="store.cover_image_url"
            mode="aspectFit"
          />
          <view v-else class="img-placeholder avatar-img avatar-img-empty">
            <AppIcon name="cup" :size="28" />
          </view>
        </view>
        <view class="store-body">
          <text class="store-name">{{ store.merchant_name }} · {{ store.store_name }}</text>
          <view class="small-text store-meta">
            <AppIcon name="star" :size="13" fill />
            <text>{{ store.rating === null ? '—' : store.rating.toFixed(1) }}</text>
            <text v-if="store.distance_meters !== null">　{{ formatDistance(store.distance_meters) }}</text>
            <text v-if="bag.mode === 'delivery'">　配送费 {{ formatMoney(store.delivery_fee_cents) }}</text>
            <text v-else>　{{ store.open_time }}–{{ store.close_time }}</text>
          </view>
          <text class="small-text">{{ store.address }}</text>
        </view>
        <view class="store-tail">
          <AppIcon
            :name="shop.selectedStore?.store_id === store.store_id ? 'check' : 'next'"
            :size="18"
          />
        </view>
      </view>
    </view>

    <BottomSheet v-if="pendingStore" @close="pendingStore = null">
      <text class="sheet-title">切换到 {{ pendingStore.merchant_name }}？</text>
      <text class="sheet-text">切换商家将清空当前购物袋。</text>
      <view class="primary-btn" @click="confirmSwitch">
        <text>确认切换</text>
      </view>
    </BottomSheet>
  </view>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import AppIcon from '../../components/AppIcon.vue'
import BottomSheet from '../../components/BottomSheet.vue'
import { fetchStores } from '../../api'
import { useBagStore } from '../../stores/bag'
import { useShopStore } from '../../stores/shop'
import type { FulfillmentMode, PublicStore } from '../../types'
import { formatDistance, formatMoney } from '../../utils/format'
import { getCurrentLocation } from '../../utils/location'

const stores = ref<PublicStore[]>([])
const loading = ref(false)
const locationStatus = ref<'idle' | 'locating' | 'granted' | 'denied'>('idle')
const pendingStore = ref<PublicStore | null>(null)

const bag = useBagStore()
const shop = useShopStore()

const locationText = computed(() => {
  if (locationStatus.value === 'locating') return '正在获取定位…'
  if (locationStatus.value === 'granted') return '已按距离排序'
  if (locationStatus.value === 'denied') return '未授权定位，按默认顺序展示'
  return '正在获取定位…'
})

const loadStores = async (coords?: { lat: number; lng: number }) => {
  loading.value = true
  try {
    const data = await fetchStores(coords)
    stores.value = data.list
  } catch (err) {
    uni.showToast({ title: err instanceof Error ? err.message : '加载门店失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}

const locate = async () => {
  locationStatus.value = 'locating'
  const coords = await getCurrentLocation()
  if (coords) {
    locationStatus.value = 'granted'
    await loadStores(coords)
  } else {
    locationStatus.value = 'denied'
    await loadStores()
  }
}

onMounted(async () => {
  await loadStores()
  void locate()
})

const setMode = (next: FulfillmentMode) => {
  bag.setMode(next)
}

const goMenu = () => {
  uni.switchTab({ url: '/pages/menu/index' })
}

const applySelect = (store: PublicStore) => {
  shop.setStore(store)
  pendingStore.value = null
  goMenu()
}

const chooseStore = (store: PublicStore) => {
  const current = shop.selectedStore
  if (current && current.store_id === store.store_id) {
    goMenu()
    return
  }
  if (!bag.isEmpty) {
    pendingStore.value = store
    return
  }
  applySelect(store)
}

const confirmSwitch = () => {
  if (!pendingStore.value) return
  bag.clear()
  applySelect(pendingStore.value)
}
</script>

<style scoped>
.mode-segment {
  margin-bottom: 14px;
}

.subline-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin: 20px 0;
  color: #554f48;
}

.subline-left {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
  font-size: 15px;
}

.relocate {
  flex: none;
  font-size: 13px;
}

.store-item {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  min-height: 119px;
  margin: 14px 0;
  padding: 20px 12px;
  text-align: left;
}

.store-item.picked {
  border-color: transparent;
  box-shadow: inset 0 0 0 1.5px #39342e, 0 8px 18px #2d120e18;
}

.avatar {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 72px;
  height: 72px;
  border-radius: 50%;
  background: #e5c8b66b;
}

.avatar-img {
  width: 68px;
  height: 65px;
}

.avatar-img-empty {
  border-radius: 50%;
  background: transparent;
  color: #7a6b5c;
}

.a1,
.a4 {
  background: #f8d5a575;
}

.a2,
.a5 {
  background: #c2d7c38a;
}

.a3 {
  background: #e6d2c18a;
}

.store-body {
  flex: 1;
  min-width: 0;
}

.store-name {
  display: block;
  font-size: 17px;
  font-weight: 650;
  letter-spacing: -0.3px;
  line-height: 1.35;
}

.store-item .small-text {
  margin: 3px 0;
  font-size: 13px;
}

.store-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 2px;
}

.store-tail {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
}
</style>
