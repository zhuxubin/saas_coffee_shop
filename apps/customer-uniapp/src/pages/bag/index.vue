<template>
  <view class="app-page paper-soft has-footer bag-page">
    <view class="top-bar">
      <view class="icon-btn" @click="goMenu">
        <AppIcon name="back" :size="24" />
      </view>
      <text class="text-btn" @click="goMenu">继续选购</text>
    </view>

    <text class="t-title">购物袋</text>

    <view v-if="bag.isEmpty" class="empty-state">
      <AppIcon name="cup" :size="47" />
      <text class="empty-title">购物袋还是空的</text>
      <view class="primary-btn" @click="goMenu">
        <text>去点咖啡</text>
        <view class="btn-arrow"><AppIcon name="arrow" :size="23" /></view>
      </view>
    </view>

    <template v-else>
      <view v-for="(item, index) in bag.items" :key="`${item.productId}-${item.spec}`" class="bag-line">
        <image
          v-if="item.imageUrl"
          class="drink-img bag-line-img"
          :src="item.imageUrl"
          mode="aspectFit"
        />
        <view v-else class="img-placeholder bag-line-img">
          <AppIcon name="cup" :size="30" />
        </view>
        <view class="bag-line-body">
          <view class="row">
            <text class="bag-line-name">{{ item.name }}</text>
            <text class="bag-line-price">{{ formatMoney(item.priceCents * item.qty) }}</text>
          </view>
          <text class="small-text">{{ item.spec }}</text>
          <view class="counter glass">
            <view class="counter-btn" @click="bag.decrement(index)">
              <AppIcon name="minus" :size="16" />
            </view>
            <text class="counter-qty">{{ item.qty }}</text>
            <view class="counter-btn" @click="bag.increment(index)">
              <AppIcon name="plus" :size="16" />
            </view>
          </view>
        </view>
      </view>

      <view v-if="crossProduct" class="glass cross-card" @click="openProduct(crossProduct.id)">
        <image
          v-if="crossProduct.image_url"
          class="drink-img cross-img"
          :src="crossProduct.image_url"
          mode="aspectFit"
        />
        <view v-else class="img-placeholder cross-img">
          <AppIcon name="cup" :size="24" />
        </view>
        <view class="cross-body">
          <text class="cross-title">再来一杯</text>
          <text class="small-text">
            {{ crossProduct.name }} · {{ formatMoney(crossProduct.base_price_cents) }}
          </text>
        </view>
        <view class="round-arrow cross-tail">
          <AppIcon name="up" :size="19" />
        </view>
      </view>

      <view class="bill-row">
        <text>商品小计</text>
        <text class="bill-value">{{ formatMoney(bag.subtotalCents) }}</text>
      </view>
      <view class="bill-row">
        <view class="mode-toggle" @click="toggleMode">
          <text>{{ bag.mode === 'delivery' ? '预约配送' : '到店自取' }}</text>
          <AppIcon name="down" :size="15" />
        </view>
        <text class="bill-value">
          {{ bag.mode === 'delivery' ? formatMoney(deliveryFeeCents) : '免费' }}
        </text>
      </view>
      <view class="bill-row total">
        <text>合计</text>
        <text class="bill-value">{{ formatMoney(totalCents) }}</text>
      </view>
    </template>

    <view v-if="!bag.isEmpty" class="footer-bar">
      <view class="primary-btn" @click="goCheckout">
        <text>去结算</text>
        <view class="btn-arrow"><AppIcon name="arrow" :size="23" /></view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import AppIcon from '../../components/AppIcon.vue'
import { fetchStoreMenu } from '../../api'
import { useBagStore } from '../../stores/bag'
import { useShopStore } from '../../stores/shop'
import type { MenuProduct } from '../../types'
import { formatMoney } from '../../utils/format'

const bag = useBagStore()
const shop = useShopStore()

const menuProducts = ref<MenuProduct[]>([])

const deliveryFeeCents = computed(() => {
  if (bag.mode !== 'delivery') return 0
  return shop.selectedStore?.delivery_fee_cents ?? 0
})

const totalCents = computed(() => bag.subtotalCents + deliveryFeeCents.value)

const crossProduct = computed(() => {
  const inBag = new Set(bag.items.map((item) => item.productId))
  return menuProducts.value.find((product) => !inBag.has(product.id)) ?? null
})

const loadMenu = async () => {
  const store = shop.selectedStore
  if (!store) {
    menuProducts.value = []
    return
  }
  try {
    const data = await fetchStoreMenu(store.store_id)
    menuProducts.value = data.products
  } catch {
    menuProducts.value = []
  }
}

onShow(() => {
  void loadMenu()
})

const toggleMode = () => {
  bag.setMode(bag.mode === 'delivery' ? 'pickup' : 'delivery')
}

const goMenu = () => uni.switchTab({ url: '/pages/menu/index' })

const openProduct = (productId: number) => {
  uni.navigateTo({ url: `/pages/product/index?id=${productId}` })
}

const goCheckout = () => {
  if (bag.isEmpty) return
  if (!shop.selectedStore) {
    uni.showToast({ title: '请先选择门店', icon: 'none' })
    uni.navigateTo({ url: '/pages/stores/index' })
    return
  }
  uni.navigateTo({ url: '/pages/checkout/index' })
}
</script>

<style scoped>
.mode-toggle {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-weight: 600;
}
</style>
