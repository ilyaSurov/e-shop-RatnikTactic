<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const navItems = [
  { to: '/dashboard', label: 'Дашборд' },
  { to: '/products', label: 'Товары' },
  { to: '/categories', label: 'Категории' },
  { to: '/brands', label: 'Бренды' },
  { to: '/blog', label: 'Блог' },
  { to: '/reviews', label: 'Отзывы' },
  { to: '/feedback', label: 'Письма' },
  { to: '/orders', label: 'Заказы' },
  { to: '/users', label: 'Пользователи' },
]

const pageTitle = computed(() => navItems.find((item) => route.path.startsWith(item.to))?.label ?? 'Админка')

function handleLogout() {
  auth.logout()
  router.push('/auth')
}
</script>

<template>
  <div class="min-h-screen bg-gradient-to-br from-slate-100 via-slate-50 to-indigo-100">
    <div class="flex min-h-screen">
      <aside class="w-64 border-r border-white/20 bg-slate-950/95 p-4 text-white backdrop-blur">
        <h1 class="mb-1 text-xl font-bold">RatnikTactic</h1>
        <p class="mb-6 text-xs text-slate-300">Admin Console</p>
        <nav class="space-y-2">
          <RouterLink
            v-for="item in navItems"
            :key="item.to"
            :to="item.to"
            class="block rounded-lg px-3 py-2 text-sm transition"
            :class="route.path.startsWith(item.to) ? 'bg-indigo-500 text-white shadow' : 'text-slate-300 hover:bg-slate-800'"
          >
            {{ item.label }}
          </RouterLink>
        </nav>
      </aside>
      <main class="flex-1 p-6">
        <header class="mb-6 flex items-center justify-between rounded-xl border border-white/50 bg-white/80 p-4 shadow-sm backdrop-blur">
          <h2 class="text-2xl font-semibold text-gray-900">{{ pageTitle }}</h2>
          <button class="rounded-lg bg-rose-500 px-4 py-2 text-sm font-medium text-white hover:bg-rose-600" @click="handleLogout">
            Выйти
          </button>
        </header>
        <slot />
      </main>
    </div>
  </div>
</template>
