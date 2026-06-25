<template>
  <div class="register-page">
    <div class="register-bg"></div>
    <div class="register-card glass-card-strong">
      <div class="brand-title">花点时间</div>
      <div class="brand-subtitle">
        <span class="subtitle-line"></span>
        <span class="subtitle-text">加入我们，开启花香之旅</span>
        <span class="subtitle-line"></span>
      </div>
      <form class="register-form" @submit.prevent="handleRegister">
        <div class="form-group">
          <label for="phone">手机号</label>
          <input
            id="phone"
            v-model="phone"
            type="text"
            placeholder="请输入手机号"
            maxlength="11"
            class="form-input"
          />
        </div>
        <div class="form-group">
          <label for="username">用户名</label>
          <input
            id="username"
            v-model="username"
            type="text"
            placeholder="请输入用户名"
            class="form-input"
          />
        </div>
        <div class="form-group">
          <label for="password">密码</label>
          <input
            id="password"
            v-model="password"
            type="password"
            placeholder="请输入密码（至少6位）"
            class="form-input"
          />
        </div>
        <div class="form-group">
          <label>人机验证</label>
          <div class="captcha-row">
            <div
              class="captcha-img"
              v-html="captchaSvg"
              @click="fetchCaptcha"
              title="点击刷新验证码"
            ></div>
            <input
              v-model="captchaAns"
              type="text"
              placeholder="请输入验证码"
              maxlength="4"
              class="form-input captcha-input"
              autocomplete="off"
            />
          </div>
        </div>
        <p v-if="errorMsg" class="error-msg">{{ errorMsg }}</p>
        <button type="submit" class="btn-gold register-btn" :disabled="loading">
          <span v-if="loading" class="spinner"></span>
          <span v-else>注册</span>
        </button>
      </form>
      <p class="switch-link">
        已有账号？<router-link to="/login">立即登录</router-link>
      </p>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import api from '../../api'

const phone = ref('')
const username = ref('')
const password = ref('')
const loading = ref(false)
const errorMsg = ref('')
const router = useRouter()
const authStore = useAuthStore()

const captchaSvg = ref('')
const captchaId = ref('')
const captchaAns = ref('')

async function fetchCaptcha() {
  try {
    const res = await api.get('/public/captcha')
    captchaSvg.value = res.data.svg
    captchaId.value = res.data.captcha_id
    captchaAns.value = ''
  } catch { /* ignore */ }
}

onMounted(() => {
  fetchCaptcha()
})

async function handleRegister() {
  errorMsg.value = ''
  if (!phone.value.trim() || !username.value.trim() || !password.value.trim()) {
    errorMsg.value = '请填写所有字段'
    return
  }
  if (password.value.length < 6) {
    errorMsg.value = '密码至少需要6位字符'
    return
  }
  if (!captchaAns.value.trim()) {
    errorMsg.value = '请输入验证码'
    return
  }
  loading.value = true
  try {
    await authStore.register(
      phone.value.trim(),
      username.value.trim(),
      password.value,
      captchaId.value,
      captchaAns.value.trim()
    )
    router.push('/login')
  } catch (e) {
    fetchCaptcha()
    errorMsg.value = e?.response?.data?.msg || e?.response?.data?.message || '注册失败，请重试'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.register-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  overflow: hidden;
}
.register-bg {
  position: fixed;
  inset: 0;
  background:
    radial-gradient(ellipse at 20% 30%, rgba(244, 114, 182, 0.3) 0%, transparent 50%),
    radial-gradient(ellipse at 80% 70%, rgba(202, 138, 4, 0.15) 0%, transparent 50%),
    linear-gradient(135deg, #FDF2F8 0%, #FCE7F3 40%, #FEF3C7 100%);
  z-index: -1;
}
.register-card {
  width: 400px;
  max-width: 90vw;
  padding: 28px 36px 26px;
  border-radius: 20px;
  text-align: center;
}
.brand-title {
  font-family: var(--font-display);
  font-size: 36px;
  color: var(--color-primary);
  margin-bottom: 0;
  line-height: 1.1;
}
.brand-subtitle {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  margin-bottom: 20px;
}
.subtitle-line {
  width: 22px;
  height: 1.5px;
  background: linear-gradient(90deg, transparent, var(--color-primary));
  border-radius: 1px;
}
.subtitle-line:last-child {
  background: linear-gradient(90deg, var(--color-primary), transparent);
}
.subtitle-text {
  font-family: var(--font-display);
  font-size: 14px;
  color: var(--color-primary-dark);
  letter-spacing: 2px;
}
.register-form {
  display: flex;
  flex-direction: column;
  gap: 10px;
  text-align: left;
}
.form-group {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.form-group label {
  font-size: 12px;
  font-weight: 500;
  color: var(--text-h);
}
.captcha-row {
  display: flex;
  gap: 10px;
  align-items: stretch;
}
.captcha-img {
  width: 140px;
  height: 37px;
  border-radius: 8px;
  overflow: hidden;
  cursor: pointer;
  flex-shrink: 0;
  line-height: 0;
}
.captcha-img :deep(svg) {
  display: block;
  width: 100%;
  height: 100%;
}
.captcha-input {
  flex: 1;
  min-width: 0;
  text-transform: uppercase;
  letter-spacing: 4px;
  text-align: center;
  font-weight: 700;
  font-size: 16px;
}
.captcha-input::placeholder {
  letter-spacing: 1px;
  font-weight: 400;
  font-size: 12px;
}
.form-input {
  padding: 8px 12px;
  border: 1px solid rgba(255, 255, 255, 0.4);
  border-radius: 8px;
  font-size: 14px;
  background: rgba(255, 255, 255, 0.18);
  backdrop-filter: blur(10px);
  -webkit-backdrop-filter: blur(10px);
  color: var(--text-h);
  outline: none;
  transition: border-color 0.2s, box-shadow 0.2s;
}
.form-input::placeholder {
  color: var(--text);
  opacity: 0.55;
}
.form-input:hover {
  border-color: rgba(255, 255, 255, 0.55);
}
.form-input:focus {
  border-color: var(--color-primary);
}
.form-input:-webkit-autofill,
.form-input:-webkit-autofill:hover,
.form-input:-webkit-autofill:focus,
.form-input:-webkit-autofill:active {
  -webkit-background-clip: text;
  -webkit-text-fill-color: var(--text-h);
  transition: background-color 5000s ease-in-out 0s;
  box-shadow: inset 0 0 0 1000px rgba(255, 255, 255, 0.18);
  backdrop-filter: blur(10px);
}
.error-msg {
  font-size: 13px;
  color: var(--color-danger);
  margin: 0;
}
.register-btn {
  width: 100%;
  padding: 9px;
  font-size: 15px;
  border-radius: 8px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  transition: opacity 0.2s;
}
.register-btn:disabled {
  opacity: 0.7;
  cursor: not-allowed;
}
.switch-link {
  margin-top: 12px;
  font-size: 13px;
  color: var(--text);
}
.switch-link a {
  color: var(--color-primary);
  text-decoration: none;
  font-weight: 500;
}
.switch-link a:hover {
  text-decoration: underline;
}
</style>
