<template>
  <view class="tab-nav-wrap">
    <view class="tab-nav">
      <view
        v-for="item in items"
        :key="item.key"
        :class="['tab-nav-item', current === item.key ? 'selected' : '']"
        @click="open(item.url)"
      >
        <AppIcon :name="item.icon" :size="23" />
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import AppIcon from './AppIcon.vue'
import type { IconName } from '../utils/icons'

type TabKey = 'menu' | 'fav' | 'orders' | 'mine'

defineProps<{ current: TabKey }>()

const items: { key: TabKey; icon: IconName; url: string }[] = [
  { key: 'menu', icon: 'home', url: '/pages/menu/index' },
  { key: 'fav', icon: 'heart', url: '/pages/favorite/index' },
  { key: 'orders', icon: 'order', url: '/pages/orders/index' },
  { key: 'mine', icon: 'user', url: '/pages/mine/index' },
]

const open = (url: string) => {
  uni.switchTab({ url })
}
</script>
