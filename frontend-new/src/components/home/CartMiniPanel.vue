<template>
  <div class="cart-mini glass-card-strong">
    <!-- Header -->
    <div class="cart-mini-header">
      <h3 class="cart-mini-title">🛒 购物车<span v-if="items.length">（共 {{ items.length }} 件）</span></h3>
    </div>

    <!-- Not logged in -->
    <div v-if="!authStore.isLoggedIn" class="cart-mini-state">
      <p class="state-text">登录后查看购物车</p>
      <router-link to="/login" class="btn-primary btn-sm">去登录</router-link>
    </div>

    <!-- Loading -->
    <div v-else-if="cartStore.loading && !items.length" class="cart-mini-state">
      <div class="spinner"></div>
    </div>

    <!-- Empty -->
    <div v-else-if="!items.length" class="cart-mini-state">
      <p class="state-icon">🌸</p>
      <p class="state-text">购物车是空的</p>
      <p class="state-hint">从下方鲜花列表挑选心仪的花束吧</p>
    </div>

    <!-- Cart items -->
    <div v-else class="cart-mini-items">
      <div
        v-for="item in items"
        :key="item.id"
        class="cart-mini-item"
      >
        <FlowerPlaceholder :flower="item" size="small" />
        <div class="cart-item-info">
          <span class="cart-item-name">{{ item.flower_name || '鲜花' }}</span>
          <span class="cart-item-price">&yen;{{ item.price }} × {{ item.quantity }}</span>
        </div>
        <div class="cart-item-controls">
          <button class="ctrl-btn" @click="decrease(item)" :disabled="item.quantity <= 1" aria-label="减少数量">−</button>
          <span class="ctrl-qty">{{ item.quantity }}</span>
          <button class="ctrl-btn" @click="increase(item)" :disabled="item.quantity >= (item.stock || 99)" aria-label="增加数量">+</button>
          <button class="ctrl-remove" @click="removeItem(item.id)" aria-label="移除">×</button>
        </div>
      </div>
    </div>

    <!-- Footer -->
    <div v-if="items.length && authStore.isLoggedIn" class="cart-mini-footer">
      <div class="cart-total">
        <span class="total-label">合计</span>
        <span class="total-price">&yen;{{ cartTotal }}</span>
      </div>
      <router-link to="/cart" class="btn-gold btn-sm">去结算 →</router-link>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useCartStore } from '../../stores/cart'
import { useAuthStore } from '../../stores/auth'
import FlowerPlaceholder from './FlowerPlaceholder.vue'

const cartStore = useCartStore()
const authStore = useAuthStore()

const items = computed(() => cartStore.items || [])

const cartTotal = computed(() => {
  return items.value.reduce((sum, item) => {
    return sum + (item.price || 0) * (item.quantity || 0)
  }, 0).toFixed(2)
})

async function increase(item) {
  try {
    await cartStore.updateQuantity(item.id, item.quantity + 1)
  } catch { /* ignore */ }
}

async function decrease(item) {
  if (item.quantity <= 1) return
  try {
    await cartStore.updateQuantity(item.id, item.quantity - 1)
  } catch { /* ignore */ }
}

async function removeItem(itemId) {
  try {
    await cartStore.removeItem(itemId)
  } catch { /* ignore */ }
}
</script>

<style scoped>
.cart-mini {
  border-radius: var(--radius-lg);
  padding: 14px;
  display: flex;
  flex-direction: column;
  max-height: 590px;
}

/* Header */
.cart-mini-header {
  margin-bottom: 11px;
}
.cart-mini-title {
  font-family: var(--font-display);
  font-size: 16px;
  color: var(--color-primary);
  margin: 0;
}

/* States */
.cart-mini-state {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 21px 6px;
  text-align: center;
}
.state-icon { font-size: 24px; margin: 0 0 6px; }
.state-text { font-size: 12px; font-weight: 500; color: var(--text); margin: 0 0 6px; }
.state-hint { font-size: 10px; color: var(--text); opacity: 0.85; margin: 0; }

/* Items */
.cart-mini-items {
  flex: 1;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding-right: 3px;
}
.cart-mini-item {
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 7px;
  background: rgba(255,255,255,0.4);
  border-radius: var(--radius-sm);
  transition: background var(--transition-fast);
}
.cart-mini-item:hover {
  background: rgba(255,255,255,0.6);
}
.cart-item-info {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.cart-item-name {
  font-size: 11px;
  font-weight: 600;
  color: var(--text-h);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.cart-item-price {
  font-size: 10px;
  font-weight: 600;
  color: var(--color-primary);
}
.cart-item-controls {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}
.ctrl-btn {
  width: 19px; height: 19px;
  border-radius: 50%;
  border: 1px solid var(--border);
  background: white;
  font-size: 10px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-h);
  transition: all var(--transition-fast);
}
.ctrl-btn:hover:not(:disabled) {
  background: var(--color-primary);
  color: white;
  border-color: var(--color-primary);
}
.ctrl-btn:disabled {
  opacity: 0.3;
  cursor: not-allowed;
}
.ctrl-qty {
  font-size: 9px;
  font-weight: 600;
  color: var(--text-h);
  min-width: 12px;
  text-align: center;
}
.ctrl-remove {
  width: 18px; height: 18px;
  border-radius: 50%;
  border: none;
  background: transparent;
  font-size: 12px;
  cursor: pointer;
  color: var(--text);
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all var(--transition-fast);
}
.ctrl-remove:hover {
  background: var(--color-danger);
  color: white;
}

/* Footer */
.cart-mini-footer {
  margin-top: 11px;
  padding-top: 10px;
  border-top: 1px solid var(--border);
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.cart-total {
  display: flex;
  flex-direction: column;
}
.total-label {
  font-size: 9px;
  color: var(--text);
}
.total-price {
  font-size: 14px;
  font-weight: 700;
  color: var(--color-primary);
}
</style>
