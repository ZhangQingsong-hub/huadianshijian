<template>
  <div class="main-layout">
    <!-- Navbar — Liquid Glass -->
    <nav class="navbar">
      <div class="nav-inner">
        <!-- Brand -->
        <router-link to="/" class="nav-brand">花点时间</router-link>

        <!-- Center controls -->
        <div class="nav-controls">
          <router-link to="/orders" class="nav-orders">我的订单</router-link>

          <CascadeSelect
            :model-value="route.query.category || ''"
            :options="categoryOptions"
            placeholder="全部花种类"
            class="nav-glass-select"
            @change="onCategoryChange"
          />

          <div class="nav-search-wrap">
            <AppIcon name="search" :size="16" class="search-icon" />
            <input
              class="nav-search"
              type="text"
              placeholder="搜索鲜花..."
              v-model="navSearch"
              @keyup.enter="onSearch"
            />
          </div>
        </div>

        <!-- User section -->
        <div class="nav-user">
          <template v-if="authStore.isLoggedIn">
            <router-link to="/profile" class="nav-user-link">
              <AppIcon name="user" :size="16" />
              <span>{{ authStore.username }}</span>
              <span v-if="memberLevel !== null" class="member-badge" :class="'lvl-' + memberLevel">
                {{ memberLabel }}
              </span>
            </router-link>
            <button class="btn-logout" @click="handleLogout">退出</button>
          </template>
          <router-link v-else to="/login" class="nav-login">登录</router-link>
        </div>
      </div>
    </nav>

    <main class="page-content">
      <router-view />
    </main>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import api from '../../api'
import AppIcon from '../../components/AppIcon.vue'
import GlassSelect from '../../components/GlassSelect.vue'
import CascadeSelect from '../../components/CascadeSelect.vue'

const authStore = useAuthStore()
const router = useRouter()
const route = useRoute()

const navCategories = ref([])
const navSearch = ref('')
const memberLevel = ref(null)
const memberPoints = ref(0)

const categoryOptions = computed(() => {
  const opts = [{ label: '全部花种类', value: '' }]
  for (const parent of navCategories.value) {
    const entry = { label: parent.name, value: parent.id }
    if (parent.children && parent.children.length) {
      entry.children = parent.children.map(c => ({ label: c.name, value: c.id }))
    }
    opts.push(entry)
  }
  return opts
})

const LEVEL_LABELS = ['普通会员', '银卡会员', '金卡会员', '钻石会员']

const memberLabel = computed(() => {
  if (memberLevel.value === null) return ''
  return LEVEL_LABELS[memberLevel.value] || '普通会员'
})

onMounted(async () => {
  if (authStore.isAdmin) {
    router.push('/admin')
    return
  }
  try {
    const res = await api.get('/public/categories')
    navCategories.value = res.data || res || []
  } catch { /* ignore */ }

  if (authStore.isLoggedIn) {
    try {
      const res = await api.get('/user/profile')
      const profile = res.data || res
      memberLevel.value = profile.member_level ?? 0
      memberPoints.value = profile.points ?? 0
    } catch { /* ignore */ }
  }
})

watch(
  () => route.query.keyword,
  (val) => {
    navSearch.value = val || ''
  },
  { immediate: true }
)

function onCategoryChange(val) {
  const q = { ...route.query }
  if (val) q.category = val
  else delete q.category
  delete q.page
  router.replace({ query: q })
}

function onSearch() {
  const q = { ...route.query }
  if (navSearch.value.trim()) q.keyword = navSearch.value.trim()
  else delete q.keyword
  delete q.page
  router.replace({ query: q })
}

function handleLogout() {
  authStore.logout()
  router.push('/login')
}
</script>

<style scoped>
.main-layout {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  padding-top: 80px;
  box-sizing: border-box;
}

/* ============================================================
   Navbar — True Liquid Glass
   ============================================================ */
.navbar {
  position: fixed;
  top: 12px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 100;
  width: calc(100% - 24px);
  max-width: 96vw;
  background: rgba(255, 255, 255, 0.15);
  backdrop-filter: blur(16px) saturate(1.5);
  -webkit-backdrop-filter: blur(16px) saturate(1.5);
  border: 1px solid rgba(255, 255, 255, 0.4);
  border-radius: 16px;
  box-shadow:
    0 8px 32px rgba(236, 72, 153, 0.08),
    0 2px 8px rgba(139, 92, 246, 0.04),
    inset 0 1px 0 rgba(255, 255, 255, 0.5);
  padding: 0 20px;
  height: 56px;
}
.nav-inner {
  height: 100%;
  display: flex;
  align-items: center;
  gap: 20px;
}

/* Brand */
.nav-brand {
  font-family: var(--font-display);
  font-size: 28px;
  color: var(--color-primary);
  text-decoration: none;
  flex-shrink: 0;
}

/* ---- Nav controls ---- */
.nav-controls {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 10px;
  justify-content: center;
}

/* "我的订单" pill */
.nav-orders {
  padding: 7px 14px;
  border-radius: 10px;
  font-size: 14px;
  font-weight: 500;
  color: var(--color-foreground);
  text-decoration: none;
  background: rgba(236, 72, 153, 0.06);
  border: 1px solid rgba(236, 72, 153, 0.1);
  transition: all var(--transition-fast);
  white-space: nowrap;
}
.nav-orders:hover,
.nav-orders.router-link-active {
  background: rgba(236, 72, 153, 0.12);
  color: var(--color-primary);
}

.nav-glass-select {
  min-width: 120px;
}

/* Search — glass */
.nav-search-wrap {
  flex: 1;
  max-width: 260px;
  position: relative;
}
.search-icon {
  position: absolute;
  left: 12px;
  top: 50%;
  translate: 0 -50%;
  color: var(--text);
  opacity: 0.4;
  pointer-events: none;
}
.nav-search {
  width: 100%;
  padding: 7px 14px 7px 36px;
  border: 1px solid rgba(251, 207, 232, 0.5);
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.4);
  backdrop-filter: blur(8px);
  -webkit-backdrop-filter: blur(8px);
  font-size: 14px;
  color: var(--color-foreground);
  outline: none;
  transition: all var(--transition-fast);
  font-family: var(--font-body);
}
.nav-search::placeholder { color: var(--text); opacity: 0.5; }
.nav-search:hover { border-color: rgba(236, 72, 153, 0.3); }
.nav-search:focus {
  border-color: var(--color-primary);
  box-shadow: 0 0 0 3px rgba(236, 72, 153, 0.1);
}

/* ---- User section ---- */
.nav-user {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}
.nav-user-link {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  border-radius: 10px;
  font-size: 14px;
  color: var(--color-foreground);
  text-decoration: none;
  background: rgba(255, 255, 255, 0.3);
  border: 1px solid rgba(251, 207, 232, 0.3);
  transition: all var(--transition-fast);
}
.nav-user-link:hover {
  background: rgba(236, 72, 153, 0.08);
  color: var(--color-primary);
}
.nav-login {
  padding: 7px 16px;
  border-radius: 10px;
  font-size: 14px;
  color: var(--color-foreground);
  text-decoration: none;
  background: rgba(236, 72, 153, 0.08);
  transition: all var(--transition-fast);
}
.nav-login:hover {
  background: var(--color-primary);
  color: #fff;
}

.member-badge {
  font-size: 11px;
  padding: 1px 7px;
  border-radius: 8px;
  font-weight: 600;
  white-space: nowrap;
}
.lvl-0 { background: #E5E7EB; color: #6B7280; }
.lvl-1 { background: #E0E7FF; color: #4338CA; }
.lvl-2 { background: #FEF3C7; color: #92400E; }
.lvl-3 { background: linear-gradient(135deg, #FCE7F3, #FEF3C7); color: #9D174D; }

.btn-logout {
  padding: 6px 12px;
  border-radius: 8px;
  border: 1px solid rgba(251, 207, 232, 0.3);
  background: rgba(255, 255, 255, 0.3);
  font-size: 13px;
  color: var(--text);
  cursor: pointer;
  transition: all var(--transition-fast);
}
.btn-logout:hover {
  background: #FEE2E2;
  border-color: #FCA5A5;
  color: #DC2626;
}

/* ============================================================
   Page content
   ============================================================ */
.page-content {
  flex: 1;
  max-width: 96vw;
  width: 100%;
  margin-left: auto;
  margin-right: auto;
  box-sizing: border-box;
  padding: 0 4px;
}

/* ============================================================
   Responsive
   ============================================================ */
@media (max-width: 768px) {
  .navbar {
    top: 6px;
    width: calc(100% - 12px);
    height: auto;
    min-height: 52px;
    padding: 8px 14px;
    border-radius: 14px;
  }
  .nav-inner { flex-wrap: wrap; gap: 8px; }
  .nav-brand { font-size: 22px; order: 1; }
  .nav-user { order: 2; margin-left: auto; }
  .nav-controls { order: 3; flex-basis: 100%; gap: 6px; }
  .nav-search-wrap { max-width: none; }
  .nav-orders { font-size: 13px; padding: 6px 10px; }
  .nav-search { font-size: 13px; }
  .main-layout { padding-top: 100px; }
}

@media (max-width: 400px) {
  .nav-controls { flex-direction: column; align-items: stretch; }
  .page-content { margin-top: 140px; }
}
</style>
