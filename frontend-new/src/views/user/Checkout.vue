<template>
  <div class="checkout-page page-container">
    <router-link to="/cart" class="back-link">← 返回购物车</router-link>
    <h1 class="page-title">确认订单</h1>

    <div v-if="loading" class="loading-wrap">
      <span class="spinner"></span>
      <p>正在加载...</p>
    </div>

    <div v-else class="checkout-layout">
      <!-- Left side: address, delivery date, greeting -->
      <div class="checkout-form-col">
        <!-- Address -->
        <div class="checkout-section glass-card">
          <h3 class="section-title">收货地址</h3>
          <div v-if="address" class="address-info">
            <p class="address-detail">
              <span v-if="address.is_default" class="badge-default">默认</span>
              {{ address.province }} {{ address.city }} {{ address.district }}
              {{ address.detail }}
            </p>
            <p class="address-contact">{{ address.name }} {{ address.phone }}</p>
          </div>
          <div v-else class="no-address">
            <p>暂无收货地址</p>
          </div>
          <router-link to="/addresses" class="btn-outline address-link">管理地址</router-link>
        </div>

        <!-- Delivery Date -->
        <div class="checkout-section glass-card">
          <h3 class="section-title">送达日期</h3>
          <DatePicker v-model="deliveryDate" :min-date="minDate" />
        </div>

        <!-- Greeting Message -->
        <div class="checkout-section glass-card">
          <h3 class="section-title">祝福寄语</h3>
          <textarea
            v-model="greetingMsg"
            class="form-textarea"
            placeholder="写下你的祝福寄语..."
            maxlength="200"
            rows="3"
          ></textarea>
          <div class="char-counter">{{ greetingMsg.length }}/200</div>
        </div>
      </div>

      <!-- Right side: order summary -->
      <div class="checkout-summary-col">
        <div class="checkout-section glass-card-strong">
          <h3 class="section-title">订单商品</h3>
          <div v-if="!selectedItems.length" class="empty-items">
            <p>暂未选择商品，请先去<router-link to="/cart">购物车</router-link>选择</p>
          </div>
          <div v-else class="order-items">
            <div v-for="item in selectedItems" :key="item.id" class="order-item">
              <img
                :src="item.flower_image || item.main_image || item.image_url || item.image || '/placeholder.svg'"
                :alt="item.name"
                class="order-item-img"
              />
              <div class="order-item-info">
                <span class="order-item-name">{{ item.flower_name || item.name }}</span>
                <span class="order-item-qty">x{{ item.quantity }}</span>
              </div>
              <span class="order-item-price">&yen;{{ (item.price * item.quantity).toFixed(2) }}</span>
            </div>
          </div>
          <!-- Points discount -->
          <div v-if="userPoints > 0" class="points-section">
            <div class="points-info">
              <span>我的积分：<strong>{{ userPoints }}</strong>（100积分=¥1）</span>
            </div>
            <div class="points-input-row">
              <label>使用积分：</label>
              <input
                type="number"
                v-model.number="usePoints"
                :max="maxUsablePoints"
                :min="0"
                :step="100"
                class="points-input"
                @input="clampPoints"
              />
              <span class="points-discount">抵扣 ¥{{ pointsDiscount.toFixed(2) }}</span>
            </div>
          </div>
          <div class="order-total">
            <span>合计</span>
            <div class="total-right">
              <span v-if="usePoints > 0" class="original-price">¥{{ total.toFixed(2) }}</span>
              <strong>&yen;{{ finalTotal.toFixed(2) }}</strong>
            </div>
          </div>
          <p v-if="errorMsg" class="error-msg">{{ errorMsg }}</p>
          <button class="btn-gold submit-btn" @click="handleSubmit" :disabled="submitting">
            <span v-if="submitting" class="spinner"></span>
            <span v-else>提交订单</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { useCartStore } from '../../stores/cart'
import api from '../../api'
import DatePicker from '../../components/DatePicker.vue'

const authStore = useAuthStore()
const cartStore = useCartStore()
const router = useRouter()

const loading = ref(true)
const submitting = ref(false)
const errorMsg = ref('')
const address = ref(null)
const deliveryDate = ref('')
const greetingMsg = ref('')
const userPoints = ref(0)
const usePoints = ref(0)

const selectedItems = computed(() =>
  cartStore.items.filter(i => cartStore.selectedIds.includes(i.id))
)
const total = computed(() =>
  selectedItems.value.reduce((s, i) => s + i.price * i.quantity, 0)
)
const maxUsablePoints = computed(() => {
  const maxByBalance = userPoints.value
  const maxByTotal = Math.floor(total.value * 100)
  return Math.min(maxByBalance, maxByTotal)
})
const pointsDiscount = computed(() => usePoints.value / 100)
const finalTotal = computed(() => Math.max(0, total.value - pointsDiscount.value))

function clampPoints() {
  usePoints.value = Math.max(0, Math.min(usePoints.value, maxUsablePoints.value))
  // Round down to nearest 100
  usePoints.value = Math.floor(usePoints.value / 100) * 100
}

const minDate = computed(() => {
  const d = new Date()
  d.setDate(d.getDate() + 1)
  return d.toISOString().split('T')[0]
})

async function fetchData() {
  try {
    const [addrRes, profileRes] = await Promise.all([
      api.get('/user/addresses'),
      api.get('/user/profile'),
    ])
    const list = addrRes.data || addrRes || []
    address.value = list.find(a => a.is_default) || list[0] || null
    const profile = profileRes.data || profileRes
    userPoints.value = profile.points || 0
  } catch { /* ignore */ }
}

async function handleSubmit() {
  errorMsg.value = ''
  if (!address.value) {
    errorMsg.value = '请先添加收货地址'
    return
  }
  if (!deliveryDate.value) {
    errorMsg.value = '请选择送达日期'
    return
  }
  if (!selectedItems.value.length) {
    errorMsg.value = '请选择要购买的商品'
    return
  }
  submitting.value = true
  try {
    const payload = {
      address_id: address.value.id,
      delivery_date: deliveryDate.value,
      greeting_msg: greetingMsg.value,
      cart_item_ids: selectedItems.value.map(i => i.id),
    }
    if (usePoints.value > 0) {
      payload.use_points = usePoints.value
    }
    const res = await api.post('/user/orders', payload)
    const orderId = res.data?.id || res?.id || res?.data
    router.push(`/orders/${orderId}`)
  } catch (e) {
    errorMsg.value = e?.response?.data?.msg || '提交失败，请重试'
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  if (!authStore.isLoggedIn) {
    router.push('/login')
    return
  }
  await cartStore.fetchCart()
  await fetchData()
  loading.value = false
})
</script>

<style scoped>
.checkout-page {
  max-width: 1200px;
  margin: 0 auto;
}

.loading-wrap {
  text-align: center;
  padding: 80px 0;
  color: var(--text);
}

.checkout-layout {
  display: grid;
  grid-template-columns: 1fr 400px;
  gap: 24px;
  align-items: start;
}

.checkout-section {
  padding: 24px;
  border-radius: 16px;
  margin-bottom: 16px;
}
.section-title {
  font-size: 17px;
  font-weight: 600;
  color: var(--text-h);
  margin: 0 0 16px;
}

.address-info {
  margin-bottom: 12px;
}
.address-detail {
  font-size: 15px;
  color: var(--text-h);
  margin: 0 0 4px;
}
.badge-default {
  display: inline-block;
  padding: 2px 10px;
  border-radius: 4px;
  background: rgba(214, 51, 108, 0.1);
  color: var(--color-primary);
  font-size: 12px;
  font-weight: 500;
  margin-right: 8px;
}
.address-contact {
  font-size: 14px;
  color: var(--text);
  margin: 0;
}
.no-address {
  padding: 24px 0;
  text-align: center;
  color: var(--text);
}
.address-link {
  display: inline-block;
  padding: 8px 20px;
  font-size: 14px;
  border-radius: 8px;
  text-decoration: none;
  cursor: pointer;
}

.form-input {
  width: 100%;
  padding: 10px 14px;
  border: 1px solid var(--border);
  border-radius: 10px;
  font-size: 15px;
  background: rgba(255, 255, 255, 0.7);
  color: var(--text-h);
  outline: none;
  box-sizing: border-box;
}
.form-input:focus {
  border-color: var(--color-primary);
}
.form-textarea {
  width: 100%;
  padding: 10px 14px;
  border: 1px solid rgba(251, 207, 232, 0.5);
  border-radius: 10px;
  font-size: 15px;
  background: rgba(255, 255, 255, 0.22);
  backdrop-filter: blur(10px);
  -webkit-backdrop-filter: blur(10px);
  color: var(--text-h);
  outline: none;
  resize: vertical;
  box-sizing: border-box;
  font-family: inherit;
  transition: border-color var(--transition-fast);
}
.form-textarea::placeholder {
  color: var(--text);
  opacity: 0.5;
}
.form-textarea:hover {
  border-color: rgba(236, 72, 153, 0.3);
}
.form-textarea:focus {
  border-color: var(--color-primary);
  box-shadow: 0 0 0 3px rgba(236, 72, 153, 0.08);
}
.char-counter {
  text-align: right;
  font-size: 13px;
  color: var(--text);
  margin-top: 4px;
}

/* Order items */
.order-items {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 16px;
}
.order-item {
  display: flex;
  align-items: center;
  gap: 12px;
}
.order-item-img {
  width: 56px;
  height: 56px;
  border-radius: 8px;
  object-fit: cover;
}
.order-item-info {
  flex: 1;
  min-width: 0;
}
.order-item-name {
  display: block;
  font-size: 14px;
  color: var(--text-h);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.order-item-qty {
  font-size: 13px;
  color: var(--text);
}
.order-item-price {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-primary);
  white-space: nowrap;
}
/* Points */
.points-section {
  padding: 16px;
  background: rgba(139, 92, 246, 0.06);
  border: 1px solid rgba(139, 92, 246, 0.15);
  border-radius: var(--radius-sm);
  margin-bottom: 16px;
}
.points-info {
  font-size: 13px;
  color: var(--text);
  margin-bottom: 10px;
}
.points-info strong {
  color: var(--color-accent);
}
.points-input-row {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 14px;
  color: var(--text);
}
.points-input {
  width: 100px;
  padding: 6px 10px;
  border: 1px solid var(--color-border);
  border-radius: 6px;
  font-size: 14px;
  text-align: center;
}
.points-input:focus {
  border-color: var(--color-accent);
  outline: none;
}
.points-discount {
  color: var(--color-accent);
  font-weight: 600;
  font-size: 14px;
}

.total-right {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
}
.original-price {
  font-size: 13px;
  color: var(--text);
  text-decoration: line-through;
}

.order-total {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding-top: 16px;
  border-top: 1px solid var(--border);
  font-size: 16px;
  color: var(--text);
  margin-bottom: 16px;
}
.order-total strong {
  font-size: 24px;
  color: var(--color-primary);
}

.error-msg {
  font-size: 13px;
  color: var(--color-danger);
  margin-bottom: 12px;
  text-align: center;
}
.submit-btn {
  width: 100%;
  padding: 14px;
  font-size: 16px;
  border-radius: 12px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
}
.submit-btn:disabled {
  opacity: 0.7;
  cursor: not-allowed;
}

@media (max-width: 768px) {
  .checkout-layout {
    grid-template-columns: 1fr;
  }
}
</style>
