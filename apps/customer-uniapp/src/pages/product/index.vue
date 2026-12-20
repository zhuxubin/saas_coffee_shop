<template>
  <view class="app-page has-footer detail-page">
    <view class="top-bar">
      <view class="icon-btn" @click="goBack">
        <AppIcon name="back" :size="24" />
      </view>
      <view class="icon-btn" @click="toggleFavorite">
        <AppIcon name="heart" :size="24" :fill="favorited" />
      </view>
    </view>

    <view v-if="loading && !product" class="state-box">
      <AppIcon name="cup" :size="47" />
      <text>商品加载中…</text>
    </view>
    <view v-else-if="loadError" class="state-box">
      <AppIcon name="cup" :size="47" />
      <text>{{ loadError }}</text>
      <view class="retry-btn" @click="loadDetail">重新加载</view>
    </view>

    <template v-else-if="product">
      <view class="still">
        <image
          v-if="product.image_url"
          class="drink-img still-pic"
          :src="product.image_url"
          mode="aspectFit"
        />
        <view v-else class="img-placeholder still-pic still-pic-empty">
          <AppIcon name="cup" :size="56" />
        </view>
        <image class="drink-img still-bean still-one" :src="BEAN_ONE" mode="aspectFit" />
        <image class="drink-img still-bean still-two" :src="BEAN_TWO" mode="aspectFit" />
        <image class="drink-img still-bean still-three" :src="BEAN_ONE" mode="aspectFit" />
      </view>

      <view class="product-title-row">
        <text class="product-name">{{ product.name }}</text>
        <text class="product-price">{{ formatMoney(product.base_price_cents) }}</text>
      </view>
      <text class="notes">{{ product.flavor_note }}</text>
      <text v-if="product.status !== 'on_sale'" class="off-note">该商品已下架，暂不可下单</text>

      <template v-if="cupGroup">
        <text class="detail-heading">选择杯型</text>
        <view class="sizes">
          <view
            v-for="(option, index) in cupGroup.options"
            :key="option.id"
            :class="['size', 's' + index]"
            @click="selectOption(cupGroup, option)"
          >
            <view class="glass size-glass">
              <image
                v-if="product.image_url"
                class="drink-img size-img"
                :src="product.image_url"
                mode="aspectFit"
              />
              <view v-else class="img-placeholder size-img size-img-empty">
                <AppIcon name="cup" :size="20" />
              </view>
              <view v-if="isSelected(cupGroup, option)" class="size-check">
                <AppIcon name="check" :size="14" />
              </view>
            </view>
            <text class="size-name">{{ option.name }}</text>
            <text v-if="option.spec_label" class="size-label">{{ option.spec_label }}</text>
          </view>
        </view>
      </template>

      <template v-if="tempGroup">
        <text class="detail-heading">温度</text>
        <view class="segment">
          <view
            v-for="option in tempGroup.options"
            :key="option.id"
            :class="['segment-item', isSelected(tempGroup, option) ? 'on' : '']"
            @click="selectOption(tempGroup, option)"
          >
            <text>{{ option.name }}</text>
          </view>
        </view>
      </template>

      <template v-for="group in addonGroups" :key="group.id">
        <text class="detail-heading">{{ sectionTitle(group) }}</text>
        <view
          v-for="option in group.options"
          :key="option.id"
          class="extra-row"
          @click="selectOption(group, option)"
        >
          <view :class="['tick', isSelected(group, option) ? 'on' : '']">
            <AppIcon name="check" :size="15" />
          </view>
          <text>{{ option.name }}</text>
          <text v-if="option.price_delta_cents > 0" class="extra-delta">
            +{{ formatMoney(option.price_delta_cents) }}
          </text>
        </view>
      </template>

      <view class="footer-bar">
        <view
          :class="['primary-btn', product.status === 'on_sale' ? '' : 'disabled']"
          @click="onOrderClick"
        >
          <text>
            {{
              product.status === 'on_sale'
                ? `加入购物袋 · ${formatMoney(totalPriceCents)}`
                : '已下架，暂不可下单'
            }}
          </text>
          <view class="btn-arrow"><AppIcon name="arrow" :size="23" /></view>
        </view>
      </view>
    </template>
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onLoad, onShow } from '@dcloudio/uni-app'
import AppIcon from '../../components/AppIcon.vue'
import { fetchProductDetail } from '../../api'
import { ApiError } from '../../api/http'
import { useAuthStore } from '../../stores/auth'
import { useBagStore } from '../../stores/bag'
import { useFavoritesStore } from '../../stores/favorites'
import type { ProductDetail, SpecGroup, SpecOption } from '../../types'
import { formatMoney } from '../../utils/format'
import { BEAN_ONE, BEAN_TWO } from '../../utils/images'

const auth = useAuthStore()
const bag = useBagStore()
const favorites = useFavoritesStore()

const productId = ref(0)
const product = ref<ProductDetail | null>(null)
const loading = ref(false)
const loadError = ref('')
const selections = ref<Record<number, number[]>>({})
const togglingFavorite = ref(false)

const favorited = computed(() => auth.isLoggedIn && favorites.isFavorite(productId.value))

const totalPriceCents = computed(() => {
  if (!product.value) return 0
  let total = product.value.base_price_cents
  for (const group of product.value.spec_groups) {
    const selectedIds = selections.value[group.id] ?? []
    for (const option of group.options) {
      if (selectedIds.includes(option.id)) total += option.price_delta_cents
    }
  }
  return total
})

const groupByCode = (code: string) =>
  product.value?.spec_groups.find((group) => group.code === code) ?? null

const cupGroup = computed(() => groupByCode('cup_size'))
const tempGroup = computed(() => groupByCode('temperature'))
const addonGroups = computed(
  () =>
    product.value?.spec_groups.filter(
      (group) => group.code !== 'cup_size' && group.code !== 'temperature',
    ) ?? [],
)

const initSelections = (detail: ProductDetail) => {
  const next: Record<number, number[]> = {}
  for (const group of detail.spec_groups) {
    if (group.select_type === 'single' && group.options.length > 0) {
      next[group.id] = [group.options[0].id]
    } else {
      next[group.id] = []
    }
  }
  selections.value = next
}

const loadDetail = async () => {
  if (productId.value <= 0) return
  loading.value = true
  loadError.value = ''
  try {
    const detail = await fetchProductDetail(productId.value)
    product.value = detail
    initSelections(detail)
    if (auth.isLoggedIn) {
      favorites.refresh().catch(() => {})
    }
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : '加载商品失败'
  } finally {
    loading.value = false
  }
}

onLoad((options) => {
  const raw = options?.id
  const id = raw ? Number(raw) : NaN
  if (!raw || !Number.isInteger(id) || id <= 0) {
    loadError.value = '商品参数无效'
    return
  }
  productId.value = id
  void loadDetail()
})

onShow(() => {
  if (auth.isLoggedIn && productId.value > 0) {
    favorites.refresh().catch(() => {})
  }
})

const sectionTitle = (group: SpecGroup) => {
  if (group.code === 'cup_size') return '选择杯型'
  if (group.code === 'temperature') return '温度'
  if (group.code === 'addon') return '加料'
  return group.name
}

const isSelected = (group: SpecGroup, option: SpecOption) =>
  (selections.value[group.id] ?? []).includes(option.id)

const selectOption = (group: SpecGroup, option: SpecOption) => {
  if (group.select_type === 'multi') {
    const current = selections.value[group.id] ?? []
    selections.value = {
      ...selections.value,
      [group.id]: current.includes(option.id)
        ? current.filter((id) => id !== option.id)
        : [...current, option.id],
    }
    return
  }
  selections.value = { ...selections.value, [group.id]: [option.id] }
}

const buildSpecText = () => {
  if (!product.value) return ''
  const parts: string[] = []
  for (const group of product.value.spec_groups) {
    const selectedIds = selections.value[group.id] ?? []
    for (const option of group.options) {
      if (selectedIds.includes(option.id)) parts.push(option.name)
    }
  }
  return parts.join(' · ')
}

const selectedOptionIds = () => {
  if (!product.value) return []
  const ids: number[] = []
  for (const group of product.value.spec_groups) {
    const selectedIds = selections.value[group.id] ?? []
    for (const option of group.options) {
      if (selectedIds.includes(option.id)) ids.push(option.id)
    }
  }
  return ids
}

const onOrderClick = () => {
  if (!product.value) return
  if (product.value.status !== 'on_sale') {
    uni.showToast({ title: '该商品已下架，暂不可下单', icon: 'none' })
    return
  }
  for (const group of product.value.spec_groups) {
    if (group.required && (selections.value[group.id]?.length ?? 0) === 0) {
      uni.showToast({ title: `请选择${group.name}`, icon: 'none' })
      return
    }
  }
  bag.addItem({
    productId: product.value.id,
    storeId: product.value.store_id,
    name: product.value.name,
    spec: buildSpecText(),
    priceCents: totalPriceCents.value,
    imageUrl: product.value.image_url || undefined,
    qty: 1,
    optionIds: selectedOptionIds(),
  })
  uni.showToast({ title: '已加入购物袋', icon: 'success' })
  setTimeout(() => {
    uni.navigateTo({ url: '/pages/bag/index' })
  }, 250)
}

const toggleFavorite = async () => {
  if (!product.value || togglingFavorite.value) return
  if (!auth.isLoggedIn) {
    uni.showToast({ title: '请先登录后收藏', icon: 'none' })
    setTimeout(() => {
      uni.navigateTo({ url: '/pages/login/index' })
    }, 400)
    return
  }
  togglingFavorite.value = true
  try {
    if (favorites.isFavorite(productId.value)) {
      await favorites.remove(productId.value)
      uni.showToast({ title: '已取消收藏', icon: 'none' })
    } else {
      await favorites.add(productId.value)
      uni.showToast({ title: '已收藏', icon: 'success' })
    }
  } catch (err) {
    if (err instanceof ApiError && err.statusCode === 401) {
      auth.logout()
      uni.showToast({ title: '请重新登录', icon: 'none' })
      return
    }
    uni.showToast({ title: err instanceof Error ? err.message : '操作失败，请稍后重试', icon: 'none' })
  } finally {
    togglingFavorite.value = false
  }
}

const goBack = () => {
  if (getCurrentPages().length > 1) {
    uni.navigateBack()
  } else {
    uni.switchTab({ url: '/pages/menu/index' })
  }
}
</script>

<style scoped>
.still {
  position: relative;
  height: 230px;
  margin: -12px -12px 0;
  z-index: -1;
}

.still-pic {
  position: absolute;
  top: 0;
  left: 2%;
  width: 96%;
  height: 96%;
  filter: drop-shadow(2px 14px 11px #381e1252);
  transform: rotate(-9deg);
}

.still-pic-empty {
  top: 6%;
  left: 14%;
  width: 72%;
  height: 86%;
  border-radius: 36px;
  filter: none;
  transform: none;
}

.still-bean {
  position: absolute;
  width: 6%;
  filter: drop-shadow(1px 5px 4px #45250e52);
}

.still-one {
  left: 10%;
  bottom: 10%;
  transform: rotate(19deg);
}

.still-two {
  top: 9%;
  right: 7%;
  width: 5%;
  transform: rotate(24deg);
}

.still-three {
  left: 18%;
  bottom: 6%;
  width: 4%;
  transform: rotate(95deg);
}

.product-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin: 6px 0 6px;
}

.product-name {
  flex: 1;
  min-width: 0;
  font-size: 29px;
  font-weight: 650;
  letter-spacing: -1px;
  line-height: 1.35;
}

.product-price {
  flex: none;
  font-size: 25px;
  font-weight: 650;
  letter-spacing: -0.8px;
  line-height: 1.35;
}

.notes {
  display: block;
  margin: 2px 0 0;
  font-size: 15px;
  color: #554f48;
}

.off-note {
  display: block;
  margin-top: 8px;
  font-size: 13px;
  font-weight: 600;
  color: #a53a2a;
}

.detail-heading {
  display: block;
  margin: 11px 0 6px;
  font-size: 19px;
  font-weight: 650;
  letter-spacing: -0.3px;
}

.sizes {
  display: flex;
  gap: 15px;
  margin-top: 10px;
}

.size {
  display: block;
  flex: 1;
  min-width: 0;
  text-align: center;
}

.size-glass {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  height: 75px;
  margin-bottom: 6px;
  border-radius: 45%;
}

.size-img {
  position: absolute;
  width: 86%;
  height: 90%;
}

.size-img-empty {
  border-radius: 50%;
}

.s0 .size-img {
  width: 67%;
  height: 68%;
}

.s1 .size-img {
  width: 79%;
  height: 80%;
}

.size-check {
  position: absolute;
  top: -3px;
  right: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: #111111;
  color: #ffffff;
}

.size-name {
  display: block;
  font-size: 15px;
  font-weight: 650;
}

.size-label {
  display: block;
  font-size: 12px;
  color: #554f48;
}

.extra-row {
  display: flex;
  align-items: center;
  gap: 13px;
  width: 100%;
  height: 35px;
  font-size: 16px;
}

.extra-delta {
  margin-left: auto;
  font-weight: 650;
}
</style>
