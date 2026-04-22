<script setup lang="ts">
import { reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const router = useRouter()

const form = reactive({
  email: '',
  password: '',
})

async function submit() {
  try {
    await auth.login(form.email, form.password)
    router.push('/dashboard')
  } catch {
    // handled by store error
  }
}
</script>

<template>
  <div class="min-h-screen bg-gradient-to-br from-slate-950 via-indigo-950 to-slate-900 p-4">
    <div class="mx-auto grid min-h-screen max-w-5xl items-center gap-8 lg:grid-cols-2">
      <div class="text-white">
        <p class="mb-3 inline-flex rounded-full border border-indigo-300/30 bg-white/10 px-3 py-1 text-xs uppercase tracking-wider">
          RatnikTactic
        </p>
        <h1 class="text-4xl font-semibold leading-tight">Панель управления интернет-магазином</h1>
        <p class="mt-4 max-w-md text-sm text-slate-300">Управляйте товарами, заказами, отзывами и пользователями из единого интерфейса.</p>
      </div>

      <div class="w-full rounded-2xl border border-white/20 bg-white/95 p-8 shadow-2xl backdrop-blur">
        <h2 class="text-2xl font-bold text-gray-900">Вход в административную панель</h2>
        <p class="mt-2 text-sm text-gray-600">Используйте учетную запись администратора</p>

        <form class="mt-6 space-y-4" @submit.prevent="submit">
          <label class="block">
            <span class="mb-1 block text-sm font-medium text-gray-700">Email</span>
            <input v-model="form.email" type="email" required class="w-full rounded-lg border border-gray-300 px-3 py-2 shadow-sm" />
          </label>
          <label class="block">
            <span class="mb-1 block text-sm font-medium text-gray-700">Пароль</span>
            <input v-model="form.password" type="password" required class="w-full rounded-lg border border-gray-300 px-3 py-2 shadow-sm" />
          </label>
          <p v-if="auth.error" class="rounded-lg bg-red-50 p-2 text-sm text-red-600">{{ auth.error }}</p>
          <button
            class="w-full rounded-lg bg-indigo-600 px-4 py-2 font-medium text-white shadow transition hover:bg-indigo-700 disabled:opacity-50"
            :disabled="auth.isLoading"
          >
            {{ auth.isLoading ? 'Входим...' : 'Войти' }}
          </button>
        </form>
      </div>
    </div>
  </div>
</template>
