<template>
  <div class="login-page">
    <div class="login-bg"></div>
    <div class="login-card glass-card-strong">
      <div class="brand-title">花点时间</div>
      <div class="brand-subtitle">
        <span class="subtitle-line"></span>
        <span class="subtitle-text">为生活添一抹花香</span>
        <span class="subtitle-line"></span>
      </div>
      <form class="login-form" @submit.prevent="handleLogin">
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
          <label for="password">密码</label>
          <input
            id="password"
            v-model="password"
            type="password"
            placeholder="请输入密码"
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
        <button type="submit" class="btn-gold login-btn" :disabled="loading">
          <span v-if="loading" class="spinner"></span>
          <span v-else>登录</span>
        </button>
      </form>
      <p class="switch-link">
        还没有账号？<router-link to="/register">立即注册</router-link>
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
  } catch {
    // ignore
  }
}

onMounted(() => {
  fetchCaptcha()
})

async function handleLogin() {
  errorMsg.value = ''
  if (!phone.value.trim() || !password.value.trim()) {
    errorMsg.value = '请输入手机号和密码'
    return
  }
  if (!captchaAns.value.trim()) {
    errorMsg.value = '请输入验证码'
    return
  }
  loading.value = true
  try {
    const data = await authStore.login(
      phone.value.trim(),
      password.value,
      captchaId.value,
      captchaAns.value.trim()
    )
    if (data.role === 'admin') {
      router.push('/admin')
    } else {
      router.push('/')
    }
  } catch (e) {
    fetchCaptcha()
    errorMsg.value = e?.response?.data?.msg || e?.response?.data?.message || '登录失败，请重试'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  overflow: hidden;
}
.login-bg {
  position: fixed;
  inset: 0;
  background:
    radial-gradient(ellipse at 20% 30%, rgba(244, 114, 182, 0.3) 0%, transparent 50%),
    radial-gradient(ellipse at 80% 70%, rgba(202, 138, 4, 0.15) 0%, transparent 50%),
    linear-gradient(135deg, #FDF2F8 0%, #FCE7F3 40%, #FEF3C7 100%);
  z-index: -1;
}
.login-card {
  width: 400px;
  max-width: 90vw;
  padding: 36px 36px 32px;
  border-radius: 20px;
  text-align: center;
}
.brand-title {
  font-family: var(--font-display);
  font-size: 40px;
  color: var(--color-primary);
  margin-bottom: 0;
  line-height: 1.1;
}
.brand-subtitle {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  margin-bottom: 26px;
}
.subtitle-line {
  width: 28px;
  height: 1.5px;
  background: linear-gradient(90deg, transparent, var(--color-primary));
  border-radius: 1px;
}
.subtitle-line:last-child {
  background: linear-gradient(90deg, var(--color-primary), transparent);
}
.subtitle-text {
  font-family: var(--font-display);
  font-size: 16px;
  color: var(--color-primary-dark);
  letter-spacing: 2px;
}
.captcha-row {
  display: flex;
  gap: 10px;
  align-items: stretch;
}
.captcha-img {
  width: 150px;
  height: 40px;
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
  font-size: 18px;
}
.captcha-input::placeholder {
  letter-spacing: 1px;
  font-weight: 400;
  font-size: 13px;
}

.login-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
  text-align: left;
}
.form-group {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.form-group label {
  font-size: 13px;
  font-weight: 500;
  color: var(--text-h);
}
.form-input {
  padding: 9px 12px;
  border: 1px solid rgba(255, 255, 255, 0.4);
  border-radius: 8px;
  font-size: 15px;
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
/* Override browser autofill white background */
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
.login-btn {
  width: 100%;
  padding: 10px;
  font-size: 15px;
  border-radius: 8px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  transition: opacity 0.2s;
}
.login-btn:disabled {
  opacity: 0.7;
  cursor: not-allowed;
}
.switch-link {
  margin-top: 16px;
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
