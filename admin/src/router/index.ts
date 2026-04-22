import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: '/dashboard' },
    { path: '/auth', component: () => import('../views/AuthView.vue'), meta: { guestOnly: true } },
    { path: '/dashboard', component: () => import('../views/DashboardView.vue'), meta: { requiresAuth: true } },
    { path: '/products', component: () => import('../views/ProductsView.vue'), meta: { requiresAuth: true } },
    { path: '/categories', component: () => import('../views/CategoriesView.vue'), meta: { requiresAuth: true } },
    { path: '/brands', component: () => import('../views/BrandsView.vue'), meta: { requiresAuth: true } },
    { path: '/blog', component: () => import('../views/BlogView.vue'), meta: { requiresAuth: true } },
    { path: '/reviews', component: () => import('../views/ReviewsView.vue'), meta: { requiresAuth: true } },
    { path: '/feedback', component: () => import('../views/FeedbackView.vue'), meta: { requiresAuth: true } },
    { path: '/orders', component: () => import('../views/OrdersView.vue'), meta: { requiresAuth: true } },
    { path: '/users', component: () => import('../views/UsersView.vue'), meta: { requiresAuth: true } },
    { path: '/:pathMatch(.*)*', redirect: '/dashboard' },
  ],
})

router.beforeEach((to) => {
  const auth = useAuthStore()
  if (to.meta.requiresAuth && !auth.isAuthenticated) return '/auth'
  if (to.meta.guestOnly && auth.isAuthenticated) return '/dashboard'
  if (auth.isAuthenticated && !auth.isAdmin) {
    auth.logout()
    return '/auth'
  }
  return true
})

export default router
