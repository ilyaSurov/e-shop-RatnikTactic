<script setup lang="ts">
import { onMounted, ref } from 'vue'
import AdminLayout from '../components/AdminLayout.vue'
import { api } from '../api'
import type { Review } from '../types/api'

const reviews = ref<Review[]>([])

async function loadReviews() {
  const { data } = await api.getReviews()
  reviews.value = data
}

async function setStatus(id: number, value: boolean) {
  await api.setReviewStatus(id, value)
  await loadReviews()
}

onMounted(loadReviews)
</script>

<template>
  <AdminLayout>
    <section class="rounded-lg bg-white p-4 shadow">
      <h3 class="mb-4 text-lg font-semibold">Модерация отзывов</h3>
      <div class="space-y-3">
        <article v-for="item in reviews" :key="item.id" class="rounded border p-3">
          <p class="font-medium">#{{ item.id }} - {{ item.full_name || item.email || 'Пользователь' }}</p>
          <p class="mt-1 text-sm text-gray-700">{{ item.description }}</p>
          <p class="mt-1 text-xs text-gray-500">Статус: {{ item.is_approved ? 'Опубликован' : 'На модерации' }}</p>
          <div class="mt-3 flex gap-2">
            <button class="rounded bg-emerald-600 px-3 py-1 text-white" @click="setStatus(item.id, true)">Одобрить</button>
            <button class="rounded bg-orange-500 px-3 py-1 text-white" @click="setStatus(item.id, false)">Снять</button>
          </div>
        </article>
      </div>
    </section>
  </AdminLayout>
</template>
