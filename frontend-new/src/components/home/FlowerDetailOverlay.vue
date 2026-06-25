<template>
  <div class="detail-overlay-wrapper">
    <!-- Empty / no flower selected -->
    <div v-if="!flower && !loading" class="detail-card glass-card-strong detail-empty">
      <div class="empty-icon">🌸</div>
      <p class="empty-text">点击背景中的花朵或下方列表<br>选择一束你心仪的鲜花</p>
    </div>

    <!-- Loading skeleton -->
    <div v-else-if="loading" class="detail-card glass-card-strong detail-loading">
      <div class="skeleton-img"></div>
      <div class="skeleton-line skeleton-line--1"></div>
      <div class="skeleton-line skeleton-line--2"></div>
      <div class="skeleton-line skeleton-line--3"></div>
    </div>

    <!-- Flower detail (v-else completes the chain) -->
    <div v-else>
      <transition name="card-fade" mode="out-in">
        <div v-if="flower" class="detail-card glass-card-strong" :key="flower.id">
          <!-- Left: Image -->
          <div class="detail-image">
            <FlowerPlaceholder :flower="flower" size="large" />
          </div>

          <!-- Right: Info -->
          <div class="detail-body">
            <h1 class="detail-name">{{ flower.name }}</h1>
            <p class="detail-meaning">{{ flower.meaning || '暂无花语' }}</p>

            <div class="detail-meta">
              <span v-if="flower.stock > 0">库存 {{ flower.stock }} 件</span>
              <span v-else class="out-stock">暂时缺货</span>
              <span class="meta-divider" v-if="flower.sales_count">|</span>
              <span v-if="flower.sales_count">已售 {{ flower.sales_count }}</span>
            </div>

            <div class="detail-price">&yen;{{ flower.price }}</div>

            <div class="detail-qty" v-if="flower.stock > 0">
              <button class="qty-btn" @click="qty = Math.max(1, qty - 1)" :disabled="qty <= 1">−</button>
              <span class="qty-val">{{ qty }}</span>
              <button class="qty-btn" @click="qty = Math.min(maxQty, qty + 1)" :disabled="qty >= maxQty">+</button>
            </div>

            <div class="detail-actions" v-if="flower.stock > 0">
              <button class="btn-gold" :disabled="cartLoading" @click="handleAddToCart">
                <span v-if="cartLoading" class="spinner spinner--sm"></span>
                <span v-else>🛒 加入购物车</span>
              </button>
            </div>
            <div v-else class="detail-actions">
              <button class="btn-outline" disabled>暂时缺货</button>
            </div>

            <p v-if="!authStore.isLoggedIn" class="login-hint">
              请先<router-link to="/login">登录</router-link>后操作
            </p>

            <transition name="fade">
              <p v-if="showSuccess" class="success-msg">✓ 已加入购物车</p>
            </transition>
          </div>
        </div>
      </transition>
    </div><!-- v-else -->

  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { useCartStore } from '../../stores/cart'
import { useAuthStore } from '../../stores/auth'
import FlowerPlaceholder from './FlowerPlaceholder.vue'

const props = defineProps({
  flower: { type: Object, default: null },
  loading: { type: Boolean, default: false },
})

const emit = defineEmits(['select-flower'])

const cartStore = useCartStore()
const authStore = useAuthStore()

const qty = ref(1)
const cartLoading = ref(false)
const showSuccess = ref(false)

const maxQty = computed(() => {
  if (!props.flower) return 99
  return Math.min(props.flower.stock || 99, 99)
})

// Reset qty when flower changes
watch(() => props.flower?.id, () => {
  qty.value = 1
  showSuccess.value = false
})

async function handleAddToCart() {
  if (!authStore.isLoggedIn || !props.flower) return
  cartLoading.value = true
  try {
    await cartStore.addToCart(props.flower.id, qty.value)
    showSuccess.value = true
    setTimeout(() => { showSuccess.value = false }, 2500)
  } catch { /* error handled by store */ }
  finally { cartLoading.value = false }
}
</script>

<style scoped>
.detail-overlay-wrapper {
  position: relative;
  z-index: 10;
  width: 100%;
  margin-top: 20px;
}

.detail-card {
  display: flex;
  align-items: center;
  gap: 24px;
  border-radius: var(--radius-md);
  padding: 16px 24px;
  width: 544px;
  min-height: 240px;
  margin: 0 auto;
  box-sizing: border-box;
}

/* Empty state */
.detail-empty {
  padding: 20px 16px;
  text-align: center;
}
.empty-icon {
  font-size: 22px;
  margin-bottom: 6px;
}
.empty-text {
  color: var(--text);
  font-size: 11px;
  line-height: 1.5;
  margin: 0;
}

/* Loading */
.skeleton-img {
  width: 260px; height: 260px;
  border-radius: var(--radius-sm);
  background: rgba(255,255,255,0.3);
  margin: 0 auto 12px;
  animation: skeleton-pulse 1.5s ease-in-out infinite;
}
.skeleton-line {
  height: 10px;
  border-radius: 6px;
  background: rgba(255,255,255,0.3);
  margin: 0 auto 6px;
  animation: skeleton-pulse 1.5s ease-in-out infinite;
}
.skeleton-line--1 { width: 100px; }
.skeleton-line--2 { width: 150px; }
.skeleton-line--3 { width: 80px; }
@keyframes skeleton-pulse {
  0%, 100% { opacity: 0.3; }
  50% { opacity: 0.6; }
}

/* Image — fixed left side */
.detail-image {
  flex-shrink: 0;
  width: 260px;
  height: 260px;
  display: flex;
  align-items: center;
  justify-content: center;
}

/* Body — right side */
.detail-body {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  justify-content: center;
}
.detail-name {
  font-size: 18px;
  font-weight: 700;
  color: var(--color-primary);
  margin: 0 0 4px;
  line-height: 1.2;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.detail-meaning {
  font-size: 13px;
  font-weight: 500;
  color: var(--text);
  margin: 0 0 8px;
  line-height: 1.5;
  max-width: 200px;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

/* Meta */
.detail-meta {
  font-size: 12px;
  font-weight: 500;
  color: var(--text);
  margin-bottom: 8px;
}
.out-stock { color: var(--color-danger); font-weight: 500; }
.meta-divider { margin: 0 4px; opacity: 0.4; }

/* Price */
.detail-price {
  font-size: 18px;
  font-weight: 700;
  color: var(--color-primary);
  margin-bottom: 10px;
}

/* Quantity */
.detail-qty {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 10px;
}
.qty-btn {
  width: 26px; height: 26px;
  border-radius: 50%;
  border: 1px solid var(--border);
  background: rgba(255,255,255,0.6);
  font-size: 14px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-h);
  transition: all var(--transition-fast);
}
.qty-btn:hover:not(:disabled) {
  background: var(--color-primary);
  color: white;
  border-color: var(--color-primary);
}
.qty-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}
.qty-val {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-h);
  min-width: 20px;
  text-align: center;
}

/* Actions */
.detail-actions {
  display: flex;
  gap: 8px;
}
.detail-actions .btn-gold,
.detail-actions .btn-outline {
  padding: 8px 20px;
  font-size: 13px;
  border-radius: 10px;
}

/* Login hint */
.login-hint {
  margin-top: 6px;
  font-size: 10px;
  color: var(--text);
}
.login-hint a {
  color: var(--color-primary);
  font-weight: 500;
}

/* Success feedback */
.success-msg {
  margin-top: 6px;
  color: var(--color-success);
  font-size: 11px;
  font-weight: 500;
}
/* Card transition */
.card-fade-enter-active { transition: opacity 0.25s ease, transform 0.25s ease; }
.card-fade-leave-active { transition: opacity 0.15s ease, transform 0.15s ease; }
.card-fade-enter-from { opacity: 0; transform: translateY(10px); }
.card-fade-leave-to { opacity: 0; transform: translateY(-6px); }

/* Success transition */
.fade-enter-active { transition: opacity 0.3s; }
.fade-leave-active { transition: opacity 0.5s; }
.fade-enter-from,
.fade-leave-to { opacity: 0; }

/* Mobile: stack vertically */
@media (max-width: 640px) {
  .detail-card {
    flex-direction: column;
    padding: 14px;
    gap: 10px;
    width: auto;
  }
  .detail-image {
    width: 160px;
    height: 160px;
  }
  .detail-body {
    text-align: center;
    align-items: center;
  }
  .detail-qty {
    justify-content: center;
  }
  .detail-name { font-size: 14px; }
  .detail-price { font-size: 14px; }
}

@media (prefers-reduced-motion: reduce) {
  .skeleton-pulse { animation: none; }
}
</style>
