<template>
  <div class="flower-detail-page page-container">
    <router-link to="/flowers" class="back-link">← 返回鲜花列表</router-link>
    <div v-if="loading" class="loading-wrap">
      <span class="spinner"></span>
      <p>正在加载...</p>
    </div>
    <div v-else-if="error" class="empty-state">
      <p>加载失败，请刷新重试</p>
    </div>
    <div v-else-if="!flower" class="empty-state">
      <p>鲜花不存在</p>
    </div>
    <div v-else class="detail-layout">
      <!-- Left: Image -->
      <div class="detail-image-wrap">
        <img
          :src="flower.main_image || flower.image_url || flower.image || '/placeholder.svg'"
          :alt="flower.name"
          class="detail-image"
        />
      </div>

      <!-- Right: Info -->
      <div class="detail-info glass-card">
        <span class="badge-category">{{ flower.category_name || '鲜花' }}</span>
        <h1 class="detail-name">{{ flower.name }}</h1>
        <p class="detail-meaning">{{ flower.meaning || '暂无花语' }}</p>
        <div class="detail-price">&yen;{{ flower.price }}</div>
        <div class="detail-meta">
          <span>库存：{{ flower.stock || 0 }}</span>
          <span>已售：{{ flower.sales_count || 0 }}</span>
        </div>

        <!-- Quantity selector -->
        <div class="quantity-row">
          <span class="qty-label">数量</span>
          <div class="qty-control">
            <button class="qty-btn" :disabled="quantity <= 1" @click="quantity--">-</button>
            <span class="qty-display">{{ quantity }}</span>
            <button class="qty-btn" :disabled="quantity >= (flower.stock || 99)" @click="quantity++">+</button>
          </div>
        </div>

        <!-- Buttons -->
        <div class="detail-actions">
          <button class="btn-gold" @click="handleAddToCart" :disabled="cartLoading">
            <span v-if="cartLoading" class="spinner"></span>
            <span v-else>加入购物车</span>
          </button>
          <button class="btn-primary" @click="handleBuyNow">
            立即购买
          </button>
        </div>
        <p v-if="loginPrompt" class="login-prompt">
          请先<router-link to="/login">登录</router-link>后操作
        </p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { useCartStore } from '../../stores/cart'
import api from '../../api'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const cartStore = useCartStore()

const flower = ref(null)
const loading = ref(false)
const error = ref(false)
const quantity = ref(1)
const cartLoading = ref(false)
const loginPrompt = ref(false)

async function fetchFlower() {
  loading.value = true
  error.value = false
  try {
    const id = route.params.id
    const res = await api.get(`/public/flowers/${id}`)
    flower.value = res.data || res
  } catch {
    error.value = true
  } finally {
    loading.value = false
  }
}

async function handleAddToCart() {
  if (!authStore.isLoggedIn) {
    loginPrompt.value = true
    return
  }
  loginPrompt.value = false
  cartLoading.value = true
  try {
    await cartStore.addToCart(flower.value.id, quantity.value)
    // 已加入购物车
  } catch { /* ignore */ } finally {
    cartLoading.value = false
  }
}

function handleBuyNow() {
  if (!authStore.isLoggedIn) {
    loginPrompt.value = true
    return
  }
  loginPrompt.value = false
  cartStore.addToCart(flower.value.id, quantity.value).then(() => {
    router.push('/cart')
  }).catch(() => { /* ignore */ })
}

onMounted(() => {
  fetchFlower()
})
</script>

<style scoped>
.flower-detail-page {
  max-width: 1200px;
  margin: 0 auto;
}

.loading-wrap {
  text-align: center;
  padding: 100px 0;
  color: var(--text);
}

.detail-layout {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 36px;
  align-items: start;
}

.detail-image-wrap {
  border-radius: 16px;
  overflow: hidden;
}
.detail-image {
  width: 100%;
  height: 420px;
  object-fit: cover;
  border-radius: 16px;
}

.detail-info {
  padding: 32px;
  border-radius: 16px;
}

.badge-category {
  display: inline-block;
  padding: 4px 14px;
  border-radius: 20px;
  background: rgba(214, 51, 108, 0.1);
  color: var(--color-primary);
  font-size: 13px;
  font-weight: 500;
  margin-bottom: 12px;
}

.detail-name {
  font-size: 28px;
  font-weight: 700;
  color: var(--text-h);
  margin: 0 0 8px;
}

.detail-meaning {
  font-size: 15px;
  color: var(--text);
  margin-bottom: 16px;
  line-height: 1.6;
}

.detail-price {
  font-size: 32px;
  font-weight: 700;
  color: var(--color-primary);
  margin-bottom: 12px;
}

.detail-meta {
  display: flex;
  gap: 24px;
  font-size: 14px;
  color: var(--text);
  margin-bottom: 24px;
  padding-bottom: 20px;
  border-bottom: 1px solid var(--border);
}

.quantity-row {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 24px;
}
.qty-label {
  font-size: 15px;
  font-weight: 500;
  color: var(--text-h);
}
.qty-control {
  display: flex;
  align-items: center;
  border: 1px solid var(--border);
  border-radius: 10px;
  overflow: hidden;
}
.qty-btn {
  width: 40px;
  height: 36px;
  border: none;
  background: rgba(0, 0, 0, 0.04);
  font-size: 18px;
  cursor: pointer;
  color: var(--text-h);
  transition: background 0.2s;
}
.qty-btn:hover:not(:disabled) {
  background: rgba(214, 51, 108, 0.1);
}
.qty-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}
.qty-display {
  width: 48px;
  text-align: center;
  font-size: 16px;
  font-weight: 600;
  color: var(--text-h);
}

.detail-actions {
  display: flex;
  gap: 12px;
}
.detail-actions .btn-gold,
.detail-actions .btn-primary {
  flex: 1;
  padding: 14px;
  font-size: 16px;
  border-radius: 12px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
}

.login-prompt {
  margin-top: 14px;
  font-size: 13px;
  color: var(--color-danger);
}
.login-prompt a {
  color: var(--color-primary);
  font-weight: 500;
}

.empty-state {
  text-align: center;
  padding: 100px 0;
  color: var(--text);
}

@media (max-width: 768px) {
  .detail-layout {
    grid-template-columns: 1fr;
  }
  .detail-image {
    height: 300px;
  }
}
</style>
