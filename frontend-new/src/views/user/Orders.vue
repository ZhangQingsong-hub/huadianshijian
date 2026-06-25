<template>
  <div class="orders-page page-container">
    <router-link to="/" class="back-link">← 返回首页</router-link>
    <h1 class="page-title">我的订单</h1>

    <div v-if="loading" class="loading-wrap">
      <span class="spinner"></span>
      <p>正在加载...</p>
    </div>
    <div v-else-if="!orders.length" class="empty-state">
      <p>暂无订单</p>
      <router-link to="/flowers" class="btn-gold">去逛逛</router-link>
    </div>
    <div v-else class="order-list">
      <div v-for="order in orders" :key="order.id" class="order-card glass-card">
        <div class="order-header">
          <span class="order-no">订单号：{{ order.order_no || order.id }}</span>
          <span class="badge-status" :class="statusClass(order.status)">
            {{ statusText(order.status) }}
          </span>
        </div>
        <div class="order-body" @click="$router.push(`/orders/${order.id}`)">
          <p class="order-items-text">{{ order.item_names || order.items_summary || '订单商品' }}</p>
        </div>
        <div class="order-footer">
          <span class="order-date">{{ order.created_at || order.create_time || '' }}</span>
          <span class="order-total">合计：<strong>&yen;{{ order.total_amount || order.total || 0 }}</strong></span>
          <div class="order-actions">
            <template v-if="order.status === 0">
              <button class="btn-gold btn-sm" @click="openPayModal(order)">去付款</button>
              <button class="btn-outline btn-sm" @click="handleCancel(order.id)">取消订单</button>
            </template>
            <template v-else-if="order.status === 2">
              <button class="btn-primary btn-sm" @click="handleConfirm(order.id)">确认收货</button>
            </template>
            <template v-else-if="order.status === 3">
              <button class="btn-outline btn-sm" @click="openReviewModal(order)">评价</button>
            </template>
          </div>
        </div>
      </div>
    </div>

    <!-- Payment Modal -->
    <div v-if="payModalVisible" class="glass-modal" @click.self="payModalVisible = false">
      <div class="modal-content">
        <h2 class="modal-title">选择支付方式</h2>
        <div v-if="payStep === 1" class="pay-methods">
          <div
            class="pay-method-card"
            :class="{ active: payMethod === 'alipay' }"
            @click="payMethod = 'alipay'"
          >
            <img :src="alipayImg" alt="支付宝" class="pay-icon" />
            <span>支付宝</span>
          </div>
          <div
            class="pay-method-card"
            :class="{ active: payMethod === 'wechat' }"
            @click="payMethod = 'wechat'"
          >
            <img :src="wechatImg" alt="微信" class="pay-icon" />
            <span>微信支付</span>
          </div>
          <button class="btn-gold btn-full" @click="payStep = 2">确认支付方式</button>
        </div>
        <div v-else class="pay-qr">
          <p class="qr-tip">请使用{{ payMethod === 'alipay' ? '支付宝' : '微信' }}扫码支付</p>
          <img
            :src="payMethod === 'alipay' ? alipayImg : wechatImg"
            alt="支付二维码"
            class="qr-image"
          />
          <button class="btn-gold btn-full" @click="handlePay">已支付</button>
        </div>
      </div>
    </div>

    <!-- Review Modal -->
    <div v-if="reviewModalVisible" class="glass-modal" @click.self="reviewModalVisible = false">
      <div class="modal-content">
        <h2 class="modal-title">评价订单</h2>
        <div class="star-rating">
          <span
            v-for="s in 5"
            :key="s"
            class="star"
            :class="{ filled: s <= reviewStars }"
            @click="reviewStars = s"
          >★</span>
        </div>
        <textarea
          v-model="reviewText"
          class="form-textarea"
          placeholder="写下你的评价..."
          rows="3"
          maxlength="500"
        ></textarea>
        <div class="modal-actions">
          <button class="btn-outline" @click="reviewModalVisible = false">取消</button>
          <button class="btn-gold" @click="handleReview">提交评价</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import api from '../../api'
import { useConfirm } from '../../composables/useConfirm'
import alipayImg from '../../assets/alipay.jpg'
import wechatImg from '../../assets/weixin.jpg'

const authStore = useAuthStore()
const router = useRouter()
const confirm = useConfirm()

const orders = ref([])
const loading = ref(false)

// Payment modal
const payModalVisible = ref(false)
const payStep = ref(1)
const payMethod = ref('alipay')
const payingOrder = ref(null)

// Review modal
const reviewModalVisible = ref(false)
const reviewingOrder = ref(null)
const reviewStars = ref(5)
const reviewText = ref('')

// Backend returns numeric status codes: 0=Pending,1=Paid,2=Shipped,3=Completed,4=Reviewed,5=Cancelled
const STATUS_LABELS = ['待付款', '待发货', '待收货', '已完成', '已评价', '已取消']

function statusText(status) {
  const s = Number(status)
  if (!isNaN(s) && s >= 0 && s < STATUS_LABELS.length) return STATUS_LABELS[s]
  return status || '未知'
}

function statusClass(status) {
  const s = Number(status)
  if (s === 0) return 'badge-pending'
  if (s === 1) return 'badge-paid'
  if (s === 2) return 'badge-shipped'
  if (s === 3 || s === 4) return 'badge-completed'
  if (s === 5) return 'badge-cancelled'
  return ''
}

async function fetchOrders() {
  loading.value = true
  try {
    const res = await api.get('/user/orders')
    orders.value = res.data || res || []
  } catch { /* ignore */ } finally {
    loading.value = false
  }
}

function openPayModal(order) {
  payingOrder.value = order
  payStep.value = 1
  payMethod.value = 'alipay'
  payModalVisible.value = true
}

async function handlePay() {
  if (!payingOrder.value) return
  try {
    await api.put(`/user/orders/${payingOrder.value.id}/pay`)
    payModalVisible.value = false
    payingOrder.value = null
    fetchOrders()
  } catch {
    /* ignore */
  }
}

async function handleCancel(orderId) {
  const ok = await confirm('确定要取消该订单吗？')
  if (!ok) return
  try {
    await api.put(`/user/orders/${orderId}/cancel`)
    fetchOrders()
  } catch (e) {
    /* toast removed */ //'取消失败')
  }
}

async function handleConfirm(orderId) {
  const ok = await confirm('确认已收到商品？')
  if (!ok) return
  try {
    await api.put(`/user/orders/${orderId}/confirm`)
    fetchOrders()
  } catch (e) {
    /* toast removed */ //'操作失败')
  }
}

function openReviewModal(order) {
  reviewingOrder.value = order
  reviewStars.value = 5
  reviewText.value = ''
  reviewModalVisible.value = true
}

async function handleReview() {
  if (!reviewingOrder.value) return
  try {
    // Backend expects: rating (1-5), flower_id, content
    // Use first order item's flower_id for review
    const flowerId = reviewingOrder.value.items?.[0]?.flower_id || reviewingOrder.value.flower_id || 0
    await api.post(`/user/orders/${reviewingOrder.value.id}/review`, {
      rating: reviewStars.value,
      flower_id: flowerId,
      content: reviewText.value,
    })
    reviewModalVisible.value = false
    reviewingOrder.value = null
    fetchOrders()
  } catch (e) {
    /* toast removed */ //'评价失败')
  }
}

onMounted(() => {
  if (!authStore.isLoggedIn) {
    router.push('/login')
    return
  }
  fetchOrders()
})
</script>

<style scoped>
.orders-page {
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

.order-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.order-card {
  padding: 20px;
  border-radius: 14px;
  cursor: default;
}
.order-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}
.order-no {
  font-size: 14px;
  color: var(--text);
}

.badge-status {
  padding: 3px 12px;
  border-radius: 12px;
  font-size: 13px;
  font-weight: 500;
}
.badge-pending { background: #fff3cd; color: #856404; }
.badge-paid { background: #cce5ff; color: #004085; }
.badge-shipped { background: #d4edda; color: #155724; }
.badge-completed { background: #e2e3e5; color: #383d41; }
.badge-cancelled { background: #f8d7da; color: #721c24; }

.order-body {
  cursor: pointer;
  margin-bottom: 12px;
}
.order-items-text {
  font-size: 15px;
  color: var(--text-h);
  margin: 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.order-footer {
  display: flex;
  align-items: center;
  gap: 16px;
  padding-top: 12px;
  border-top: 1px solid var(--border);
}
.order-date {
  font-size: 13px;
  color: var(--text);
}
.order-total {
  flex: 1;
  font-size: 14px;
  color: var(--text);
}
.order-total strong {
  font-size: 18px;
  color: var(--color-primary);
}
.order-actions {
  display: flex;
  gap: 8px;
}
.btn-sm {
  padding: 8px 18px;
  font-size: 13px;
  border-radius: 8px;
  cursor: pointer;
}

/* Modal */
.modal-content {
  width: 420px;
  max-width: 90vw;
  text-align: center;
}
.modal-title {
  font-size: 20px;
  font-weight: 600;
  color: var(--text-h);
  margin: 0 0 24px;
}

.pay-methods {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 20px;
}
.pay-method-card {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 14px 16px;
  border: 2px solid var(--border);
  border-radius: 12px;
  cursor: pointer;
  transition: border-color 0.2s;
}
.pay-method-card.active {
  border-color: var(--color-primary);
}
.pay-icon {
  width: 40px;
  height: 40px;
  object-fit: contain;
}
.pay-method-card span {
  font-size: 15px;
  font-weight: 500;
  color: var(--text-h);
}

.pay-qr {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
}
.qr-tip {
  font-size: 15px;
  color: var(--text);
}
.qr-image {
  width: 200px;
  height: 200px;
  object-fit: contain;
}

.btn-full {
  width: 100%;
  padding: 12px;
  font-size: 15px;
  border-radius: 10px;
  cursor: pointer;
}

.star-rating {
  display: flex;
  justify-content: center;
  gap: 8px;
  margin-bottom: 16px;
}
.star {
  font-size: 32px;
  cursor: pointer;
  color: #ddd;
  transition: color 0.2s;
}
.star.filled {
  color: #ffa726;
}

.form-textarea {
  width: 100%;
  padding: 10px 14px;
  border: 1px solid var(--border);
  border-radius: 10px;
  font-size: 15px;
  background: rgba(255, 255, 255, 0.7);
  color: var(--text-h);
  outline: none;
  resize: vertical;
  box-sizing: border-box;
  font-family: inherit;
  margin-bottom: 16px;
}
.form-textarea:focus {
  border-color: var(--color-primary);
}

.modal-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
}
.modal-actions .btn-outline,
.modal-actions .btn-gold {
  padding: 10px 28px;
  font-size: 14px;
  border-radius: 10px;
  cursor: pointer;
}
</style>
