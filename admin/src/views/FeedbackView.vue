<script setup lang="ts">
import { onMounted, ref } from 'vue'
import AdminLayout from '../components/AdminLayout.vue'
import { api } from '../api'
import type { Feedback } from '../types/api'

const feedbacks = ref<Feedback[]>([])

async function loadFeedbacks() {
  const { data } = await api.getFeedbacks()
  feedbacks.value = data
}

async function setStatus(id: number, value: boolean) {
  await api.setFeedbackStatus(id, value)
  await loadFeedbacks()
}

onMounted(loadFeedbacks)
</script>

<template>
  <AdminLayout>
    <section class="rounded-lg bg-white p-4 shadow">
      <h3 class="mb-4 text-lg font-semibold">Письма обратной связи</h3>
      <div class="space-y-3">
        <article v-for="item in feedbacks" :key="item.id" class="rounded border p-3">
          <p class="font-medium">#{{ item.id }} - {{ item.full_name }} ({{ item.email }})</p>
          <p class="mt-1 text-sm text-gray-700">{{ item.message }}</p>
          <p class="mt-1 text-xs text-gray-500">Статус: {{ item.is_processed ? 'Обработано' : 'Новое' }}</p>
          <div class="mt-3 flex gap-2">
            <button class="rounded bg-emerald-600 px-3 py-1 text-white" @click="setStatus(item.id, true)">
              Отметить обработанным
            </button>
            <button class="rounded bg-orange-500 px-3 py-1 text-white" @click="setStatus(item.id, false)">
              Вернуть в новые
            </button>
          </div>
        </article>
      </div>
    </section>
  </AdminLayout>
</template>
