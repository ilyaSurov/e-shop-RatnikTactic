<script setup lang="ts">
import { onMounted, ref } from 'vue'
import AdminLayout from '../components/AdminLayout.vue'
import { api } from '../api'
import type { Category, Feedback, Order, Product, Review } from '../types/api'

const health = ref('loading')
const stats = ref({ products: 0, categories: 0, reviews: 0, feedbacks: 0, orders: 0 })

onMounted(async () => {
  const [healthRes, products, categories, reviews, feedbacks, orders] = await Promise.allSettled([
    api.getDashboardHealth(),
    api.getProducts(),
    api.getCategories(),
    api.getReviews(),
    api.getFeedbacks(),
    api.getOrders(),
  ])

  health.value = healthRes.status === 'fulfilled' ? healthRes.value.data.status : 'error'
  stats.value = {
    products: products.status === 'fulfilled' ? (products.value.data as Product[]).length : 0,
    categories: categories.status === 'fulfilled' ? (categories.value.data as Category[]).length : 0,
    reviews: reviews.status === 'fulfilled' ? (reviews.value.data as Review[]).length : 0,
    feedbacks: feedbacks.status === 'fulfilled' ? (feedbacks.value.data as Feedback[]).length : 0,
    orders: orders.status === 'fulfilled' ? (orders.value.data as Order[]).length : 0,
  }
})
</script>

<template>
  <AdminLayout>
    <div class="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
      <div class="rounded-lg bg-white p-4 shadow">
        <p class="text-sm text-gray-500">Состояние API</p>
        <p class="mt-2 text-2xl font-bold" :class="health === 'ok' ? 'text-emerald-600' : 'text-red-600'">
          {{ health === 'ok' ? 'Online' : health }}
        </p>
      </div>
      <div class="rounded-lg bg-white p-4 shadow">
        <p class="text-sm text-gray-500">Товары</p>
        <p class="mt-2 text-2xl font-bold text-gray-900">{{ stats.products }}</p>
      </div>
      <div class="rounded-lg bg-white p-4 shadow">
        <p class="text-sm text-gray-500">Категории</p>
        <p class="mt-2 text-2xl font-bold text-gray-900">{{ stats.categories }}</p>
      </div>
      <div class="rounded-lg bg-white p-4 shadow">
        <p class="text-sm text-gray-500">Отзывы</p>
        <p class="mt-2 text-2xl font-bold text-gray-900">{{ stats.reviews }}</p>
      </div>
      <div class="rounded-lg bg-white p-4 shadow">
        <p class="text-sm text-gray-500">Письма</p>
        <p class="mt-2 text-2xl font-bold text-gray-900">{{ stats.feedbacks }}</p>
      </div>
      <div class="rounded-lg bg-white p-4 shadow">
        <p class="text-sm text-gray-500">Заказы</p>
        <p class="mt-2 text-2xl font-bold text-gray-900">{{ stats.orders }}</p>
      </div>
    </div>
  </AdminLayout>
</template>
