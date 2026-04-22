<template>
  <div class="mx-auto max-w-md px-[clamp(2.5rem,6vw,5rem)] py-16">
    <h1 class="mb-2 font-condensed text-3xl font-bold text-olive">
      Вход
    </h1>
    <p class="mb-8 font-montserrat text-sm text-coal/70">
      Войдите, чтобы оформлять заказы и синхронизировать корзину с аккаунтом.
    </p>

    <form class="space-y-4" @submit.prevent="onSubmit">
      <div>
        <label for="login-email" class="mb-1 block font-montserrat text-sm font-medium text-coal">Email</label>
        <input
          id="login-email"
          v-model="email"
          type="email"
          required
          autocomplete="email"
          class="w-full rounded-lg border border-graphite/25 bg-white px-4 py-2.5 font-montserrat text-sm outline-none ring-sand/40 focus:ring-2"
        >
      </div>
      <div>
        <label for="login-pass" class="mb-1 block font-montserrat text-sm font-medium text-coal">Пароль</label>
        <input
          id="login-pass"
          v-model="password"
          type="password"
          required
          autocomplete="current-password"
          class="w-full rounded-lg border border-graphite/25 bg-white px-4 py-2.5 font-montserrat text-sm outline-none ring-sand/40 focus:ring-2"
        >
      </div>
      <p v-if="errorMsg" class="font-montserrat text-sm text-red-600">
        {{ errorMsg }}
      </p>
      <button
        type="submit"
        class="w-full rounded-md bg-sand py-3 font-montserrat text-sm font-bold text-white shadow-sm transition hover:brightness-95 disabled:opacity-60"
        :disabled="pending"
      >
        {{ pending ? 'Вход…' : 'Войти' }}
      </button>
    </form>

    <p class="mt-6 font-montserrat text-sm text-coal/70">
      Нет аккаунта?
      <NuxtLink to="/auth/register" class="font-semibold text-sand hover:text-olive">
        Регистрация
      </NuxtLink>
    </p>
  </div>
</template>

<script setup lang="ts">
import type { LoginResponse } from '~/types/api'

const route = useRoute()
const auth = useAuthStore()
const config = useRuntimeConfig()

const email = ref('')
const password = ref('')
const pending = ref(false)
const errorMsg = ref('')

async function onSubmit() {
  errorMsg.value = ''
  pending.value = true
  try {
    const base = (config.public.apiBase as string).replace(/\/$/, '')
    const res = await $fetch<LoginResponse>(`${base}/login`, {
      method: 'POST',
      body: {
        email: email.value.trim(),
        password: password.value,
      },
    })
    auth.setTokens(res)
    const fav = useFavoritesStore()
    const cart = useCartStore()
    await fav.mergeGuestWithServer()
    await cart.mergeGuestWithServer()
    const rawRedirect = typeof route.query.redirect === 'string' ? route.query.redirect : ''
    const safeRedirect =
      rawRedirect.startsWith('/') && !rawRedirect.startsWith('//') ? rawRedirect : '/'
    await navigateTo(safeRedirect)
  } catch (e: unknown) {
    const err = e as { data?: { error?: string }; message?: string }
    errorMsg.value =
      err.data?.error === 'invalid credentials'
        ? 'Неверный email или пароль.'
        : err.data?.error ?? 'Не удалось войти. Попробуйте позже.'
  } finally {
    pending.value = false
  }
}

useSeoMeta({ title: 'Вход' })
</script>
