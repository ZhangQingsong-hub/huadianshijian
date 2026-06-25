<template>
  <div class="addresses-page page-container">
    <router-link to="/profile" class="back-link">← 返回个人中心</router-link>
    <div class="page-header">
      <h1 class="page-title">收货地址</h1>
      <button class="btn-gold" @click="openAddModal">新增地址</button>
    </div>

    <div v-if="loading" class="loading-wrap">
      <span class="spinner"></span>
      <p>正在加载...</p>
    </div>
    <div v-else-if="!addresses.length" class="empty-state">
      <p>暂无收货地址</p>
    </div>
    <div v-else class="address-list">
      <div v-for="addr in addresses" :key="addr.id" class="address-card glass-card">
        <div class="address-top">
          <div class="address-info">
            <span class="address-name">{{ addr.name }}</span>
            <span class="address-phone">{{ addr.phone }}</span>
            <span v-if="addr.is_default" class="badge-default">默认</span>
          </div>
        </div>
        <p class="address-detail">
          {{ addr.province }} {{ addr.city }} {{ addr.district }} {{ addr.detail }}
        </p>
        <div class="address-actions">
          <button class="btn-outline btn-sm" @click="openEditModal(addr)">编辑</button>
          <button v-if="!addr.is_default" class="btn-outline btn-sm" @click="handleSetDefault(addr.id)">设为默认</button>
          <button class="btn-outline btn-sm btn-danger" @click="handleDelete(addr.id)">删除</button>
        </div>
      </div>
    </div>

    <!-- Add/Edit Modal -->
    <div v-if="modalVisible" class="glass-modal" @click.self="modalVisible = false">
      <div class="modal-content">
        <h2 class="modal-title">{{ isEditing ? '编辑地址' : '新增地址' }}</h2>
        <form @submit.prevent="handleSubmit">
          <div class="form-row">
            <div class="form-group flex-1">
              <label>收货人</label>
              <input v-model="form.name" type="text" class="form-input" placeholder="姓名" />
            </div>
            <div class="form-group flex-1">
              <label>手机号</label>
              <input v-model="form.phone" type="text" class="form-input" placeholder="手机号" />
            </div>
          </div>
          <div class="form-row">
            <div class="form-group flex-1">
              <label>省份</label>
              <input v-model="form.province" type="text" class="form-input" placeholder="省份" />
            </div>
            <div class="form-group flex-1">
              <label>城市</label>
              <input v-model="form.city" type="text" class="form-input" placeholder="城市" />
            </div>
            <div class="form-group flex-1">
              <label>区/县</label>
              <input v-model="form.district" type="text" class="form-input" placeholder="区/县" />
            </div>
          </div>
          <div class="form-group">
            <label>详细地址</label>
            <input v-model="form.detail" type="text" class="form-input" placeholder="街道、门牌号等" />
          </div>
          <div class="form-group checkbox-group">
            <label class="checkbox-label">
              <input v-model="form.is_default" type="checkbox" />
              <span>设为默认地址</span>
            </label>
          </div>
          <div class="modal-actions">
            <button type="button" class="btn-outline" @click="modalVisible = false">取消</button>
            <button type="submit" class="btn-gold" :disabled="saving">
              <span v-if="saving" class="spinner"></span>
              <span v-else>保存</span>
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import api from '../../api'
import { useConfirm } from '../../composables/useConfirm'

const authStore = useAuthStore()
const router = useRouter()
const confirm = useConfirm()

const addresses = ref([])
const loading = ref(false)
const modalVisible = ref(false)
const isEditing = ref(false)
const editingId = ref(null)
const saving = ref(false)

const form = reactive({
  name: '',
  phone: '',
  province: '',
  city: '',
  district: '',
  detail: '',
  is_default: false,
})

function resetForm() {
  form.name = ''
  form.phone = ''
  form.province = ''
  form.city = ''
  form.district = ''
  form.detail = ''
  form.is_default = false
}

function openAddModal() {
  isEditing.value = false
  editingId.value = null
  resetForm()
  modalVisible.value = true
}

function openEditModal(addr) {
  isEditing.value = true
  editingId.value = addr.id
  form.name = addr.name
  form.phone = addr.phone
  form.province = addr.province
  form.city = addr.city
  form.district = addr.district
  form.detail = addr.detail
  form.is_default = !!addr.is_default
  modalVisible.value = true
}

async function fetchAddresses() {
  loading.value = true
  try {
    const res = await api.get('/user/addresses')
    addresses.value = res.data || res || []
  } catch { /* ignore */ } finally {
    loading.value = false
  }
}

async function handleSubmit() {
  if (!form.name.trim() || !form.phone.trim() || !form.province.trim() || !form.city.trim() || !form.detail.trim()) {
    return
  }
  saving.value = true
  try {
    if (isEditing.value) {
      await api.put(`/user/addresses/${editingId.value}`, { ...form })
    } else {
      await api.post('/user/addresses', { ...form })
    }
    modalVisible.value = false
    fetchAddresses()
  } catch (e) {
    /* ignore */
  } finally {
    saving.value = false
  }
}

async function handleSetDefault(id) {
  try {
    await api.put(`/user/addresses/${id}/default`)
    fetchAddresses()
  } catch (e) {
    /* ignore */
  }
}

async function handleDelete(id) {
  const ok = await confirm('确定要删除该地址吗？')
  if (!ok) return
  try {
    await api.delete(`/user/addresses/${id}`)
    fetchAddresses()
  } catch (e) {
    /* ignore */
  }
}

onMounted(() => {
  if (!authStore.isLoggedIn) {
    router.push('/login')
    return
  }
  fetchAddresses()
})
</script>

<style scoped>
.addresses-page {
  max-width: 800px;
  margin: 0 auto;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 24px;
}
.page-header .page-title {
  margin: 0;
}
.page-header .btn-gold {
  padding: 10px 24px;
  font-size: 14px;
  border-radius: 10px;
  cursor: pointer;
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

.address-list {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.address-card {
  padding: 20px;
  border-radius: 14px;
}
.address-top {
  margin-bottom: 8px;
}
.address-info {
  display: flex;
  align-items: center;
  gap: 12px;
}
.address-name {
  font-size: 16px;
  font-weight: 600;
  color: var(--text-h);
}
.address-phone {
  font-size: 14px;
  color: var(--text);
}
.badge-default {
  display: inline-block;
  padding: 2px 10px;
  border-radius: 4px;
  background: rgba(214, 51, 108, 0.1);
  color: var(--color-primary);
  font-size: 12px;
  font-weight: 500;
}
.address-detail {
  font-size: 14px;
  color: var(--text);
  margin: 6px 0 12px;
  line-height: 1.5;
}
.address-actions {
  display: flex;
  gap: 8px;
}
.btn-sm {
  padding: 6px 16px;
  font-size: 13px;
  border-radius: 8px;
  cursor: pointer;
}
.btn-danger {
  color: var(--color-danger);
  border-color: rgba(224, 49, 49, 0.3);
}
.btn-danger:hover {
  background: rgba(224, 49, 49, 0.06);
}

/* Modal */
.modal-content {
  width: 520px;
  max-width: 90vw;
}
.modal-title {
  font-size: 20px;
  font-weight: 600;
  color: var(--text-h);
  margin: 0 0 24px;
  text-align: center;
}
.form-row {
  display: flex;
  gap: 12px;
  margin-bottom: 14px;
}
.form-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-bottom: 14px;
}
.form-group label {
  font-size: 14px;
  font-weight: 500;
  color: var(--text-h);
}
.flex-1 {
  flex: 1;
}
.form-input {
  padding: 10px 14px;
  border: 1px solid var(--border);
  border-radius: 10px;
  font-size: 15px;
  background: rgba(255, 255, 255, 0.7);
  color: var(--text-h);
  outline: none;
}
.form-input:focus {
  border-color: var(--color-primary);
}
.checkbox-group {
  flex-direction: row;
}
.checkbox-label {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  font-size: 14px;
  color: var(--text-h);
}
.checkbox-label input {
  width: 16px;
  height: 16px;
  cursor: pointer;
}
.modal-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
  margin-top: 8px;
}
.modal-actions .btn-outline,
.modal-actions .btn-gold {
  padding: 10px 28px;
  font-size: 14px;
  border-radius: 10px;
  cursor: pointer;
}
</style>
