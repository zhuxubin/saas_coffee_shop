<template>
  <view class="sheet-veil" @click.self="emit('close')">
    <view class="sheet-panel">
      <view class="sheet-close" @click="emit('close')">
        <AppIcon name="close" :size="22" />
      </view>
      <slot />
    </view>
  </view>
</template>

<script setup lang="ts">
import AppIcon from './AppIcon.vue'

const emit = defineEmits<{ (e: 'close'): void }>()
</script>
