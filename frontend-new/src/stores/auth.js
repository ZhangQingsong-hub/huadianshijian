import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import api from '../api'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token') || '')
  const role = ref(localStorage.getItem('role') || '')
  const username = ref(localStorage.getItem('username') || '')
  const isLoggedIn = computed(() => !!token.value)
  const isAdmin = computed(() => role.value === 'admin')

  async function login(phone, password, captchaId, captchaAns) {
    const res = await api.post('/public/login', { phone, password, captcha_id: captchaId, captcha_ans: captchaAns })
    token.value = res.data.token; role.value = res.data.role; username.value = res.data.username
    localStorage.setItem('token', res.data.token); localStorage.setItem('role', res.data.role); localStorage.setItem('username', res.data.username)
    return res.data
  }

  async function register(phone, usernameVal, password, captchaId, captchaAns) {
    return (await api.post('/public/register', { phone, username: usernameVal, password, captcha_id: captchaId, captcha_ans: captchaAns })).data
  }

  function logout() {
    token.value = ''; role.value = ''; username.value = ''
    localStorage.removeItem('token'); localStorage.removeItem('role'); localStorage.removeItem('username')
  }

  return { token, role, username, isLoggedIn, isAdmin, login, register, logout }
})
