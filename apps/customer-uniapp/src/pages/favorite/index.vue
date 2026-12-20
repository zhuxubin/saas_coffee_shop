<template>
  <view class="app-page has-nav favorite-page">
    <view class="top-bar">
      <view class="icon-btn" @click="goMenu">
        <AppIcon name="back" :size="24" />
      </view>
    </view>

    <text class="t-title">我的收藏</text>

    <view v-if="!auth.isLoggedIn" class="empty-state">
      <AppIcon name="cup" :size="47" />
      <text class="empty-title">登录后查看收藏</text>
      <view class="primary-btn" @click="goLogin">
        <text>去登录</text>
        <view class="btn-arrow"><AppIcon name="arrow" :size="23" /></view>
      </view>
    </view>

    <template v-else>
      <view v-if="favorites.loading && favorites.items.length === 0" class="state-box">
        <AppIcon name="cup" :size="47" />
        <text>收藏加载中…</text>
      </view>

      <view v-else-if="favorites.items.length === 0" class="empty-state">
        <AppIcon name="cup" :size="47" />
        <text class="empty-title">{{ shop.selectedStore ? '本店暂无收藏' : '暂无收藏' }}</text>
        <view class="primary-btn" @click="goMenu">
          <text>去逛逛</text>
          <view class="btn-arrow"><AppIcon name="arrow" :size="23" /></view>
        </view>
      </view>

      <template v-else>
        <view v-for="section in sections" :key="section.key" class="section">
          <view class="section-head">
            <text class="t-section fav-section-title">{{ section.title }}</text>
            <text class="section-sub">{{ section.subtitle }}</text>
          </view>

          <view v-if="section.items.length === 0" class="fav-empty">
            <AppIcon name="cup" :size="36" />
            <text>本店暂无收藏，去菜单逛逛吧。</text>
            <text class="text-btn" @click="goMenu">去逛逛</text>
          </view>

          <template v-else>
            <view v-for="item in section.items" :key="item.product_id" class="product-row">
              <view class="prod-info" @click="openProduct(item)">
                <image
                  v-if="item.image_url"
                  class="drink-img prod-img"
                  :src="item.image_url"
                  mode="aspectFit"
                />
                <view v-else class="img-placeholder prod-img">
                  <AppIcon name="cup" :size="26" />
                </view>
                <view class="prod-text">
                  <view class="fav-title-row">
                    <text class="prod-name">{{ item.name }}</text>
                    <text v-if="item.status === 'off_shelf'" class="off-tag">已下架</text>
                  </view>
                  <text class="small-text">{{ item.flavor_note }}</text>
                  <text v-if="section.showStore" class="small-text fav-store">
                    {{ item.merchant_name }} · {{ item.store_name }}
                  </text>
                  <text class="prod-price">{{ formatMoney(item.base_price_cents) }}</text>
                </view>
              </view>
              <view class="fav-actions">
                <view class="add-btn glass" @click="openProduct(item)">
                  <AppIcon name="plus" :size="21" />
                </view>
                <text class="remove-btn" @click.stop="onRemove(item)">
                  {{ removingId === item.product_id ? '取消中…' : '取消收藏' }}
                </text>
              </view>
            </view>
          </template>
        </view>
      </template>
    </template>

    <TabNav current="fav" />
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import AppIcon from '../../components/AppIcon.vue'
import TabNav from '../../components/TabNav.vue'
import { ApiError } from '../../api/http'
import { useAuthStore } from '../../stores/auth'
import { useFavoritesStore } from '../../stores/favorites'
import { useShopStore } from '../../stores/shop'
import type { FavoriteItem } from '../../types'
import { formatMoney } from '../../utils/format'

interface FavoriteSection {
  key: string
  title: string
  subtitle: string
  items: FavoriteItem[]
  showStore: boolean
}

const auth = useAuthStore()
const favorites = useFavoritesStore()
const shop = useShopStore()
const removingId = ref<number | null>(null)

const currentStoreFavorites = computed(() => {
  const store = shop.selectedStore
  if (!store) return []
  return favorites.items.filter((item) => item.store_id === store.store_id)
})

const otherStoreFavorites = computed(() => {
  const store = shop.selectedStore
  if (!store) return favorites.items
  return favorites.items.filter((item) => item.store_id !== store.store_id)
})

const sections = computed<FavoriteSection[]>(() => {
  if (favorites.items.length === 0) return []
  const store = shop.selectedStore
  if (!store) {
    return [
      {
        key: 'all',
        title: '全部收藏',
        subtitle: `${favorites.items.length} 件`,
        items: favorites.items,
        showStore: true,
      },
    ]
  }
  const list: FavoriteSection[] = [
    {
      key: 'current',
      title: `${store.merchant_name} · ${store.store_name}`,
      subtitle: '当前门店',
      items: currentStoreFavorites.value,
      showStore: false,
    },
  ]
  if (otherStoreFavorites.value.length > 0) {
    list.push({
      key: 'other',
      title: '其他门店收藏',
      subtitle: '按商品归属展示',
      items: otherStoreFavorites.value,
      showStore: true,
    })
  }
  return list
})

onShow(() => {
  if (!auth.isLoggedIn) {
    favorites.reset()
    return
  }
  favorites.refresh().catch((err) => {
    if (err instanceof ApiError && err.statusCode === 401) return
    uni.showToast({ title: err instanceof Error ? err.message : '加载收藏失败', icon: 'none' })
  })
})

const goLogin = () => {
  uni.navigateTo({ url: '/pages/login/index' })
}

const goMenu = () => {
  uni.switchTab({ url: '/pages/menu/index' })
}

const openProduct = (item: FavoriteItem) => {
  uni.navigateTo({ url: `/pages/product/index?id=${item.product_id}` })
}

const onRemove = async (item: FavoriteItem) => {
  if (removingId.value !== null) return
  removingId.value = item.product_id
  try {
    await favorites.remove(item.product_id)
    uni.showToast({ title: '已取消收藏', icon: 'none' })
  } catch (err) {
    if (err instanceof ApiError && err.statusCode === 401) {
      auth.logout()
      favorites.reset()
      return
    }
    uni.showToast({ title: err instanceof Error ? err.message : '取消收藏失败', icon: 'none' })
  } finally {
    removingId.value = null
  }
}
</script>

<style scoped>
.section {
  margin-bottom: 10px;
}

.section-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
  margin: 19px 0 2px;
}

.fav-section-title {
  margin: 0;
}

.section-sub {
  flex: none;
  font-size: 13px;
  color: var(--muted);
}

.fav-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  padding: 26px 0 14px;
  font-size: 14px;
  color: var(--muted);
  text-align: center;
}

.fav-empty .text-btn {
  color: var(--ink);
}

.fav-title-row {
  display: flex;
  align-items: center;
  gap: 6px;
}

.off-tag {
  flex: none;
  padding: 1px 6px;
  border-radius: 10px;
  background: #14131012;
  font-size: 11px;
  line-height: 1.5;
  color: var(--muted);
}

.fav-store {
  color: #93512c;
}

.fav-actions {
  display: flex;
  flex: none;
  flex-direction: column;
  align-items: center;
  gap: 6px;
}

.remove-btn {
  font-size: 12px;
  font-weight: 600;
  color: var(--muted);
  white-space: nowrap;
}
</style>
