<template>
  <view class="app-page address-page">
    <view class="top-bar">
      <view class="icon-btn" @click="goBack">
        <AppIcon name="back" :size="24" />
      </view>
    </view>

    <view class="addr-head">
      <text class="addr-title">收货地址</text>
      <view v-if="auth.isLoggedIn" class="glass add-address-btn" @click="openCreate">
        <AppIcon name="plus" :size="15" />
        <text>新增地址</text>
      </view>
    </view>
    <text v-if="auth.isLoggedIn && selectMode" class="addr-sub">
      点击地址即可设为本次配送地址
    </text>

    <view v-if="!auth.isLoggedIn" class="empty-state">
      <AppIcon name="pin" :size="47" />
      <text class="empty-title">登录后管理收货地址</text>
      <view class="primary-btn" @click="goLogin">
        <text>去登录</text>
        <view class="btn-arrow"><AppIcon name="arrow" :size="23" /></view>
      </view>
    </view>

    <template v-else>
      <view v-if="loading && addresses.length === 0" class="state-box">
        <AppIcon name="pin" :size="47" />
        <text>地址加载中…</text>
      </view>

      <view v-else-if="addresses.length === 0" class="empty-state">
        <AppIcon name="pin" :size="47" />
        <text class="empty-title">还没有收货地址</text>
        <view class="primary-btn" @click="openCreate">
          <text>新增地址</text>
          <view class="btn-arrow"><AppIcon name="arrow" :size="23" /></view>
        </view>
      </view>

      <view v-else class="address-list">
        <view
          v-for="address in addresses"
          :key="address.id"
          :class="['glass address-card', selectMode && address.is_default ? 'picked' : '']"
          @click="onSelect(address)"
        >
          <view class="addr-contact">
            <text class="addr-name">{{ address.contact_name }}</text>
            <text class="addr-phone">{{ address.contact_phone }}</text>
            <text v-if="address.is_default" class="default-tag">默认</text>
          </view>
          <text class="addr-detail">{{ address.detail_address }}</text>
          <view class="addr-actions">
            <text
              v-if="!address.is_default"
              class="addr-action"
              @click.stop="onSetDefault(address)"
            >
              设为默认
            </text>
            <text class="addr-action" @click.stop="openEdit(address)">编辑</text>
            <text class="addr-action danger" @click.stop="onDelete(address)">删除</text>
          </view>
        </view>
      </view>
    </template>

    <BottomSheet v-if="showForm" @close="showForm = false">
      <text class="sheet-title">{{ editingId ? '编辑地址' : '新增地址' }}</text>
      <view class="form-field">
        <text class="form-field-label">联系人</text>
        <input
          v-model="form.contact_name"
          class="form-input"
          maxlength="32"
          placeholder="收货人姓名"
        />
      </view>
      <view class="form-field">
        <text class="form-field-label">手机号码</text>
        <input
          v-model="form.contact_phone"
          class="form-input"
          type="number"
          maxlength="11"
          placeholder="11 位手机号"
        />
      </view>
      <view class="form-field">
        <text class="form-field-label">详细地址</text>
        <input
          v-model="form.detail_address"
          class="form-input"
          maxlength="128"
          placeholder="街道、门牌号、楼层等"
        />
      </view>
      <view class="default-row" @click="form.is_default = !form.is_default">
        <view :class="['tick', form.is_default ? 'on' : '']">
          <AppIcon name="check" :size="15" />
        </view>
        <text>设为默认地址</text>
      </view>
      <view class="primary-btn" @click="saveForm">
        <text>{{ saving ? '保存中…' : '保存地址' }}</text>
      </view>
    </BottomSheet>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { onLoad, onShow } from '@dcloudio/uni-app'
import AppIcon from '../../components/AppIcon.vue'
import BottomSheet from '../../components/BottomSheet.vue'
import {
  createAddress,
  deleteAddress,
  fetchAddresses,
  setDefaultAddress,
  updateAddress,
} from '../../api'
import { ApiError } from '../../api/http'
import { useAuthStore } from '../../stores/auth'
import type { Address, AddressInput } from '../../types'

const auth = useAuthStore()

const selectMode = ref(false)
const addresses = ref<Address[]>([])
const loading = ref(false)
const showForm = ref(false)
const editingId = ref<number | null>(null)
const saving = ref(false)
const form = ref<AddressInput>({
  contact_name: '',
  contact_phone: '',
  detail_address: '',
  is_default: false,
})

onLoad((options) => {
  selectMode.value = options?.select === '1'
})

const loadAddresses = async () => {
  if (!auth.token) {
    addresses.value = []
    return
  }
  loading.value = true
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
  } finally {
    loading.value = false
  }
}

onShow(() => {
  void loadAddresses()
})

const goLogin = () => uni.navigateTo({ url: '/pages/login/index' })

const goBack = () => {
  if (getCurrentPages().length > 1) {
    uni.navigateBack()
  } else {
    uni.switchTab({ url: '/pages/mine/index' })
  }
}

const openCreate = () => {
  editingId.value = null
  form.value = {
    contact_name: auth.customer?.name || '',
    contact_phone: auth.customer?.phone || '',
    detail_address: '',
    is_default: addresses.value.length === 0,
  }
  showForm.value = true
}

const openEdit = (address: Address) => {
  editingId.value = address.id
  form.value = {
    contact_name: address.contact_name,
    contact_phone: address.contact_phone,
    detail_address: address.detail_address,
    is_default: address.is_default,
  }
  showForm.value = true
}

const handleError = (err: unknown, fallback: string) => {
  if (err instanceof ApiError && err.statusCode === 401) {
    auth.logout()
    return
  }
  uni.showToast({ title: err instanceof Error ? err.message : fallback, icon: 'none' })
}

const saveForm = async () => {
  if (!auth.token || saving.value) return
  const input: AddressInput = {
    contact_name: form.value.contact_name.trim(),
    contact_phone: form.value.contact_phone.trim(),
    detail_address: form.value.detail_address.trim(),
    is_default: form.value.is_default,
  }
  if (!input.contact_name) {
    uni.showToast({ title: '请输入联系人', icon: 'none' })
    return
  }
  if (!/^1[3-9]\d{9}$/.test(input.contact_phone)) {
    uni.showToast({ title: '请输入正确的手机号', icon: 'none' })
    return
  }
  if (!input.detail_address) {
    uni.showToast({ title: '请输入详细地址', icon: 'none' })
    return
  }
  saving.value = true
  try {
    if (editingId.value) {
      await updateAddress(auth.token, editingId.value, input)
    } else {
      await createAddress(auth.token, input)
    }
    showForm.value = false
    await loadAddresses()
    uni.showToast({ title: '地址已保存', icon: 'success' })
  } catch (err) {
    handleError(err, '保存地址失败')
  } finally {
    saving.value = false
  }
}

const onSetDefault = async (address: Address) => {
  if (!auth.token) return
  try {
    await setDefaultAddress(auth.token, address.id)
    await loadAddresses()
    uni.showToast({ title: '已设为默认地址', icon: 'none' })
  } catch (err) {
    handleError(err, '设置默认地址失败')
  }
}

const onDelete = (address: Address) => {
  uni.showModal({
    title: '删除地址',
    content: `确定删除「${address.detail_address}」吗？`,
    success: (res) => {
      if (res.confirm) void doDelete(address)
    },
  })
}

const doDelete = async (address: Address) => {
  if (!auth.token) return
  try {
    await deleteAddress(auth.token, address.id)
    await loadAddresses()
    uni.showToast({ title: '地址已删除', icon: 'none' })
  } catch (err) {
    handleError(err, '删除地址失败')
  }
}

const onSelect = async (address: Address) => {
  if (!selectMode.value || !auth.token) return
  if (address.is_default) {
    uni.navigateBack()
    return
  }
  try {
    await setDefaultAddress(auth.token, address.id)
    uni.showToast({ title: '已选择该地址', icon: 'none' })
    setTimeout(() => uni.navigateBack(), 250)
  } catch (err) {
    handleError(err, '选择地址失败')
  }
}
</script>

<style scoped>
.addr-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin: 6px 0 12px;
}

.addr-title {
  font-size: 29px;
  font-weight: 650;
  letter-spacing: -1px;
  line-height: 1.35;
}

.add-address-btn {
  display: inline-flex;
  flex: none;
  align-items: center;
  gap: 4px;
  padding: 7px 11px;
  border-radius: 28px;
  font-size: 13px;
  font-weight: 600;
}

.addr-sub {
  display: block;
  margin: 0 0 14px;
  font-size: 13px;
  color: var(--muted);
}

.address-list {
  display: flex;
  flex-direction: column;
  gap: 14px;
  margin-top: 4px;
}

.address-card {
  padding: 16px 18px;
}

.address-card.picked {
  border-color: transparent;
  box-shadow: inset 0 0 0 1.5px #39342e, 0 8px 18px #2d120e18;
}

.addr-contact {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.addr-name {
  font-size: 17px;
  font-weight: 650;
  letter-spacing: -0.3px;
}

.addr-phone {
  font-size: 14px;
  color: #554f48;
}

.default-tag {
  padding: 1px 7px;
  border-radius: 10px;
  background: #141310;
  color: #ffffff;
  font-size: 11px;
  font-weight: 600;
  line-height: 1.5;
}

.addr-detail {
  display: block;
  margin-top: 4px;
  font-size: 14px;
  line-height: 1.5;
  color: #554f48;
}

.addr-actions {
  display: flex;
  justify-content: flex-end;
  gap: 16px;
  margin-top: 12px;
  padding-top: 10px;
  border-top: var(--line);
}

.addr-action {
  font-size: 13px;
  font-weight: 600;
}

.addr-action.danger {
  color: #a53a2a;
}

.form-field .form-input {
  margin-top: 0;
}

.default-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 2px 0 20px;
  font-size: 14px;
  font-weight: 550;
}
</style>
