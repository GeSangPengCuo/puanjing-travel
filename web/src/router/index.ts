import { createRouter, createWebHistory } from 'vue-router'
import { useUserStore } from '../stores/user'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/', name: 'home', component: () => import('../views/HomeView.vue') },
    { path: '/scenery', name: 'scenery', component: () => import('../views/SceneryView.vue') },
    { path: '/scenery/:id', name: 'scenery-detail', component: () => import('../views/SceneryDetailView.vue') },
    { path: '/news', name: 'news', component: () => import('../views/NewsView.vue') },
    { path: '/news/:id', name: 'news-detail', component: () => import('../views/NewsDetailView.vue') },
    { path: '/flights', name: 'flights', component: () => import('../views/FlightsView.vue') },
    { path: '/search', name: 'search', component: () => import('../views/SearchView.vue') },
    { path: '/feedback', name: 'feedback', component: () => import('../views/FeedbackView.vue') },
    { path: '/about', name: 'about', component: () => import('../views/AboutView.vue') },
    { path: '/login', name: 'login', component: () => import('../views/LoginView.vue') },
    { path: '/register', name: 'register', component: () => import('../views/RegisterView.vue') },
    { path: '/orders', name: 'orders', component: () => import('../views/OrdersView.vue'), meta: { requiresAuth: true } },
    {
      path: '/admin',
      component: () => import('../views/admin/AdminLayout.vue'),
      meta: { requiresAuth: true, requiresAdmin: true, layout: 'admin' },
      children: [
        { path: '', redirect: '/admin/dashboard' },
        { path: 'dashboard', name: 'admin-dashboard', component: () => import('../views/admin/AdminDashboard.vue'), meta: { title: '仪表盘' } },
        { path: 'scenery', name: 'admin-scenery', component: () => import('../views/admin/AdminScenery.vue'), meta: { title: '景点管理' } },
        { path: 'flights', name: 'admin-flights', component: () => import('../views/admin/AdminFlights.vue'), meta: { title: '机票管理' } },
        { path: 'news', name: 'admin-news', component: () => import('../views/admin/AdminNews.vue'), meta: { title: '资讯管理' } },
        { path: 'orders', name: 'admin-orders', component: () => import('../views/admin/AdminOrders.vue'), meta: { title: '订单管理' } },
        { path: 'feedback', name: 'admin-feedback', component: () => import('../views/admin/AdminFeedback.vue'), meta: { title: '留言管理' } },
      ],
    },
    { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('../views/NotFoundView.vue') },
  ],
  scrollBehavior() {
    return { top: 0 }
  },
})

router.beforeEach((to) => {
  const store = useUserStore()
  if (to.meta.requiresAuth && !store.isLoggedIn) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  if (to.meta.requiresAdmin && store.user?.role !== 1) {
    return { name: 'home' }
  }
})

export default router