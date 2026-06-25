<template>
  <div class="admin-layout">
    <!-- Decorative background blobs -->
    <div class="admin-bg">
      <div class="bg-blob bg-blob--1"></div>
      <div class="bg-blob bg-blob--2"></div>
      <div class="bg-blob bg-blob--3"></div>
    </div>

    <!-- Mobile overlay -->
    <div v-if="sidebarOpen" class="sidebar-overlay" @click="sidebarOpen = false"></div>

    <!-- Sidebar — true glass -->
    <aside :class="['admin-sidebar', { open: sidebarOpen }]">
      <!-- Header: brand only, clean -->
      <div class="sidebar-head">
        <router-link to="/admin" class="brand-link">
          <span class="brand-mark">花</span>
          <span class="brand-word">花点时间</span>
        </router-link>
      </div>

      <!-- Nav -->
      <nav class="sidebar-nav">
        <router-link
          v-for="link in navLinks"
          :key="link.to"
          :to="link.to"
          class="nav-item"
          active-class="nav-item--on"
          :exact="link.to === '/admin'"
          @click="sidebarOpen = false"
        >
          <AppIcon :name="link.icon" :size="18" />
          <span>{{ link.label }}</span>
        </router-link>
      </nav>

      <!-- Footer: avatar only, compact -->
      <div class="sidebar-foot">
        <div class="foot-avatar">{{ auth.username?.charAt(0) || 'A' }}</div>
        <button class="foot-logout" @click="handleLogout" title="退出登录">
          <AppIcon name="x" :size="14" />
        </button>
      </div>
    </aside>

    <!-- Main content -->
    <main class="admin-main">
      <div class="admin-topbar">
        <button class="menu-toggle" @click="sidebarOpen = !sidebarOpen">
          <AppIcon name="menu" :size="20" />
        </button>
        <span class="topbar-title">{{ pageTitle }}</span>
      </div>
      <div class="admin-content">
        <router-view />
      </div>
    </main>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import AppIcon from '../../components/AppIcon.vue'

const auth = useAuthStore()
const router = useRouter()
const route = useRoute()

const sidebarOpen = ref(false)

const navLinks = [
  { to: '/admin', icon: 'chart', label: '数据看板' },
  { to: '/admin/flowers', icon: 'flower', label: '花卉管理' },
  { to: '/admin/categories', icon: 'folder', label: '分类管理' },
  { to: '/admin/orders', icon: 'package', label: '订单管理' },
  { to: '/admin/users', icon: 'users', label: '用户管理' },
  { to: '/admin/reviews', icon: 'star', label: '评价管理' }
]

const pageTitle = computed(() => {
  const link = navLinks.find(l => l.to === route.path)
  return link ? link.label : '管理后台'
})

function handleLogout() {
  auth.logout()
  router.push('/login')
}
</script>

<style scoped>
.admin-layout {
  display: flex;
  min-height: 100vh;
  position: relative;
}

/* ============================================================
   Background blobs
   ============================================================ */
.admin-bg {
  position: fixed;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  overflow: hidden;
}
.bg-blob {
  position: absolute;
  border-radius: 50%;
  filter: blur(100px);
  opacity: 0.2;
}
.bg-blob--1 {
  width: 520px; height: 520px;
  top: -200px; right: -100px;
  background: radial-gradient(circle, rgba(236, 72, 153, 0.45), transparent);
}
.bg-blob--2 {
  width: 380px; height: 380px;
  bottom: -120px; left: 180px;
  background: radial-gradient(circle, rgba(139, 92, 246, 0.35), transparent);
}
.bg-blob--3 {
  width: 320px; height: 320px;
  top: 45%; left: -100px;
  background: radial-gradient(circle, rgba(244, 114, 182, 0.3), transparent);
}

/* ============================================================
   Mobile overlay
   ============================================================ */
.sidebar-overlay {
  display: none;
  position: fixed; inset: 0;
  background: rgba(131, 24, 67, 0.18);
  backdrop-filter: blur(3px);
  -webkit-backdrop-filter: blur(3px);
  z-index: 90;
}

/* ============================================================
   Sidebar — Liquid Glass
   ============================================================ */
.admin-sidebar {
  position: fixed;
  top: 12px; left: 12px; bottom: 12px;
  width: 220px;
  display: flex;
  flex-direction: column;
  background: rgba(255, 255, 255, 0.38);
  backdrop-filter: blur(24px) saturate(1.4);
  -webkit-backdrop-filter: blur(24px) saturate(1.4);
  border: 1px solid rgba(255, 255, 255, 0.45);
  border-radius: 20px;
  box-shadow:
    0 8px 40px rgba(236, 72, 153, 0.08),
    0 2px 8px rgba(139, 92, 246, 0.04),
    inset 0 1px 0 rgba(255, 255, 255, 0.5);
  z-index: 100;
  overflow: hidden;
  transition: transform 0.35s cubic-bezier(0.16, 1, 0.3, 1);
}

/* Subtle glass reflection stripe */
.admin-sidebar::after {
  content: '';
  position: absolute;
  top: 10px; left: 20px; right: 20px;
  height: 1px;
  background: linear-gradient(90deg, transparent, rgba(255,255,255,0.4), transparent);
  pointer-events: none;
  border-radius: 1px;
}

/* ---- Header ---- */
.sidebar-head {
  padding: 22px 20px 14px;
}
.brand-link {
  display: flex;
  align-items: center;
  gap: 10px;
  text-decoration: none;
}
.brand-mark {
  width: 36px; height: 36px;
  border-radius: 10px;
  background: linear-gradient(135deg, var(--color-primary), var(--color-accent));
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 18px;
  font-weight: 700;
  flex-shrink: 0;
  box-shadow: 0 4px 14px rgba(236, 72, 153, 0.35);
}
.brand-word {
  font-family: var(--font-display);
  font-size: 24px;
  color: var(--color-primary);
  line-height: 1;
}

/* ---- Nav ---- */
.sidebar-nav {
  flex: 1;
  padding: 4px 10px;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.nav-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 14px;
  border-radius: 10px;
  color: var(--color-foreground);
  text-decoration: none;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.18s ease;
}
.nav-item:hover {
  background: rgba(236, 72, 153, 0.07);
  color: var(--color-primary);
}
.nav-item--on {
  background: rgba(236, 72, 153, 0.1);
  color: var(--color-primary);
  font-weight: 600;
  box-shadow: inset 0 0 0 1px rgba(236, 72, 153, 0.15);
}
.nav-item--on:hover {
  background: rgba(236, 72, 153, 0.15);
}

/* ---- Footer ---- */
.sidebar-foot {
  padding: 12px 16px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-top: 1px solid rgba(251, 207, 232, 0.3);
}
.foot-avatar {
  width: 36px; height: 36px;
  border-radius: 50%;
  background: linear-gradient(135deg, #F9A8D4, #EC4899);
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 16px;
  font-weight: 700;
  box-shadow: 0 2px 8px rgba(236, 72, 153, 0.25);
}
.foot-logout {
  width: 32px; height: 32px;
  border-radius: 50%;
  border: 1px solid rgba(251, 207, 232, 0.3);
  background: rgba(255,255,255,0.3);
  color: var(--text);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s;
  backdrop-filter: blur(8px);
}
.foot-logout:hover {
  background: rgba(239, 68, 68, 0.08);
  border-color: rgba(239, 68, 68, 0.3);
  color: #DC2626;
}

/* ============================================================
   Main content
   ============================================================ */
.admin-main {
  margin-left: 244px;
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
  position: relative;
  z-index: 1;
}

.admin-topbar {
  display: none;
  align-items: center;
  gap: 12px;
  padding: 12px 20px;
  background: rgba(255,255,255,0.45);
  backdrop-filter: blur(16px);
  -webkit-backdrop-filter: blur(16px);
  border-bottom: 1px solid rgba(251,207,232,0.3);
  position: sticky;
  top: 0;
  z-index: 50;
}
.menu-toggle {
  background: rgba(255,255,255,0.5);
  border: 1px solid rgba(251,207,232,0.4);
  border-radius: 8px;
  padding: 6px 10px;
  cursor: pointer;
  color: var(--color-foreground);
}
.topbar-title {
  font-weight: 600;
  color: var(--color-primary);
  font-size: 16px;
}

.admin-content {
  padding: 28px;
  flex: 1;
}

/* ============================================================
   Responsive
   ============================================================ */
@media (max-width: 768px) {
  .sidebar-overlay { display: block; }
  .admin-sidebar {
    top: 0; left: 0; bottom: 0;
    border-radius: 0;
    transform: translateX(-100%);
  }
  .admin-sidebar.open { transform: translateX(0); }
  .admin-main { margin-left: 0; }
  .admin-topbar { display: flex; }
  .admin-content { padding: 16px; }
}

@media (prefers-reduced-motion: reduce) {
  .admin-sidebar { transition: none; }
}
</style>
