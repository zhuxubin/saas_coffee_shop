<template>
  <view class="app-page login-page">
    <view class="top-bar">
      <view class="icon-btn" @click="goBack">
        <AppIcon name="back" :size="24" />
      </view>
    </view>

    <text class="t-title login-title">手机号登录</text>
    <text class="login-sub">未注册的手机号验证后将自动创建账号</text>

    <view class="glass form-card">
      <view class="form-field">
        <text class="form-field-label">手机号</text>
        <input
          v-model="phone"
          class="form-input"
          type="number"
          maxlength="11"
          placeholder="请输入 11 位手机号"
        />
      </view>

      <view class="form-field">
        <text class="form-field-label">验证码</text>
        <view class="code-row">
          <input
            v-model="code"
            class="form-input code-input"
            type="number"
            maxlength="6"
            placeholder="请输入验证码"
          />
          <view
            :class="['code-btn', countdown > 0 || sending ? 'disabled' : '']"
            @click="sendCode"
          >
            <text>{{ countdown > 0 ? `${countdown}s 后重发` : '获取验证码' }}</text>
          </view>
        </view>
      </view>

      <view class="primary-btn" @click="submit">
        <text>{{ submitting ? '登录中…' : '登录' }}</text>
        <view class="btn-arrow"><AppIcon name="arrow" :size="23" /></view>
      </view>
      <text class="login-hint">演示环境验证码固定为 123456</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { onUnmounted, ref } from 'vue'
import AppIcon from '../../components/AppIcon.vue'
import { useAuthStore } from '../../stores/auth'

const auth = useAuthStore()

const phone = ref('')
const code = ref('')
const countdown = ref(0)
const sending = ref(false)
const submitting = ref(false)
let timer: ReturnType<typeof setInterval> | null = null

const phoneValid = () => /^1[3-9]\d{9}$/.test(phone.value.trim())

const startCountdown = () => {
  countdown.value = 60
  timer = setInterval(() => {
    countdown.value -= 1
    if (countdown.value <= 0) {
      if (timer) {
        clearInterval(timer)
        timer = null
      }
      countdown.value = 0
    }
  }, 1000)
}

const sendCode = async () => {
  if (!phoneValid()) {
    uni.showToast({ title: '请输入正确的手机号', icon: 'none' })
    return
  }
  if (countdown.value > 0 || sending.value) return
  sending.value = true
  try {
    await auth.sendCode(phone.value.trim())
    uni.showToast({ title: '验证码已发送（演示固定码 123456）', icon: 'none', duration: 2500 })
    startCountdown()
  } catch (err) {
    uni.showToast({ title: err instanceof Error ? err.message : '发送验证码失败', icon: 'none' })
  } finally {
    sending.value = false
  }
}

const submit = async () => {
  if (!phoneValid()) {
    uni.showToast({ title: '请输入正确的手机号', icon: 'none' })
    return
  }
  if (!code.value.trim()) {
    uni.showToast({ title: '请输入验证码', icon: 'none' })
    return
  }
  if (submitting.value) return
  submitting.value = true
  try {
    await auth.login(phone.value.trim(), code.value.trim())
    uni.showToast({ title: '登录成功', icon: 'success' })
    const pages = getCurrentPages()
    if (pages.length > 1) {
      uni.navigateBack()
    } else {
      uni.switchTab({ url: '/pages/mine/index' })
    }
  } catch (err) {
    uni.showToast({ title: err instanceof Error ? err.message : '登录失败', icon: 'none' })
  } finally {
    submitting.value = false
  }
}

const goBack = () => {
  if (getCurrentPages().length > 1) {
    uni.navigateBack()
  } else {
    uni.switchTab({ url: '/pages/mine/index' })
  }
}

onUnmounted(() => {
  if (timer) {
    clearInterval(timer)
    timer = null
  }
})
</script>

<style scoped>
.login-title {
  margin-bottom: 6px;
}

.login-sub {
  display: block;
  margin: 0 0 20px;
  font-size: 14px;
  color: #554f48;
}

.form-card {
  padding: 22px 20px 20px;
}

.form-field .form-input {
  margin-top: 0;
}

.code-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.code-input {
  flex: 1;
  min-width: 0;
}

.code-btn {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  height: 46px;
  padding: 0 14px;
  border-radius: 13px;
  background: #10100f;
  color: #ffffff;
  font-size: 13px;
  font-weight: 600;
}

.code-btn.disabled {
  opacity: 0.4;
}

.login-hint {
  display: block;
  margin-top: 14px;
  font-size: 12px;
  color: var(--muted);
  text-align: center;
}
</style>
