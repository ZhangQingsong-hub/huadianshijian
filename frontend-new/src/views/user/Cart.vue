<template>
  <div class="cart-page page-container">
    <router-link to="/" class="back-link">← 返回首页</router-link>
    <h1 class="page-title">我的购物车</h1>

    <div v-if="cartStore.loading" class="loading-wrap">
      <span class="spinner"></span>
      <p>正在加载...</p>
    </div>
    <div v-else-if="!cartStore.items.length" class="empty-state">
      <p>购物车是空的</p>
      <router-link to="/flowers" class="btn-gold">去逛逛</router-link>
    </div>
    <template v-else>
      <!-- Select All -->
      <div class="cart-header glass-card">
        <label class="select-all">
          <input
            type="checkbox"
            :checked="allSelected"
            @change="cartStore.toggleSelectAll()"
          />
          <span>全选</span>
        </label>
      </div>

      <!-- Cart Items -->
      <div class="cart-items">
        <div
          v-for="item in cartStore.items"
          :key="item.id"
          class="cart-item glass-card"
        >
          <input
            type="checkbox"
            :checked="cartStore.selectedIds.includes(item.id)"
            class="item-checkbox"
            @change="toggleItem(item.id)"
          />
          <img
            :src="item.flower_image || item.main_image || item.image_url || item.image || '/placeholder.svg'"
            :alt="item.name"
            class="item-img"
          />
          <div class="item-info">
            <h4 class="item-name">{{ item.flower_name || item.name }}</h4>
            <span class="item-price">&yen;{{ item.price }}</span>
          </div>
          <div class="qty-control">
            <button class="qty-btn" :disabled="item.quantity <= 1" @click="changeQty(item.id, item.quantity - 1)">-</button>
            <span class="qty-display">{{ item.quantity }}</span>
            <button class="qty-btn" @click="changeQty(item.id, item.quantity + 1)">+</button>
          </div>
          <div class="item-subtotal">&yen;{{ (item.price * item.quantity).toFixed(2) }}</div>
          <button class="btn-outline btn-remove" @click="handleRemove(item.id)">删除</button>
        </div>
      </div>

      <!-- Footer Bar -->
      <div class="cart-footer glass-card-strong">
        <div class="footer-left">
          <label class="select-all">
            <input
              type="checkbox"
              :checked="allSelected"
              @change="cartStore.toggleSelectAll()"
            />
            <span>全选</span>
          </label>
        </div>
        <div class="footer-right">
          <span class="total-text">
            合计：<strong>&yen;{{ cartStore.totalAmount.toFixed(2) }}</strong>
          </span>
          <button class="btn-gold checkout-btn" @click="goCheckout" :disabled="!cartStore.items.length">去结算</button>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { useCartStore } from '../../stores/cart'
const authStore = useAuthStore()
const cartStore = useCartStore()
const router = useRouter()

const allSelected = computed(() =>
  cartStore.items.length > 0 && cartStore.selectedIds.length === cartStore.items.length
)

function goCheckout() {
  // Auto-select all items before navigating
  cartStore.selectedIds = cartStore.items.map(i => i.id)
  router.push('/checkout')
}

function toggleItem(id) {
  const idx = cartStore.selectedIds.indexOf(id)
  if (idx >= 0) {
    cartStore.selectedIds.splice(idx, 1)
  } else {
    cartStore.selectedIds.push(id)
  }
}

async function changeQty(itemId, newQty) {
  if (newQty < 1) return
  try {
    await cartStore.updateQuantity(itemId, newQty)
  } catch { /* ignore */ }
}

async function handleRemove(itemId) {
  try {
    await cartStore.removeItem(itemId)
  } catch { /* ignore */ }
}

onMounted(() => {
  if (authStore.isLoggedIn) {
    cartStore.fetchCart()
  } else {
    router.push('/login')
  }
})
</script>

<style scoped>
.cart-page {
  max-width: 900px;
  margin: 0 auto;
}

.loading-wrap {
  text-align: center;
  padding: 80px 0;
  color: var(--text);
}

.empty-state {
  text-align: center;
  padding: 80px 0;
  color: var(--text);
}
.empty-state .btn-gold {
  display: inline-block;
  margin-top: 16px;
  padding: 12px 32px;
  border-radius: 10px;
  text-decoration: none;
  font-size: 15px;
}

.cart-header {
  padding: 14px 20px;
  border-radius: 12px;
  margin-bottom: 12px;
}
.select-all {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  font-size: 15px;
  color: var(--text-h);
}
.select-all input {
  width: 18px;
  height: 18px;
  cursor: pointer;
}

.cart-items {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 20px;
}

.cart-item {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 16px;
  border-radius: 14px;
}
.item-checkbox {
  width: 18px;
  height: 18px;
  cursor: pointer;
  flex-shrink: 0;
}
.item-img {
  width: 80px;
  height: 80px;
  border-radius: 10px;
  object-fit: cover;
  flex-shrink: 0;
}
.item-info {
  flex: 1;
  min-width: 0;
}
.item-name {
  font-size: 15px;
  font-weight: 600;
  color: var(--text-h);
  margin: 0 0 6px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.item-price {
  font-size: 16px;
  font-weight: 700;
  color: var(--color-primary);
}

.qty-control {
  display: flex;
  align-items: center;
  border: 1px solid var(--border);
  border-radius: 8px;
  overflow: hidden;
  flex-shrink: 0;
}
.qty-btn {
  width: 32px;
  height: 30px;
  border: none;
  background: rgba(0, 0, 0, 0.04);
  font-size: 16px;
  cursor: pointer;
  color: var(--text-h);
}
.qty-btn:hover:not(:disabled) {
  background: rgba(214, 51, 108, 0.1);
}
.qty-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}
.qty-display {
  width: 36px;
  text-align: center;
  font-size: 14px;
  font-weight: 600;
  color: var(--text-h);
}

.item-subtotal {
  font-size: 16px;
  font-weight: 600;
  color: var(--color-primary);
  white-space: nowrap;
  flex-shrink: 0;
}

.btn-remove {
  padding: 8px 14px;
  font-size: 13px;
  border-radius: 8px;
  cursor: pointer;
  flex-shrink: 0;
}

/* Footer */
.cart-footer {
  position: sticky;
  bottom: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 24px;
  border-radius: 14px;
  backdrop-filter: blur(12px);
}
.footer-right {
  display: flex;
  align-items: center;
  gap: 16px;
}
.total-text {
  font-size: 16px;
  color: var(--text);
}
.total-text strong {
  font-size: 22px;
  color: var(--color-primary);
}
.checkout-btn {
  padding: 12px 32px;
  font-size: 16px;
  border-radius: 12px;
  text-decoration: none;
}
</style>
