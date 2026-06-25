import axios from 'axios'
import { useAuthStore } from '../stores/auth'

const api = axios.create({ baseURL: '/api/v1', timeout: 10000 })

api.interceptors.request.use(config => {
  const token = localStorage.getItem('token')
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

api.interceptors.response.use(r => r.data, error => {
  if (error.response?.status === 401) {
    const authStore = useAuthStore()
    authStore.logout()
  }
  return Promise.reject(error)
})

export default api
