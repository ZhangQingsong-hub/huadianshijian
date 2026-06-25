<template>
  <div class="review-manage">
    <h2 class="admin-page-title">评价管理</h2>

    <div class="admin-table-wrap">
      <table class="admin-table">
        <thead>
          <tr>
            <th>ID</th>
            <th>用户名</th>
            <th>评分</th>
            <th>评价内容</th>
            <th>评价日期</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="review in reviews" :key="review.id">
            <td>{{ review.id }}</td>
            <td>{{ review.username || review.user_name || '-' }}</td>
            <td>
              <span class="stars">{{ starDisplay(review.star || review.rating) }}</span>
            </td>
            <td class="content-cell">{{ review.content || '-' }}</td>
            <td>{{ formatDate(review.created_at || review.createdAt) }}</td>
            <td>
              <button class="btn-sm btn-danger" @click="handleDelete(review.id)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-if="reviews.length === 0" class="empty-row">暂无评价数据</div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import api from '../../api'
import { useConfirm } from '../../composables/useConfirm'

const reviews = ref([])
const confirm = useConfirm()

function starDisplay(rating) {
  const n = Number(rating) || 0
  return '★'.repeat(n) + '☆'.repeat(5 - n)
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

async function fetchReviews() {
  try {
    const res = await api.get('/admin/reviews')
    const data = res.data || res
    reviews.value = data.list || data || []
    if (!Array.isArray(reviews.value)) reviews.value = []
  } catch { reviews.value = [] }
}

async function handleDelete(id) {
  const ok = await confirm('确定删除该评价吗？')
  if (!ok) return
  try {
    await api.delete(`/admin/reviews/${id}`)
    fetchReviews()
  } catch (err) {
    /* ignore */
  }
}

onMounted(() => {
  fetchReviews()
})
</script>

<style scoped>
.stars {
  color: #f59e0b;
  font-size: 15px;
  white-space: nowrap;
  letter-spacing: 1px;
}

.content-cell {
  max-width: 260px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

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
.btn-danger:hover { background: #fee2e2; border-color: #fca5a5; color: #dc2626; }


</style>
