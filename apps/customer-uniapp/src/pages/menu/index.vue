<template>
  <view class="app-page has-nav menu-page">
    <view class="top-bar">
      <view class="brand">
        <view class="brand-mark" />
        <text class="brand-name">Doppio</text>
      </view>
      <view class="icon-btn" @click="goBag">
        <AppIcon name="bag" :size="25" />
        <text v-if="bag.totalQty > 0" class="bubble">{{ bag.totalQty }}</text>
      </view>
    </view>

    <view class="location-row" @click="goStores">
      <AppIcon name="pin" :size="18" />
      <text class="location-name">{{ storeLabel }}</text>
      <AppIcon name="down" :size="15" />
    </view>

    <view v-if="!shop.selectedStore" class="empty-state">
      <AppIcon name="cup" :size="47" />
      <text class="empty-title">先选择一家门店</text>
      <view class="primary-btn" @click="goStores">
        <text>选择门店</text>
        <view class="btn-arrow"><AppIcon name="arrow" :size="23" /></view>
      </view>
    </view>

    <template v-else>
      <view class="headline-row">
        <text class="t-title headline-title">咖啡菜单</text>
        <view class="small-pill glass" @click="toggleMode">
          <AppIcon :name="bag.mode === 'delivery' ? 'bike' : 'store'" :size="16" />
          <text>{{ bag.mode === 'delivery' ? '预约配送' : '到店自取' }}</text>
          <AppIcon name="down" :size="14" />
        </view>
      </view>

      <view v-if="loading && !loaded" class="state-box">
        <AppIcon name="cup" :size="47" />
        <text>菜单加载中…</text>
      </view>
      <view v-else-if="loadError" class="state-box">
        <AppIcon name="cup" :size="47" />
        <text>{{ loadError }}</text>
        <view class="retry-btn" @click="loadMenu">重新加载</view>
      </view>

      <template v-else>
        <view v-if="heroProduct" class="hero glass" @click="openProduct(heroProduct.id)">
          <text class="hero-name">{{ heroProduct.name }}</text>
          <text class="hero-price">{{ formatMoney(heroProduct.base_price_cents) }}</text>
          <view class="round-arrow hero-round">
            <AppIcon name="up" :size="19" />
          </view>
          <image
            v-if="heroProduct.image_url"
            class="drink-img hero-pic"
            :src="heroProduct.image_url"
            mode="aspectFit"
          />
          <view v-else class="img-placeholder hero-pic hero-pic-empty">
            <AppIcon name="cup" :size="44" />
          </view>
          <image class="drink-img bean bean-one" :src="BEAN_ONE" mode="aspectFit" />
          <image class="drink-img bean bean-two" :src="BEAN_TWO" mode="aspectFit" />
          <image class="drink-img bean bean-three" :src="BEAN_ONE" mode="aspectFit" />
        </view>

        <scroll-view scroll-x class="categories-scroll" :show-scrollbar="false">
          <view class="categories">
            <view
              :class="['category-item', activeCategoryId === null ? 'active' : '']"
              @click="selectCategory(null)"
            >
              <text>全部</text>
            </view>
            <view
              v-for="category in menu.categories"
              :key="category.id"
              :class="['category-item', activeCategoryId === category.id ? 'active' : '']"
              @click="selectCategory(category.id)"
            >
              <text>{{ category.name }}</text>
            </view>
          </view>
        </scroll-view>

        <text v-if="filteredProducts.length === 0" class="menu-empty">该分类暂无饮品</text>
        <view v-else>
          <view v-for="product in filteredProducts" :key="product.id" class="product-row">
            <view class="prod-info" @click="openProduct(product.id)">
              <image
                v-if="product.image_url"
                class="drink-img prod-img"
                :src="product.image_url"
                mode="aspectFit"
              />
              <view v-else class="img-placeholder prod-img">
                <AppIcon name="cup" :size="26" />
              </view>
              <view class="prod-text">
                <text class="prod-name">{{ product.name }}</text>
                <text class="small-text">{{ product.flavor_note }}</text>
                <text class="prod-price">{{ formatMoney(product.base_price_cents) }}</text>
              </view>
            </view>
            <view class="add-btn glass" @click="openProduct(product.id)">
              <AppIcon name="plus" :size="21" />
            </view>
          </view>
        </view>
      </template>
    </template>

    <TabNav current="menu" />
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import AppIcon from '../../components/AppIcon.vue'
import TabNav from '../../components/TabNav.vue'
import { fetchStoreMenu } from '../../api'
import { useBagStore } from '../../stores/bag'
import { useShopStore } from '../../stores/shop'
import type { MenuData } from '../../types'
import { formatMoney } from '../../utils/format'
import { BEAN_ONE, BEAN_TWO } from '../../utils/images'

const shop = useShopStore()
const bag = useBagStore()

const menu = ref<MenuData>({ store_id: 0, categories: [], products: [] })
const loading = ref(false)
const loaded = ref(false)
const loadError = ref('')
const activeCategoryId = ref<number | null>(null)

const storeLabel = computed(() => {
  const store = shop.selectedStore
  if (!store) return '选择门店'
  return `${store.merchant_name} · ${store.store_name}`
})

const heroProduct = computed(() => menu.value.products[0] ?? null)

const filteredProducts = computed(() => {
  if (activeCategoryId.value === null) return menu.value.products
  return menu.value.products.filter((product) => product.category_id === activeCategoryId.value)
})

const loadMenu = async () => {
  const store = shop.selectedStore
  if (!store) {
    loaded.value = true
    return
  }
  loading.value = true
  loadError.value = ''
  try {
    const data = await fetchStoreMenu(store.store_id)
    menu.value = data
    if (
      activeCategoryId.value !== null &&
      !data.categories.some((category) => category.id === activeCategoryId.value)
    ) {
      activeCategoryId.value = null
    }
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : '加载菜单失败'
  } finally {
    loading.value = false
    loaded.value = true
  }
}

onShow(() => {
  void loadMenu()
})

const selectCategory = (id: number | null) => {
  activeCategoryId.value = id
}

const toggleMode = () => {
  bag.setMode(bag.mode === 'delivery' ? 'pickup' : 'delivery')
}

const goStores = () => {
  uni.navigateTo({ url: '/pages/stores/index' })
}

const goBag = () => {
  uni.navigateTo({ url: '/pages/bag/index' })
}

const openProduct = (productId: number) => {
  uni.navigateTo({ url: `/pages/product/index?id=${productId}` })
}
</script>

<style scoped>
.location-row {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  margin: 5px 0 14px;
  font-size: 14px;
}

.location-name {
  font-weight: 650;
}

.headline-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  margin-bottom: 15px;
}

.headline-title {
  margin: 6px 0 0;
}

.hero {
  position: relative;
  display: block;
  width: calc(100% + 8px);
  height: 169px;
  margin: 0 -4px;
  padding: 21px;
  border-radius: 28px;
  background: linear-gradient(110deg, #fff8f1a6, #fef5ee34);
  text-align: left;
}

.hero-name {
  display: block;
  font-size: 22px;
  font-weight: 650;
  letter-spacing: -0.5px;
  line-height: 1.35;
}

.hero-price {
  display: block;
  font-size: 25px;
  font-weight: 650;
  letter-spacing: -0.8px;
  line-height: 1.35;
}

.hero-round {
  margin-top: 23px;
}

.hero-pic {
  position: absolute;
  top: -11%;
  right: -5.7%;
  width: 65%;
  height: 113%;
  filter: drop-shadow(2px 14px 11px #381e1252);
  transform: rotate(-12deg);
  pointer-events: none;
}

.hero-pic-empty {
  top: 16%;
  right: 2%;
  width: 46%;
  height: 78%;
  border-radius: 28px;
  filter: none;
  transform: none;
}

.bean {
  position: absolute;
  width: 6%;
  filter: drop-shadow(1px 5px 4px #45250e52);
  pointer-events: none;
}

.bean-one {
  left: 42%;
  bottom: -6%;
  transform: rotate(19deg);
}

.bean-two {
  top: -10%;
  right: 2%;
  width: 5%;
  transform: rotate(24deg);
}

.bean-three {
  left: 37%;
  bottom: 3%;
  width: 4%;
  transform: rotate(95deg);
}

.categories-scroll {
  width: 100%;
  margin-top: 19px;
  white-space: nowrap;
}

.categories {
  display: inline-flex;
  min-width: 100%;
  border-bottom: 1px solid #ffffff80;
}

.category-item {
  position: relative;
  display: inline-flex;
  flex: 1 0 auto;
  align-items: center;
  justify-content: center;
  min-width: 78px;
  height: 46px;
  padding: 0 6px;
  font-size: 16px;
  font-weight: 600;
}

.category-item.active::after {
  content: '';
  position: absolute;
  bottom: 0;
  left: 50%;
  width: 56px;
  height: 3px;
  border-radius: 5px;
  background: #171717;
  transform: translateX(-50%);
}

.menu-empty {
  display: block;
  padding: 28px 0;
  font-size: 14px;
  color: var(--muted);
  text-align: center;
}
</style>
