<script setup lang="ts">
import { onMounted, ref } from 'vue'
import AdminLayout from '../components/AdminLayout.vue'
import { api } from '../api'
import type { User } from '../types/api'

const users = ref<User[]>([])
const notice = ref('')

async function loadUsers() {
  const { data } = await api.getUsers()
  users.value = data
}

async function setRole(id: number, role: User['role']) {
  await api.setUserRole(id, role)
  await loadUsers()
}

async function remove(id: number) {
  try {
    await api.deleteUser(id)
    await loadUsers()
  } catch (err) {
    notice.value = err instanceof Error ? err.message : 'Раздел пока недоступен'
  }
}

onMounted(loadUsers)
</script>

<template>
  <AdminLayout>
    <section class="rounded-lg bg-white p-6 shadow">
      <h3 class="text-lg font-semibold">Управление пользователями</h3>
      <p class="mt-2 text-sm text-gray-600">Список пользователей, изменение роли и удаление.</p>
      <p v-if="notice" class="mt-4 rounded bg-amber-100 p-3 text-sm text-amber-900">{{ notice }}</p>
      <div class="mt-4 space-y-2">
        <article v-for="user in users" :key="user.id" class="flex items-center justify-between rounded border p-3">
          <div>
            <p class="font-medium">{{ user.email }}</p>
            <p class="text-xs text-gray-500">{{ user.first_name }} {{ user.last_name }}</p>
          </div>
          <div class="flex items-center gap-2">
            <select
              :value="user.role"
              class="rounded border px-2 py-1"
              @change="setRole(user.id, ($event.target as HTMLSelectElement).value as User['role'])"
            >
              <option value="user">user</option>
              <option value="admin">admin</option>
            </select>
            <button class="rounded bg-red-600 px-3 py-1 text-white" @click="remove(user.id)">Удалить</button>
          </div>
        </article>
      </div>
    </section>
  </AdminLayout>
</template>
