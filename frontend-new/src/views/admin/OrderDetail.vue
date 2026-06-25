<template>
  <div class="order-detail">
    <div class="page-header">
      <button class="btn-back" @click="$router.push('/admin/orders')">← 返回订单列表</button>
      <h2 class="page-title">订单详情 #{{ order.order_no || order.orderNo || order.id || '-' }}</h2>
    </div>

    <div v-if="loading" class="loading">加载中...</div>

    <template v-else-if="order.id">
      <!-- Order Info Card -->
      <div class="detail-card glass-card-strong">
        <h3 class="card-title">订单信息</h3>
        <div class="info-grid">
          <div class="info-item">
            <span class="info-label">订单编号</span>
            <span class="info-value">{{ order.order_no || order.orderNo || order.id }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">用户</span>
            <span class="info-value">{{ order.username || order.user_name || '-' }} ({{ order.phone || '-' }})</span>
          </div>
          <div class="info-item">
            <span class="info-label">订单金额</span>
            <span class="info-value">¥{{ order.amount || order.total_amount || 0 }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">状态</span>
            <span class="info-value">
              <span :class="['status-badge', statusClass(order.status)]">{{ statusLabel(order.status) }}</span>
            </span>
          </div>
          <div class="info-item">
            <span class="info-label">送达日期</span>
            <span class="info-value">{{ order.delivery_date || order.deliveryDate || '-' }}</span>
          </div>
          <div class="info-item" v-if="order.address">
            <span class="info-label">收货地址</span>
            <span class="info-value">{{ order.address }}</span>
          </div>
          <div class="info-item" v-if="order.remark || order.note">
            <span class="info-label">备注</span>
            <span class="info-value">{{ order.remark || order.note }}</span>
          </div>
          <div class="info-item" v-if="order.express_company">
            <span class="info-label">快递信息</span>
            <span class="info-value">{{ order.express_company }} {{ order.express_no || order.tracking_no || '' }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">下单时间</span>
            <span class="info-value">{{ formatDate(order.created_at || order.createdAt) }}</span>
          </div>
        </div>
      </div>

      <!-- Order Items -->
      <div class="detail-card glass-card-strong">
        <h3 class="card-title">订单商品</h3>
        <table class="data-table" v-if="items.length > 0">
          <thead>
            <tr>
              <th>商品名称</th>
              <th>单价</th>
              <th>数量</th>
              <th>小计</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in items" :key="item.id">
              <td>{{ item.flower_name || item.name || '-' }}</td>
              <td>¥{{ item.price || 0 }}</td>
              <td>{{ item.quantity || 1 }}</td>
              <td>¥{{ (item.price || 0) * (item.quantity || 1) }}</td>
            </tr>
          </tbody>
        </table>
        <div v-else class="empty-row">暂无商品信息</div>
      </div>
    </template>

    <div v-else class="not-found">
      <p>订单不存在或已删除</p>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import api from '../../api'

const route = useRoute()
const order = ref({})
const items = ref([])
const loading = ref(true)

// Backend returns numeric status: 0=Pending,1=Paid,2=Shipped,3=Completed,4=Reviewed,5=Cancelled
const STATUS_LABELS = ['待支付', '已支付', '已发货', '已完成', '已评价', '已取消']

function statusLabel(status) {
  const s = Number(status)
  if (!isNaN(s) && s >= 0 && s < STATUS_LABELS.length) return STATUS_LABELS[s]
  return status || '未知'
}

function statusClass(status) {
  const s = Number(status)
  if (s === 0) return 'status-pending'
  if (s === 1) return 'status-paid'
  if (s === 2) return 'status-shipped'
  if (s === 3 || s === 4) return 'status-done'
  if (s === 5) return 'status-cancel'
  return ''
}

function formatDate(dateStr) {
  if (!dateStr) return '-'
  const d = new Date(dateStr)
  if (isNaN(d.getTime())) return String(dateStr)
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  const h = String(d.getHours()).padStart(2, '0')
  const min = String(d.getMinutes()).padStart(2, '0')
  return `${y}-${m}-${day} ${h}:${min}`
}

async function fetchOrderDetail() {
  const orderId = route.params.id
  loading.value = true
  try {
    const res = await api.get('/admin/orders')
    const data = res.data || res
    const allOrders = data.list || data || []
    const found = Array.isArray(allOrders)
      ? allOrders.find(o => String(o.id) === String(orderId))
      : null
    if (found) {
      order.value = found
      items.value = found.items || found.order_items || found.products || []
    } else {
      // Try direct fetch
      try {
        const detailRes = await api.get(`/admin/orders/${orderId}`)
        const detail = detailRes.data || detailRes
        order.value = detail
        items.value = detail.items || detail.order_items || detail.products || []
      } catch {
        order.value = {}
        items.value = []
      }
    }
  } catch {
    order.value = {}
    items.value = []
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchOrderDetail()
})
</script>

<style scoped>
.page-header {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}
.btn-back {
  background: none;
  border: 1px solid var(--color-border, var(--border));
  border-radius: var(--radius-sm, 7px);
  padding: 6px 14px;
  font-size: 14px;
  color: var(--color-foreground, var(--text));
  cursor: pointer;
  transition: all 0.2s;
}
.btn-back:hover {
  background: rgba(219, 39, 119, 0.1);
  color: var(--color-primary, #db2777);
}


.loading {
  text-align: center;
  padding: 60px 20px;
  color: var(--color-foreground, var(--text));
  font-size: 16px;
}
.not-found {
  text-align: center;
  padding: 80px 20px;
  color: var(--color-foreground, var(--text));
}
.not-found p {
  font-size: 16px;
}

/* Detail cards */
.detail-card {
  border-radius: var(--radius-md, 12px);
  padding: 24px;
  margin-bottom: 20px;
}
.card-title {
  font-family: var(--font-body);
  font-size: 16px;
  font-weight: 600;
  color: var(--color-foreground, var(--text-h));
  margin: 0 0 16px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--color-border, var(--border));
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 14px;
}
@media (max-width: 600px) {
  .info-grid {
    grid-template-columns: 1fr;
  }
}
.info-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.info-label {
  font-size: 12px;
  color: var(--color-foreground, var(--text));
  font-weight: 500;
  opacity: 0.75;
}
.info-value {
  font-size: 15px;
  color: var(--color-foreground, var(--text-h));
  font-weight: 500;
}

.status-badge {
  display: inline-block;
  padding: 3px 12px;
  border-radius: 10px;
  font-size: 13px;
  font-weight: 600;
}
.status-pending { background: #fef3c7; color: #92400e; }
.status-paid { background: #dbeafe; color: #1e40af; }
.status-shipped { background: #e0e7ff; color: #3730a3; }
.status-done { background: #d1fae5; color: #065f46; }
.status-cancel { background: #fee2e2; color: #991b1b; }

.data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
}
.data-table th {
  text-align: left;
  padding: 10px 12px;
  background: var(--color-primary);
  color: #fff;
  font-weight: 600;
}
.data-table td {
  padding: 10px 12px;
  border-top: 1px solid var(--color-border, var(--border));
  color: var(--color-foreground, var(--text));
}
.empty-row {
  text-align: center;
  padding: 30px 0;
  color: var(--color-foreground, var(--text));
  font-size: 14px;
}
</style>
