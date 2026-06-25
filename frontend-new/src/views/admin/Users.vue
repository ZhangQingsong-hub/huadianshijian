<template>
  <div class="user-manage">
    <div class="admin-page-header">
      <h2 class="admin-page-title">用户管理</h2>
    </div>

    <div class="admin-table-wrap">
      <table class="admin-table">
        <thead>
          <tr>
            <th>ID</th>
            <th>用户名</th>
            <th>手机号</th>
            <th>积分</th>
            <th>会员等级</th>
            <th>注册时间</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="user in users" :key="user.id">
            <td>{{ user.id }}</td>
            <td>{{ user.username || '-' }}</td>
            <td>{{ user.phone || '-' }}</td>
            <td>{{ user.points || 0 }}</td>
            <td>
              <span class="level-badge" :class="'lvl-' + (user.member_level || 0)">
                {{ levelLabel(user.member_level) }}
              </span>
            </td>
            <td>{{ formatDate(user.created_at) }}</td>
            <td class="actions-cell">
              <button class="btn-sm btn-edit" @click="openEdit(user)">编辑</button>
              <button class="btn-sm btn-gift" @click="openGift(user)">赠送积分</button>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-if="!users.length" class="empty-row">暂无用户数据</div>
    </div>

    <!-- Edit Modal -->
    <div v-if="editVisible" class="glass-modal" @click.self="editVisible = false">
      <div class="modal-content">
        <h3 class="modal-title">编辑用户</h3>
        <form @submit.prevent="saveEdit" class="modal-form">
          <div class="form-group">
            <label>用户名</label>
            <input v-model="editForm.username" type="text" required />
          </div>
          <div class="form-group">
            <label>手机号</label>
            <input v-model="editForm.phone" type="text" required />
          </div>
          <div class="form-group">
            <label>会员等级</label>
            <GlassSelect
              :model-value="editForm.member_level"
              :options="memberLevelOptions"
              placeholder="选择等级"
              @update:model-value="editForm.member_level = $event"
            />
          </div>
          <div class="modal-actions">
            <button type="button" class="btn btn-cancel" @click="editVisible = false">取消</button>
            <button type="submit" class="btn btn-primary" :disabled="saving">
              {{ saving ? '保存中...' : '保存' }}
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- Gift Points Modal -->
    <div v-if="giftVisible" class="glass-modal" @click.self="giftVisible = false">
      <div class="modal-content">
        <h3 class="modal-title">赠送积分</h3>
        <p class="modal-desc">用户：{{ giftTarget?.username }} | 当前积分：{{ giftTarget?.points || 0 }}</p>
        <form @submit.prevent="saveGift" class="modal-form">
          <div class="form-group">
            <label>积分数量（正数赠送，负数扣减）</label>
            <input v-model.number="giftPoints" type="number" required placeholder="例如：500 或 -100" />
            <span class="form-hint">100积分 = 1元抵扣</span>
          </div>
          <div class="modal-actions">
            <button type="button" class="btn btn-cancel" @click="giftVisible = false">取消</button>
            <button type="submit" class="btn btn-accent" :disabled="saving">
              {{ saving ? '处理中...' : '确认赠送' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import api from '../../api'
import GlassSelect from '../../components/GlassSelect.vue'

const users = ref([])
const saving = ref(false)

const editVisible = ref(false)
const editForm = ref({})
const editId = ref(null)

const giftVisible = ref(false)
const giftTarget = ref(null)
const giftPoints = ref(0)

const LEVEL_MAP = ['普通会员', '银卡会员', '金卡会员', '钻石会员']

const memberLevelOptions = LEVEL_MAP.map((label, value) => ({ label, value }))

function levelLabel(level) {
  if (level === null || level === undefined) return '普通会员'
  return LEVEL_MAP[Number(level)] || '普通会员'
}

function formatDate(str) {
  if (!str) return '-'
  try {
    const d = new Date(str)
    if (isNaN(d.getTime())) return str.slice(0, 10)
    return d.toISOString().slice(0, 10)
  } catch { return str }
}

async function fetchUsers() {
  try {
    const res = await api.get('/admin/users')
    users.value = res.data || res || []
    if (!Array.isArray(users.value)) users.value = []
  } catch { users.value = [] }
}

function openEdit(user) {
  editId.value = user.id
  editForm.value = {
    username: user.username || '',
    phone: user.phone || '',
    member_level: user.member_level || 0,
  }
  editVisible.value = true
}

async function saveEdit() {
  saving.value = true
  try {
    await api.put(`/admin/users/${editId.value}`, {
      username: editForm.value.username,
      phone: editForm.value.phone,
      member_level: editForm.value.member_level,
    })
    editVisible.value = false
    fetchUsers()
  } catch (err) {
    //('保存失败: ' + (err.response?.data?.message || err.message))
  } finally {
    saving.value = false
  }
}

function openGift(user) {
  giftTarget.value = user
  giftPoints.value = 0
  giftVisible.value = true
}

async function saveGift() {
  if (!giftPoints.value) return
  saving.value = true
  try {
    await api.put(`/admin/users/${giftTarget.value.id}`, {
      add_points: giftPoints.value,
    })
    giftVisible.value = false
    fetchUsers()
  } catch (err) {
    //('操作失败: ' + (err.response?.data?.message || err.message))
  } finally {
    saving.value = false
  }
}

onMounted(fetchUsers)
</script>

<style scoped>
.empty-row {
  text-align: center;
  padding: 48px;
  color: var(--text);
  font-size: 15px;
}

.level-badge {
  display: inline-block;
  padding: 3px 10px;
  border-radius: 10px;
  font-size: 12px;
  font-weight: 600;
}
.lvl-0 { background: #E5E7EB; color: #6B7280; }
.lvl-1 { background: #E0E7FF; color: #4338CA; }
.lvl-2 { background: #FEF3C7; color: #92400E; }
.lvl-3 { background: linear-gradient(135deg, #FCE7F3, #FEF3C7); color: #9D174D; }

.actions-cell { display: flex; gap: 6px; flex-wrap: wrap; }

.btn-sm {
  font-size: 12px;
  padding: 5px 12px;
  border-radius: 6px;
  border: 1px solid var(--color-border);
  background: var(--color-white);
  color: var(--color-foreground);
  cursor: pointer;
  transition: all var(--transition-fast);
  white-space: nowrap;
}
.btn-edit:hover { background: rgba(236,72,153,0.08); border-color: var(--color-primary); }
.btn-gift:hover { background: rgba(139,92,246,0.08); border-color: var(--color-accent); }

.btn {
  padding: 10px 22px;
  border-radius: var(--radius-sm);
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  border: none;
  transition: all var(--transition-fast);
}
.btn-primary {
  background: linear-gradient(135deg, var(--color-primary-light), var(--color-primary));
  color: #fff;
}
.btn-accent {
  background: linear-gradient(135deg, var(--color-accent-light), var(--color-accent));
  color: #fff;
}
.btn-cancel {
  background: transparent;
  color: var(--text);
  border: 1.5px solid var(--color-border);
}
.btn:disabled { opacity: 0.6; cursor: not-allowed; transform: none; }


.modal-title { font-size: 18px; font-weight: 600; margin: 0 0 4px; color: var(--color-foreground); }
.modal-desc { font-size: 14px; color: var(--text); margin-bottom: 16px; }
.modal-form { display: flex; flex-direction: column; gap: 14px; }
.form-group label { display: block; font-size: 13px; font-weight: 500; color: var(--text); margin-bottom: 4px; }
.form-group input,
.form-group input:focus,
.form-group select:focus {
  border-color: var(--color-primary);
  box-shadow: 0 0 0 3px rgba(236, 72, 153, 0.1);
}
.form-hint { display: block; font-size: 12px; color: var(--text); margin-top: 4px; }
.modal-actions { display: flex; justify-content: flex-end; gap: 10px; margin-top: 8px; }
</style>
