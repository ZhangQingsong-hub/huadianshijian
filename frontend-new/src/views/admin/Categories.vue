<template>
  <div class="category-manage">
    <div class="admin-page-header">
      <h2 class="admin-page-title">分类管理</h2>
      <button class="btn btn-primary" @click="openAddModal">+ 新增分类</button>
    </div>

    <div class="admin-table-wrap">
      <table class="admin-table">
        <thead>
          <tr>
            <th>ID</th>
            <th>名称</th>
            <th>描述</th>
            <th>排序</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in categories" :key="item.id">
            <td>{{ item.id }}</td>
            <td>{{ item.name }}</td>
            <td>{{ item.description || '-' }}</td>
            <td>{{ item.sort_order ?? 0 }}</td>
            <td class="actions-cell">
              <button class="btn-sm btn-edit" @click="openEditModal(item)">编辑</button>
              <button class="btn-sm btn-danger" @click="handleDelete(item.id)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-if="categories.length === 0" class="empty-row">暂无分类数据</div>
    </div>

    <!-- Modal -->
    <div v-if="modalVisible" class="glass-modal" @click.self="modalVisible = false">
      <div class="modal-content">
        <h3 class="modal-title">{{ isEditing ? '编辑分类' : '新增分类' }}</h3>
        <form @submit.prevent="handleSubmit" class="modal-form">
          <div class="form-group">
            <label>名称</label>
            <input v-model="form.name" type="text" required />
          </div>
          <div class="form-group">
            <label>描述</label>
            <textarea v-model="form.description" rows="2"></textarea>
          </div>
          <div class="form-group">
            <label>排序</label>
            <input v-model.number="form.sort_order" type="number" />
          </div>
          <div class="modal-actions">
            <button type="button" class="btn btn-cancel" @click="modalVisible = false">取消</button>
            <button type="submit" class="btn btn-primary">{{ isEditing ? '保存' : '新增' }}</button>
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

const categories = ref([])
const modalVisible = ref(false)
const isEditing = ref(false)
const editingId = ref(null)
const confirm = useConfirm()

const initForm = () => ({ name: '', description: '', sort_order: 0 })
const form = ref(initForm())

async function fetchCategories() {
  try {
    const res = await api.get('/admin/categories')
    const data = res.data || res
    categories.value = data.list || data || []
    if (!Array.isArray(categories.value)) categories.value = []
  } catch { categories.value = [] }
}

function openAddModal() {
  isEditing.value = false
  editingId.value = null
  form.value = initForm()
  modalVisible.value = true
}

function openEditModal(item) {
  isEditing.value = true
  editingId.value = item.id
  form.value = {
    name: item.name || '',
    description: item.description || '',
    sort_order: item.sort_order ?? 0
  }
  modalVisible.value = true
}

async function handleSubmit() {
  const payload = {
    name: form.value.name,
    description: form.value.description,
    sort_order: Number(form.value.sort_order)
  }
  try {
    if (isEditing.value) {
      await api.put(`/admin/categories/${editingId.value}`, payload)
    } else {
      await api.post('/admin/categories', payload)
    }
    modalVisible.value = false
    fetchCategories()
  } catch (err) {
    /* ignore */
  }
}

async function handleDelete(id) {
  const ok = await confirm('确定删除该分类吗？')
  if (!ok) return
  try {
    await api.delete(`/admin/categories/${id}`)
    fetchCategories()
  } catch (err) {
    /* ignore */
  }
}

onMounted(() => {
  fetchCategories()
})
</script>

<style scoped>
.actions-cell {
  display: flex;
  gap: 6px;
}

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
.btn-edit:hover { background: rgba(219,39,119,0.1); border-color: var(--color-primary-light); }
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
.modal-form input,
.modal-form textarea {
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
.modal-form input:focus,
.modal-form textarea:focus {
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
