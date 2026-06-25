<template>
  <div class="profile-page page-container">
    <router-link to="/" class="back-link">← 返回首页</router-link>
    <h1 class="page-title">个人中心</h1>

    <div v-if="loading" class="loading-wrap">
      <span class="spinner"></span>
      <p>正在加载...</p>
    </div>
    <template v-else>
      <div class="profile-layout">
        <!-- Left: User Info Card -->
        <div class="profile-card glass-card-strong">
          <div class="profile-avatar">
            <span class="avatar-text">{{ avatarChar }}</span>
          </div>
          <div class="info-grid">
            <div class="info-item">
              <span class="info-label">用户名</span>
              <span class="info-value">{{ profile.username || authStore.username }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">手机号</span>
              <span class="info-value">{{ profile.phone || '' }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">积分</span>
              <span class="info-value highlight">{{ profile.points || 0 }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">会员等级</span>
              <span class="info-value">
                <span class="badge-level" :class="'lvl-' + (profile.member_level ?? 0)">{{ memberLevelLabel(profile.member_level) }}</span>
              </span>
            </div>
            <div class="info-item">
              <span class="info-label">注册时间</span>
              <span class="info-value">{{ profile.created_at || profile.create_time || '' }}</span>
            </div>
          </div>
          <button class="btn-primary edit-btn" @click="openEditModal">编辑资料</button>
        </div>

        <!-- Right: Shortcuts -->
        <div class="shortcut-panel">
          <router-link to="/orders" class="shortcut-card glass-card-strong">
            <span class="shortcut-icon">📦</span>
            <div class="shortcut-info">
              <span class="shortcut-label">我的订单</span>
              <span class="shortcut-desc">查看所有订单及物流信息</span>
            </div>
            <span class="shortcut-arrow">→</span>
          </router-link>
          <router-link to="/addresses" class="shortcut-card glass-card-strong">
            <span class="shortcut-icon">📍</span>
            <div class="shortcut-info">
              <span class="shortcut-label">收货地址</span>
              <span class="shortcut-desc">管理您的配送地址</span>
            </div>
            <span class="shortcut-arrow">→</span>
          </router-link>
          <router-link to="/cart" class="shortcut-card glass-card-strong">
            <span class="shortcut-icon">🛒</span>
            <div class="shortcut-info">
              <span class="shortcut-label">购物车</span>
              <span class="shortcut-desc">查看待结算的鲜花</span>
            </div>
            <span class="shortcut-arrow">→</span>
          </router-link>
        </div>
      </div>

      <!-- Edit Modal -->
      <div v-if="editModalVisible" class="glass-modal" @click.self="editModalVisible = false">
        <div class="modal-content">
          <h2 class="modal-title">编辑资料</h2>
          <form @submit.prevent="handleSave">
            <div class="form-group">
              <label>用户名</label>
              <input v-model="editForm.username" type="text" class="form-input" />
            </div>
            <div class="form-group">
              <label>手机号</label>
              <input v-model="editForm.phone" type="text" class="form-input" />
            </div>
            <div class="modal-actions">
              <button type="button" class="btn-outline" @click="editModalVisible = false">取消</button>
              <button type="submit" class="btn-gold" :disabled="saving">
                <span v-if="saving" class="spinner"></span>
                <span v-else>保存</span>
              </button>
            </div>
          </form>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import api from '../../api'

const LEVEL_LABELS = ['普通会员', '银卡会员', '金卡会员', '钻石会员']

function memberLevelLabel(level) {
  const l = Number(level)
  if (!isNaN(l) && l >= 0 && l < LEVEL_LABELS.length) return LEVEL_LABELS[l]
  return '普通会员'
}

const authStore = useAuthStore()
const router = useRouter()

const profile = ref({})
const loading = ref(false)
const editModalVisible = ref(false)
const saving = ref(false)

const editForm = reactive({
  username: '',
  phone: '',
})

const avatarChar = computed(() => {
  const name = profile.value.username || authStore.username || 'U'
  return name.charAt(0).toUpperCase()
})

async function fetchProfile() {
  loading.value = true
  try {
    const res = await api.get('/user/profile')
    profile.value = res.data || res || {}
  } catch { /* ignore */ } finally {
    loading.value = false
  }
}

function openEditModal() {
  editForm.username = profile.value.username || authStore.username || ''
  editForm.phone = profile.value.phone || ''
  editModalVisible.value = true
}

async function handleSave() {
  saving.value = true
  try {
    await api.put('/user/profile', {
      username: editForm.username,
      phone: editForm.phone,
    })
    profile.value.username = editForm.username
    profile.value.phone = editForm.phone
    authStore.username = editForm.username
    localStorage.setItem('username', editForm.username)
    editModalVisible.value = false
  } catch { /* ignore */ } finally {
    saving.value = false
  }
}

onMounted(() => {
  if (!authStore.isLoggedIn) {
    router.push('/login')
    return
  }
  fetchProfile()
})
</script>

<style scoped>
.profile-page {
  max-width: 900px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.profile-layout {
  display: grid;
  grid-template-columns: 380px 260px;
  gap: 24px;
  align-items: start;
  width: fit-content;
}

.loading-wrap {
  text-align: center;
  padding: 80px 0;
  color: var(--text);
}

.profile-card {
  padding: 32px 28px;
  border-radius: 20px;
  text-align: center;
}

.profile-avatar {
  width: 72px;
  height: 72px;
  border-radius: 50%;
  background: linear-gradient(135deg, var(--color-primary), var(--color-accent));
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto 20px;
  box-shadow: 0 4px 16px rgba(157, 23, 77, 0.3);
}
.avatar-text {
  font-size: 32px;
  color: #fff;
  font-weight: 700;
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 14px;
  text-align: left;
  margin-bottom: 20px;
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 3px;
}
.info-label {
  font-size: 12px;
  color: var(--text);
}
.info-value {
  font-size: 15px;
  color: var(--text-h);
  font-weight: 600;
}
.info-value.highlight {
  color: var(--color-primary);
  font-weight: 700;
}

.badge-level {
  display: inline-block;
  padding: 2px 10px;
  border-radius: 10px;
  font-size: 12px;
  font-weight: 600;
  width: fit-content;
}
.badge-level.lvl-0 { background: #E5E7EB; color: #6B7280; }
.badge-level.lvl-1 { background: #E0E7FF; color: #4338CA; }
.badge-level.lvl-2 { background: #FEF3C7; color: #92400E; }
.badge-level.lvl-3 { background: linear-gradient(135deg, #FCE7F3, #FEF3C7); color: #9D174D; box-shadow: 0 0 6px rgba(219,39,119,0.3); }

.edit-btn {
  padding: 8px 28px;
  font-size: 14px;
  border-radius: 10px;
  cursor: pointer;
}

/* Right panel: shortcut list — same height as profile card */
.shortcut-panel {
  display: grid;
  grid-template-rows: 1fr 1fr 1fr;
  gap: 12px;
  height: 100%;
}
.shortcut-card {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px 18px;
  border-radius: 14px;
  text-decoration: none;
  transition: transform 0.2s;
}
.shortcut-card:hover {
  transform: translateY(-2px);
}
.shortcut-icon {
  font-size: 24px;
  flex-shrink: 0;
}
.shortcut-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.shortcut-label {
  font-size: 14px;
  color: var(--text-h);
  font-weight: 600;
}
.shortcut-desc {
  font-size: 11px;
  color: var(--text);
  opacity: 0.8;
}
.shortcut-arrow {
  font-size: 12px;
  color: var(--color-primary);
  opacity: 0.5;
  flex-shrink: 0;
}

/* Modal */
.modal-content {
  width: 400px;
  max-width: 90vw;
}
.modal-title {
  font-size: 20px;
  font-weight: 600;
  color: var(--text-h);
  margin: 0 0 24px;
  text-align: center;
}
.form-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-bottom: 16px;
}
.form-group label {
  font-size: 14px;
  font-weight: 500;
  color: var(--text-h);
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
.modal-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
  margin-top: 20px;
}
.modal-actions .btn-outline,
.modal-actions .btn-gold {
  padding: 10px 28px;
  font-size: 14px;
  border-radius: 10px;
  cursor: pointer;
}

@media (max-width: 768px) {
  .profile-layout {
    grid-template-columns: 1fr;
  }
  .info-grid {
    grid-template-columns: 1fr;
  }
}
</style>
