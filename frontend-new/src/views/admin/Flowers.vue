<template>
  <div class="flower-manage">
    <div class="admin-page-header">
      <h2 class="admin-page-title">花卉管理</h2>
      <button class="btn btn-primary" @click="openAddModal">+ 新增花卉</button>
    </div>

    <!-- Table -->
    <div class="admin-table-wrap">
      <table class="admin-table">
        <thead>
          <tr>
            <th>ID</th>
            <th>名称</th>
            <th>分类</th>
            <th>价格</th>
            <th>库存</th>
            <th>销量</th>
            <th>状态</th>
            <th>推荐</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in flowers" :key="item.id">
            <td>{{ item.id }}</td>
            <td>{{ item.name }}</td>
            <td>{{ categoryMap[item.category_id] || item.category_name || '-' }}</td>
            <td>¥{{ item.price }}</td>
            <td>
              <span :class="{ 'stock-low': item.stock < 10 }">{{ item.stock }}</span>
            </td>
            <td>{{ item.sales || 0 }}</td>
            <td>
              <span :class="['status-badge', item.status === 1 ? 'status-on' : 'status-off']">
                {{ item.status === 1 ? '上架' : '下架' }}
              </span>
            </td>
            <td>
              <span :class="item.is_recommended ? 'tag-rec' : 'tag-no'">
                {{ item.is_recommended ? '是' : '否' }}
              </span>
            </td>
            <td class="actions-cell">
              <button class="btn-sm btn-edit" @click="openEditModal(item)">编辑</button>
              <button class="btn-sm" :class="item.status === 1 ? 'btn-warn' : 'btn-success'" @click="toggleStatus(item)">
                {{ item.status === 1 ? '下架' : '上架' }}
              </button>
              <button class="btn-sm btn-danger" @click="handleDelete(item.id)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-if="flowers.length === 0" class="empty-row">暂无花卉数据</div>
    </div>

    <!-- Modal -->
    <div v-if="modalVisible" class="glass-modal" @click.self="modalVisible = false">
      <div class="modal-content">
        <h3 class="modal-title">{{ isEditing ? '编辑花卉' : '新增花卉' }}</h3>
        <form @submit.prevent="handleSubmit" class="modal-form">
          <div class="form-group">
            <label>名称</label>
            <input v-model="form.name" type="text" required />
          </div>
          <div class="form-group">
            <label>分类</label>
            <GlassSelect
              :model-value="form.category_id"
              :options="categoryOptions"
              placeholder="请选择分类"
              @update:model-value="form.category_id = $event"
            />
          </div>
          <div class="form-row">
            <div class="form-group">
              <label>价格</label>
              <input v-model.number="form.price" type="number" step="0.01" required />
            </div>
            <div class="form-group">
              <label>库存</label>
              <input v-model.number="form.stock" type="number" required />
            </div>
          </div>
          <div class="form-group">
            <label>主图</label>
            <div class="upload-area" v-if="!form.main_image && !uploading">
              <input
                type="file"
                accept="image/*"
                class="file-input"
                @change="handleFileUpload"
                ref="fileInputRef"
              />
              <div class="upload-placeholder">
                <span class="upload-icon"><AppIcon name="camera" :size="28" /></span>
                <span>点击选择本地图片上传</span>
                <span class="upload-hint">支持 JPG、PNG、WebP</span>
              </div>
            </div>
            <div v-else-if="uploading" class="upload-area uploading">
              <div class="spinner"></div>
              <span>上传中...</span>
            </div>
            <div v-else class="upload-preview">
              <img :src="fixImgUrl(form.main_image)" alt="预览" class="preview-img" @error="onImgError" />
              <button type="button" class="btn-sm btn-remove-img" @click="clearImage"><AppIcon name="x" :size="12" /> 移除</button>
            </div>
          </div>
          <div class="form-group">
            <label>花语</label>
            <textarea v-model="form.meaning" rows="2"></textarea>
          </div>
          <div class="form-row checks">
            <label class="checkbox-label">
              <input v-model="form.is_recommended" type="checkbox" />
              <span>推荐</span>
            </label>
            <label class="checkbox-label">
              <input v-model="form.status" type="checkbox" />
              <span>上架</span>
            </label>
          </div>
          <p v-if="formError" class="form-error">{{ formError }}</p>
          <div class="modal-actions">
            <button type="button" class="btn btn-cancel" @click="modalVisible = false">取消</button>
            <button type="submit" class="btn btn-primary" :disabled="submitting">
              <span v-if="submitting" class="spinner spinner--sm"></span>
              <span v-else>{{ isEditing ? '保存' : '新增' }}</span>
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import api from '../../api'
import { useConfirm } from '../../composables/useConfirm'
import AppIcon from '../../components/AppIcon.vue'
import GlassSelect from '../../components/GlassSelect.vue'

const flowers = ref([])
const categories = ref([])
const modalVisible = ref(false)
const confirm = useConfirm()
const isEditing = ref(false)
const editingId = ref(null)
const uploading = ref(false)
const submitting = ref(false)
const formError = ref('')
const fileInputRef = ref(null)

const initForm = () => ({
  name: '',
  category_id: '',
  price: 0,
  stock: 0,
  main_image: '',
  meaning: '',
  is_recommended: false,
  status: true
})
const form = ref(initForm())

const categoryOptions = computed(() =>
  categories.value.map(c => ({ label: c.name, value: c.id }))
)
const categoryMap = computed(() => {
  const map = {}
  categories.value.forEach(c => { map[c.id] = c.name })
  return map
})

async function fetchFlowers() {
  try {
    const res = await api.get('/admin/flowers')
    flowers.value = (res.data || res).list || (res.data || res) || []
    if (!Array.isArray(flowers.value)) flowers.value = []
  } catch { flowers.value = [] }
}

async function fetchCategories() {
  try {
    const res = await api.get('/admin/categories')
    categories.value = (res.data || res).list || (res.data || res) || []
    if (!Array.isArray(categories.value)) categories.value = []
  } catch { categories.value = [] }
}

function openAddModal() {
  isEditing.value = false
  editingId.value = null
  formError.value = ''
  form.value = initForm()
  modalVisible.value = true
}

function fixImgUrl(url) {
  if (!url) return ''
  return url.startsWith('/') ? 'http://localhost:8080' + url : url
}

function stripImgOrigin(url) {
  if (!url) return ''
  // Strip http://localhost:8080 prefix so we store relative paths
  return url.replace(/^https?:\/\/[^/]+/, '')
}

function openEditModal(item) {
  isEditing.value = true
  editingId.value = item.id
  formError.value = ''
  form.value = {
    name: item.name || '',
    category_id: item.category_id || '',
    price: item.price || 0,
    stock: item.stock || 0,
    main_image: stripImgOrigin(item.main_image || ''),
    meaning: item.meaning || '',
    is_recommended: !!item.is_recommended,
    status: item.status === 1 || item.status === true
  }
  modalVisible.value = true
}

async function handleFileUpload(e) {
  const file = e.target.files?.[0]
  if (!file) return
  // Validate file type and size
  if (!file.type.startsWith('image/')) {
    //('请选择图片文件')
    return
  }
  if (file.size > 10 * 1024 * 1024) {
    //('图片大小不能超过10MB')
    return
  }
  uploading.value = true
  try {
    const formData = new FormData()
    formData.append('file', file)
    const res = await api.post('/admin/upload', formData, {
      headers: { 'Content-Type': 'multipart/form-data' }
    })
    const url = res.url || res.data?.url
    if (url) {
      form.value.main_image = stripImgOrigin(url)
    }
  } catch (err) {
    //('上传失败: ' + (err.response?.data?.message || err.message))
  } finally {
    uploading.value = false
    // Reset file input so same file can be re-selected
    if (fileInputRef.value) fileInputRef.value.value = ''
  }
}

function clearImage() {
  form.value.main_image = ''
  if (fileInputRef.value) fileInputRef.value.value = ''
}

function onImgError(e) {
  e.target.src = 'data:image/svg+xml,<svg xmlns="http://www.w3.org/2000/svg" width="200" height="150" fill="%23FBCFE8"><rect width="200" height="150"/><text x="100" y="80" text-anchor="middle" fill="%23EC4899" font-size="14">图片加载失败</text></svg>'
}

async function handleSubmit() {
  formError.value = ''
  if (!form.value.name.trim()) { formError.value = '请输入花卉名称'; return }
  if (!form.value.category_id) { formError.value = '请选择分类'; return }

  const payload = {
    name: form.value.name,
    category_id: Number(form.value.category_id),
    price: Number(form.value.price),
    stock: Number(form.value.stock),
    main_image: form.value.main_image,
    meaning: form.value.meaning,
    is_recommended: form.value.is_recommended ? 1 : 0,
    status: form.value.status ? 1 : 0
  }
  submitting.value = true
  try {
    if (isEditing.value) {
      await api.put(`/admin/flowers/${editingId.value}`, payload)
    } else {
      await api.post('/admin/flowers', payload)
    }
    modalVisible.value = false
    fetchFlowers()
  } catch (err) {
    formError.value = err?.response?.data?.message || err?.message || '操作失败'
  } finally {
    submitting.value = false
  }
}

async function toggleStatus(item) {
  const newStatus = item.status === 1 ? 0 : 1
  try {
    await api.put(`/admin/flowers/${item.id}`, { status: newStatus })
    item.status = newStatus
  } catch (err) {
    //('操作失败: ' + (err.response?.data?.message || err.message))
  }
}

async function handleDelete(id) {
  const ok = await confirm('确定删除该花卉吗？')
  if (!ok) return
  try {
    await api.delete(`/admin/flowers/${id}`)
    fetchFlowers()
  } catch (err) {
    //('删除失败: ' + (err.response?.data?.message || err.message))
  }
}

onMounted(() => {
  fetchFlowers()
  fetchCategories()
})
</script>

<style scoped>
.stock-low {
  color: var(--color-danger, #ef4444);
  font-weight: 700;
}

.status-badge {
  display: inline-block;
  padding: 3px 10px;
  border-radius: 10px;
  font-size: 12px;
  font-weight: 600;
}
.status-on { background: #d1fae5; color: #065f46; }
.status-off { background: #fee2e2; color: #991b1b; }

.tag-rec { color: var(--color-primary, #db2777); font-weight: 600; }
.tag-no { color: var(--color-foreground, var(--text)); }

.actions-cell {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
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
  white-space: nowrap;
}
.btn-edit:hover { background: rgba(219,39,119,0.1); border-color: var(--color-primary-light); }
.btn-success:hover { background: #d1fae5; border-color: #6ee7b7; color: #065f46; }
.btn-warn:hover { background: #fef3c7; border-color: #fcd34d; color: #92400e; }
.btn-danger:hover { background: #fee2e2; border-color: #fca5a5; color: #dc2626; }

.empty-row {
  text-align: center;
  padding: 40px;
  color: var(--color-foreground, var(--text));
}


/* Modal form inputs */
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
.modal-form select,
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
.modal-form select:focus,
.modal-form textarea:focus {
  border-color: var(--color-primary);
  box-shadow: 0 0 0 3px rgba(219, 39, 119, 0.15);
}

.modal-form select {
  appearance: none;
  background-color: rgba(255, 255, 255, 0.35);
  background-image: url("data:image/svg+xml,%3Csvg width='12' height='8' viewBox='0 0 12 8' fill='none' xmlns='http://www.w3.org/2000/svg'%3E%3Cpath d='M1 1.5L6 6.5L11 1.5' stroke='%23EC4899' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'/%3E%3C/svg%3E");
  background-repeat: no-repeat;
  background-position: right 0.875rem center;
  padding-right: 2.25rem;
  cursor: pointer;
  border-color: rgba(251, 207, 232, 0.5);
}
.modal-form select:hover { border-color: rgba(236, 72, 153, 0.35); }

.form-row {
  display: flex;
  gap: 12px;
}
.form-row > .form-group {
  flex: 1;
}
.checks {
  gap: 20px;
}
.checkbox-label {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 14px;
  color: var(--color-foreground, var(--text));
  cursor: pointer;
}
.checkbox-label input[type="checkbox"] {
  accent-color: var(--color-primary, #db2777);
  width: 1rem;
  height: 1rem;
}

.form-error {
  font-size: 13px;
  color: var(--color-danger);
  margin-bottom: 12px;
  text-align: center;
}
.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 8px;
}

/* Upload area */
.upload-area {
  border: 2px dashed var(--color-border);
  border-radius: var(--radius-sm);
  padding: 24px;
  text-align: center;
  position: relative;
  cursor: pointer;
  transition: border-color var(--transition-fast);
}
.upload-area:hover {
  border-color: var(--color-primary);
}
.upload-area.uploading {
  border-style: solid;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  color: var(--text);
}
.file-input {
  position: absolute;
  inset: 0;
  opacity: 0;
  cursor: pointer;
}
.upload-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  color: var(--text);
  font-size: 14px;
  pointer-events: none;
}
.upload-icon {
  color: var(--color-primary);
  opacity: 0.6;
}
.upload-hint {
  font-size: 12px;
  opacity: 0.6;
}

/* Preview */
.upload-preview {
  position: relative;
  display: inline-block;
}
.preview-img {
  width: 200px;
  height: 150px;
  object-fit: cover;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
}
.btn-remove-img {
  position: absolute;
  top: 4px;
  right: 4px;
  background: var(--color-danger);
  color: #fff;
  border: none;
  padding: 4px 8px;
  font-size: 11px;
  border-radius: 4px;
  cursor: pointer;
}

</style>
