import { createRouter, createWebHistory } from 'vue-router'

/* ============================================================
   Route component lazy-loading definitions
   ============================================================ */

// ---- Layouts ----
const MainLayout = () => import('../views/user/MainLayout.vue')
const AdminLayout = () => import('../views/layouts/AdminLayout.vue')

// ---- Standalone pages ----
const Login = () => import('../views/user/Login.vue')
const Register = () => import('../views/user/Register.vue')

// ---- User pages ----
const Home = () => import('../views/user/Home.vue')
const FlowerList = () => import('../views/user/FlowerList.vue')
const FlowerDetail = () => import('../views/user/FlowerDetail.vue')
const Cart = () => import('../views/user/Cart.vue')
const Checkout = () => import('../views/user/Checkout.vue')
const Orders = () => import('../views/user/Orders.vue')
const OrderDetail = () => import('../views/user/OrderDetail.vue')
const Profile = () => import('../views/user/Profile.vue')
const Addresses = () => import('../views/user/Addresses.vue')

// ---- Admin pages ----
const AdminDashboard = () => import('../views/admin/Dashboard.vue')
const AdminFlowers = () => import('../views/admin/Flowers.vue')
const AdminCategories = () => import('../views/admin/Categories.vue')
const AdminOrders = () => import('../views/admin/Orders.vue')
const AdminOrderDetail = () => import('../views/admin/OrderDetail.vue')
const AdminUsers = () => import('../views/admin/Users.vue')
const AdminReviews = () => import('../views/admin/Reviews.vue')

// ---- Not Found ----
const NotFound = () => import('../views/NotFound.vue')

/* ============================================================
   Route definitions
   ============================================================ */
const routes = [
  /* ========== User routes (MainLayout) ========== */
  {
    path: '/',
    component: MainLayout,
    children: [
      {
        path: '',
        name: 'Home',
        component: Home,
        meta: { title: '首页' },
      },
      {
        path: 'flowers',
        name: 'FlowerList',
        component: FlowerList,
        meta: { title: '鲜花商城' },
      },
      {
        path: 'flowers/:id',
        name: 'FlowerDetail',
        component: FlowerDetail,
        meta: { title: '鲜花详情' },
      },
      {
        path: 'cart',
        name: 'Cart',
        component: Cart,
        meta: { requiresAuth: true, title: '购物车' },
      },
      {
        path: 'checkout',
        name: 'Checkout',
        component: Checkout,
        meta: { requiresAuth: true, title: '结算' },
      },
      {
        path: 'orders',
        name: 'Orders',
        component: Orders,
        meta: { requiresAuth: true, title: '我的订单' },
      },
      {
        path: 'orders/:id',
        name: 'OrderDetail',
        component: OrderDetail,
        meta: { requiresAuth: true, title: '订单详情' },
      },
      {
        path: 'profile',
        name: 'Profile',
        component: Profile,
        meta: { requiresAuth: true, title: '个人中心' },
      },
      {
        path: 'addresses',
        name: 'Addresses',
        component: Addresses,
        meta: { requiresAuth: true, title: '收货地址' },
      },
    ],
  },

  /* ========== Standalone routes (no layout) ========== */
  {
    path: '/login',
    name: 'Login',
    component: Login,
    meta: { guest: true, title: '登录' },
  },
  {
    path: '/register',
    name: 'Register',
    component: Register,
    meta: { guest: true, title: '注册' },
  },

  /* ========== Admin routes (AdminLayout) ========== */
  {
    path: '/admin',
    component: AdminLayout,
    meta: { requiresAuth: true, requiresAdmin: true },
    children: [
      {
        path: '',
        name: 'AdminDashboard',
        component: AdminDashboard,
        meta: { requiresAuth: true, requiresAdmin: true, title: '管理后台' },
      },
      {
        path: 'flowers',
        name: 'AdminFlowers',
        component: AdminFlowers,
        meta: { requiresAuth: true, requiresAdmin: true, title: '花卉管理' },
      },
      {
        path: 'categories',
        name: 'AdminCategories',
        component: AdminCategories,
        meta: { requiresAuth: true, requiresAdmin: true, title: '分类管理' },
      },
      {
        path: 'orders',
        name: 'AdminOrders',
        component: AdminOrders,
        meta: { requiresAuth: true, requiresAdmin: true, title: '订单管理' },
      },
      {
        path: 'orders/:id',
        name: 'AdminOrderDetail',
        component: AdminOrderDetail,
        meta: { requiresAuth: true, requiresAdmin: true, title: '订单详情' },
      },
      {
        path: 'users',
        name: 'AdminUsers',
        component: AdminUsers,
        meta: { requiresAuth: true, requiresAdmin: true, title: '用户管理' },
      },
      {
        path: 'reviews',
        name: 'AdminReviews',
        component: AdminReviews,
        meta: { requiresAuth: true, requiresAdmin: true, title: '评价管理' },
      },
    ],
  },

  /* ========== Catch-all 404 ========== */
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: NotFound,
    meta: { title: '页面不存在' },
  },
]

/* ============================================================
   Router instance
   ============================================================ */
const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior(to, from, savedPosition) {
    if (savedPosition) {
      return savedPosition
    }
    return { top: 0 }
  },
})

/* ============================================================
   Navigation Guards
   ============================================================ */

router.beforeEach(async (to, from, next) => {
  // Update document title
  document.title = to.meta.title
    ? `花点时间 · ${to.meta.title}`
    : '花点时间'

  // ---------- Dynamic store import ----------
  let authStore = null
  try {
    // Pinia store must be imported as an ES module inside the guard
    const { useAuthStore } = await import('../stores/auth.js')
    authStore = useAuthStore()
  } catch {
    // No auth store yet — allow navigation through; protected pages
    // will handle their own redirects once the store is wired up.
    next()
    return
  }

  const isAuthenticated = authStore.isLoggedIn
  const isAdmin = authStore.isAdmin

  // ---- Guest-only routes (login, register) ----
  if (to.meta.guest && isAuthenticated) {
    // Admin users go to admin dashboard, regular users go to home
    next(isAdmin ? '/admin' : '/')
    return
  }

  // ---- Auth-required routes ----
  if (to.meta.requiresAuth && !isAuthenticated) {
    next({
      name: 'Login',
      query: { redirect: to.fullPath },
    })
    return
  }

  // ---- Admin-only routes ----
  if (to.meta.requiresAdmin && !isAdmin) {
    // Authenticated but not admin — redirect to home
    next('/')
    return
  }

  // ---- Admin users should not access user protected routes ----
  if (isAdmin && to.meta.requiresAuth && !to.meta.requiresAdmin && to.path !== '/') {
    next('/admin')
    return
  }

  next()
})

export default router
