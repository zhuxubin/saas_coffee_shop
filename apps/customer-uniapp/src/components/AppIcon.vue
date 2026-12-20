<template>
  <view class="app-icon" v-html="svg"></view>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { ICON_PATHS, type IconName } from '../utils/icons'

const props = withDefaults(
  defineProps<{
    name: IconName
    size?: number
    fill?: boolean
  }>(),
  { size: 21, fill: false },
)

const svg = computed(() => {
  const fill = props.fill ? 'currentColor' : 'none'
  return `<svg width="${props.size}" height="${props.size}" viewBox="0 0 24 24" fill="${fill}" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="${ICON_PATHS[props.name]}"/></svg>`
})
</script>

<style scoped>
.app-icon {
  display: inline-flex;
  flex: none;
  align-items: center;
  justify-content: center;
  line-height: 0;
}
</style>
