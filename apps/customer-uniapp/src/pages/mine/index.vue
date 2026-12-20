<template>
  <view class="app-page has-nav mine-page">
    <view class="top-bar">
      <view class="icon-btn" @click="goMenu">
        <AppIcon name="back" :size="24" />
      </view>
    </view>

    <text class="t-title">我的</text>

    <view class="glass info-card">
      <text class="info-name">{{ auth.isLoggedIn ? displayName : '未登录' }}</text>
      <text v-if="!auth.isLoggedIn" class="info-phone">
        登录后可保存地址、收藏与订单
      </text>
      <text v-else-if="auth.customer?.name && auth.customer?.phone" class="info-phone">
        {{ auth.customer.phone }}
      </text>
    </view>

    <view v-if="!auth.isLoggedIn" class="shoplink" @click="goLogin">
      <AppIcon name="user" :size="21" />
      <text>手机号登录</text>
      <view class="shoplink-tail"><AppIcon name="next" :size="18" /></view>
    </view>
    <view class="shoplink" @click="goOrders">
      <AppIcon name="order" :size="21" />
      <text>我的订单</text>
      <view class="shoplink-tail"><AppIcon name="next" :size="18" /></view>
    </view>
    <view class="shoplink" @click="goFavorites">
      <AppIcon name="heart" :size="21" />
      <text>本店收藏</text>
      <view class="shoplink-tail"><AppIcon name="next" :size="18" /></view>
    </view>
    <view class="shoplink" @click="goAddresses">
      <AppIcon name="pin" :size="21" />
      <text>收货地址</text>
      <view class="shoplink-tail"><AppIcon name="next" :size="18" /></view>
    </view>
    <view class="shoplink" @click="goStores">
      <AppIcon name="store" :size="21" />
      <text>切换门店</text>
      <view class="shoplink-tail"><AppIcon name="next" :size="18" /></view>
    </view>

    <view v-if="auth.isLoggedIn" class="mine-logout" @click="logout">
      <text>退出登录</text>
    </view>

    <TabNav current="mine" />
  </view>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import AppIcon from '../../components/AppIcon.vue'
import TabNav from '../../components/TabNav.vue'
import { useAuthStore } from '../../stores/auth'
import { useFavoritesStore } from '../../stores/favorites'

const auth = useAuthStore()
const favorites = useFavoritesStore()

const displayName = computed(
  () => auth.customer?.name || auth.customer?.phone || '已登录',
)

onShow(() => {
  if (auth.token) {
    void auth.refreshProfile()
  }
})

const goMenu = () => {
  uni.switchTab({ url: '/pages/menu/index' })
}

const goOrders = () => {
  uni.switchTab({ url: '/pages/orders/index' })
}

const goFavorites = () => {
  uni.switchTab({ url: '/pages/favorite/index' })
}

const goLogin = () => {
  uni.navigateTo({ url: '/pages/login/index' })
}

const goStores = () => {
  uni.navigateTo({ url: '/pages/stores/index' })
}

const goAddresses = () => {
  uni.navigateTo({ url: '/pages/address/index' })
}

const logout = () => {
  auth.logout()
  favorites.reset()
  uni.showToast({ title: '已退出登录', icon: 'none' })
}
</script>

<style scoped>
.info-card {
  margin: 18px 0;
  padding: 20px;
}

.info-name {
  display: block;
  font-size: 20px;
  font-weight: 650;
  letter-spacing: -0.5px;
  line-height: 1.35;
}

.info-phone {
  display: block;
  margin-top: 3px;
  font-size: 15px;
}

.mine-logout {
  display: flex;
  justify-content: center;
  margin-top: 22px;
  font-size: 14px;
  font-weight: 600;
  color: #a53a2a;
}
</style>
