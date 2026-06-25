<template>
  <div class="order-detail-page page-container">
    <router-link to="/orders" class="back-link">← 返回订单列表</router-link>

    <div v-if="loading" class="loading-wrap">
      <span class="spinner"></span>
      <p>正在加载...</p>
    </div>
    <div v-else-if="!order" class="empty-state">
      <p>订单不存在</p>
    </div>
    <template v-else>
      <!-- Order Info Card -->
      <div class="detail-card glass-card-strong">
        <h1 class="page-title">订单详情</h1>
        <div class="info-grid">
          <div class="info-item">
            <span class="info-label">订单编号</span>
            <span class="info-value">{{ order.order_no || order.id }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">订单状态</span>
            <span class="badge-status" :class="statusClass(order.status)">
              {{ statusText(order.status) }}
            </span>
          </div>
          <div class="info-item">
            <span class="info-label">下单时间</span>
            <span class="info-value">{{ order.created_at || order.create_time || '' }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">送达日期</span>
            <span class="info-value">{{ order.delivery_date || '' }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">祝福寄语</span>
            <span class="info-value">{{ order.greeting_msg || '无' }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">订单总额</span>
            <span class="info-value price">&yen;{{ order.total_amount || order.total || 0 }}</span>
          </div>
        </div>
      </div>

      <!-- Items List -->
      <div class="items-card glass-card">
        <h2 class="section-title">商品列表</h2>
        <div class="items-list">
          <div v-for="item in (order.items || [])" :key="item.id" class="item-row">
            <img
              :src="item.flower_image || item.main_image || item.image_url || item.image || '/placeholder.svg'"
              :alt="item.name"
              class="item-img"
            />
            <div class="item-info">
              <span class="item-name">{{ item.flower_name || item.name }}</span>
              <span class="item-qty">x{{ item.quantity }}</span>
            </div>
            <span class="item-price">&yen;{{ (item.price * item.quantity).toFixed(2) }}</span>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import api from '../../api'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const order = ref(null)
const loading = ref(false)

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

async function fetchOrder() {
  loading.value = true
  try {
    const id = route.params.id
    const res = await api.get(`/user/orders/${id}`)
    order.value = res.data || res
  } catch {
    order.value = null
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  if (!authStore.isLoggedIn) {
    router.push('/login')
    return
  }
  fetchOrder()
})
</script>

<style scoped>
.order-detail-page {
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

.detail-card {
  padding: 32px;
  border-radius: 16px;
  margin-bottom: 20px;
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 20px;
  margin-top: 8px;
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.info-label {
  font-size: 13px;
  color: var(--text);
}
.info-value {
  font-size: 16px;
  color: var(--text-h);
  font-weight: 500;
}
.info-value.price {
  font-size: 22px;
  font-weight: 700;
  color: var(--color-primary);
}

.badge-status {
  display: inline-block;
  padding: 3px 14px;
  border-radius: 12px;
  font-size: 13px;
  font-weight: 500;
  width: fit-content;
}
.badge-pending { background: #fff3cd; color: #856404; }
.badge-paid { background: #cce5ff; color: #004085; }
.badge-shipped { background: #d4edda; color: #155724; }
.badge-completed { background: #e2e3e5; color: #383d41; }
.badge-cancelled { background: #f8d7da; color: #721c24; }

.items-card {
  padding: 24px;
  border-radius: 16px;
}
.section-title {
  font-size: 18px;
  font-weight: 600;
  color: var(--text-h);
  margin: 0 0 16px;
}

.items-list {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.item-row {
  display: flex;
  align-items: center;
  gap: 14px;
}
.item-img {
  width: 64px;
  height: 64px;
  border-radius: 10px;
  object-fit: cover;
}
.item-info {
  flex: 1;
  min-width: 0;
}
.item-name {
  display: block;
  font-size: 15px;
  color: var(--text-h);
  font-weight: 500;
}
.item-qty {
  font-size: 13px;
  color: var(--text);
}
.item-price {
  font-size: 16px;
  font-weight: 600;
  color: var(--color-primary);
}

@media (max-width: 768px) {
  .info-grid {
    grid-template-columns: 1fr;
  }
}
</style>
