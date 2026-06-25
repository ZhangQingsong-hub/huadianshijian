<template>
  <div class="order-manage">
    <h2 class="admin-page-title">订单管理</h2>

    <div class="admin-table-wrap">
      <table class="admin-table">
        <thead>
          <tr>
            <th>订单编号</th>
            <th>用户</th>
            <th>金额</th>
            <th>送达日期</th>
            <th>状态</th>
            <th>快递信息</th>
            <th>下单时间</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="order in orders" :key="order.id">
            <td>
              <router-link :to="`/admin/orders/${order.id}`" class="order-link">
                {{ order.order_no || order.orderNo || order.id }}
              </router-link>
            </td>
            <td>{{ order.username || order.user_name || '-' }} / {{ order.phone || '-' }}</td>
            <td>¥{{ order.amount || order.total_amount || 0 }}</td>
            <td>{{ order.delivery_date || order.deliveryDate || '-' }}</td>
            <td>
              <span :class="['status-badge', statusClass(order.status)]">
                {{ statusLabel(order.status) }}
              </span>
            </td>
            <td class="express-cell">
              <template v-if="order.express_company">
                {{ order.express_company }} {{ order.express_no || order.tracking_no || '' }}
              </template>
              <span v-else class="no-express">-</span>
            </td>
            <td>{{ formatDate(order.created_at || order.createdAt) }}</td>
            <td class="actions-cell">
              <button
                v-if="order.status === 1 || order.status === 'paid'"
                class="btn-sm btn-ship"
                @click="openShipModal(order)"
              >
                发货
              </button>
              <button
                v-if="order.status === 0 || order.status === 1 || order.status === 'pending' || order.status === 'paid'"
                class="btn-sm btn-danger"
                @click="handleCancel(order)"
              >
                取消
              </button>
              <span v-if="!canOperate(order.status)" class="no-action">-</span>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-if="orders.length === 0" class="empty-row">暂无订单数据</div>
    </div>

    <!-- Ship Modal -->
    <div v-if="shipModalVisible" class="glass-modal" @click.self="shipModalVisible = false">
      <div class="modal-content">
        <h3 class="modal-title">发货</h3>
        <form @submit.prevent="handleShip" class="modal-form">
          <div class="form-group">
            <label>快递公司</label>
            <input v-model="shipForm.express_company" type="text" required placeholder="如: 顺丰速运" />
          </div>
          <div class="form-group">
            <label>快递单号</label>
            <input v-model="shipForm.express_no" type="text" required />
          </div>
          <div class="modal-actions">
            <button type="button" class="btn btn-cancel" @click="shipModalVisible = false">取消</button>
            <button type="submit" class="btn btn-primary">确认发货</button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import api from '../../api'
import { useConfirm } from '../../composables/useConfirm'

const orders = ref([])
const shipModalVisible = ref(false)
const shippingOrderId = ref(null)
const shipForm = ref({ express_company: '', express_no: '' })
const confirm = useConfirm()

const STATUS_LABELS = ['待支付', '已支付', '已发货', '已完成', '已评价', '已取消']

function statusLabel(status) {
  if (typeof status === 'number' && status >= 0 && status < STATUS_LABELS.length) {
    return STATUS_LABELS[status]
  }
  const map = { pending: '待支付', paid: '已支付', shipped: '已发货', completed: '已完成', reviewed: '已评价', cancelled: '已取消' }
  return map[status] || status || '未知'
}

function statusClass(status) {
  const s = Number(status)
  if (!isNaN(s)) {
    if (s === 0) return 'status-pending'
    if (s === 1) return 'status-paid'
    if (s === 2) return 'status-shipped'
    if (s === 3 || s === 4) return 'status-done'
    if (s === 5) return 'status-cancel'
  }
  const str = String(status)
  if (str === 'pending' || str === '待支付') return 'status-pending'
  if (str === 'paid' || str === '已支付') return 'status-paid'
  if (str === 'shipped' || str === '已发货') return 'status-shipped'
  if (str === 'completed' || str === '已完成') return 'status-done'
  if (str === 'cancelled' || str === '已取消') return 'status-cancel'
  return ''
}

function canOperate(status) {
  const s = Number(status)
  if (!isNaN(s)) return s === 0 || s === 1
  const str = String(status)
  return str === 'pending' || str === '待支付' || str === 'paid' || str === '已支付'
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

async function fetchOrders() {
  try {
    const res = await api.get('/admin/orders')
    const data = res.data || res
    orders.value = data.list || data || []
    if (!Array.isArray(orders.value)) orders.value = []
  } catch { orders.value = [] }
}

function openShipModal(order) {
  shippingOrderId.value = order.id
  shipForm.value = { express_company: '', express_no: '' }
  shipModalVisible.value = true
}

async function handleShip() {
  try {
    await api.put(`/admin/orders/${shippingOrderId.value}/ship`, {
      express_company: shipForm.value.express_company,
      express_no: shipForm.value.express_no
    })
    shipModalVisible.value = false
    fetchOrders()
  } catch (err) {
    //('发货失败: ' + (err.response?.data?.message || err.message))
  }
}

async function handleCancel(order) {
  const ok = await confirm('确定取消该订单吗？')
  if (!ok) return
  try {
    await api.put(`/admin/orders/${order.id}/cancel`)
    fetchOrders()
  } catch (err) {
    //('取消失败: ' + (err.response?.data?.message || err.message))
  }
}

onMounted(() => {
  fetchOrders()
})
</script>

<style scoped>
.order-link {
  color: var(--color-primary);
  text-decoration: none;
  font-weight: 500;
}
.order-link:hover { text-decoration: underline; }

.status-badge {
  display: inline-block;
  padding: 3px 10px;
  border-radius: 10px;
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
}
.status-pending { background: #fef3c7; color: #92400e; }
.status-paid { background: #dbeafe; color: #1e40af; }
.status-shipped { background: #e0e7ff; color: #3730a3; }
.status-done { background: #d1fae5; color: #065f46; }
.status-cancel { background: #fee2e2; color: #991b1b; }

.express-cell {
  max-width: 180px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 13px;
}
.no-express { color: var(--color-foreground, var(--text)); }

.actions-cell { display: flex; gap: 6px; white-space: nowrap; }
.no-action { color: var(--color-foreground, var(--text)); font-size: 13px; }

.btn {
  padding: 8px 20px;
  border-radius: var(--radius-sm, 7px);
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  border: none;
  transition: all 0.2s;
}
.btn-primary {
  background: linear-gradient(135deg, var(--color-primary-light, #F472B6), var(--color-primary, #DB2777));
  color: #fff;
}
.btn-primary:hover { filter: brightness(1.08); transform: translateY(-1px); }
.btn-cancel {
  background: transparent;
  color: var(--color-foreground, var(--text));
  border: 1.5px solid var(--color-primary);
}
.btn-cancel:hover { background: var(--color-primary); color: #fff; }

.btn-sm {
  font-size: 12px;
  padding: 4px 10px;
  border-radius: 5px;
  border: 1px solid var(--color-border, var(--border));
  background: var(--color-white, var(--bg));
  color: var(--color-foreground, var(--text));
  cursor: pointer;
  transition: all 0.2s;
}
.btn-ship:hover { background: #d1fae5; border-color: #6ee7b7; color: #065f46; }
.btn-danger:hover { background: #fee2e2; border-color: #fca5a5; color: #dc2626; }


.modal-title {
  font-size: 18px;
  font-weight: 600;
  margin: 0 0 20px;
  color: var(--color-foreground, var(--text-h));
  font-family: var(--font-body);
}
.modal-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.modal-form .form-group label {
  font-size: 13px;
  font-weight: 500;
  color: var(--color-foreground, var(--text));
  margin-bottom: 4px;
}
.modal-form input {
  width: 100%;
  padding: 8px 12px;
  font-size: 14px;
  color: var(--color-foreground, var(--text-h));
  background: var(--glass-bg);
  backdrop-filter: blur(8px);
  -webkit-backdrop-filter: blur(8px);
  border: 1px solid var(--color-border, var(--border));
  border-radius: var(--radius-sm, 8px);
  outline: none;
  transition: border-color 0.2s, box-shadow 0.2s;
}
.modal-form input:focus {
  border-color: var(--color-primary);
  box-shadow: 0 0 0 3px rgba(219, 39, 119, 0.15);
}
.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 8px;
}
</style>
