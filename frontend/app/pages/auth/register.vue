<template>
  <div class="mx-auto max-w-md px-[clamp(2.5rem,6vw,5rem)] py-16">
    <h1 class="mb-2 font-condensed text-3xl font-bold text-olive">
      Регистрация
    </h1>
    <p class="mb-8 font-montserrat text-sm text-coal/70">
      Создайте аккаунт для заказов, истории покупок и синхронизации корзины.
    </p>

    <form class="space-y-4" @submit.prevent="onSubmit">
      <div>
        <label for="reg-email" class="mb-1 block font-montserrat text-sm font-medium text-coal">Email</label>
        <input
          id="reg-email"
          v-model="email"
          type="email"
          required
          autocomplete="email"
          class="w-full rounded-lg border border-graphite/25 bg-white px-4 py-2.5 font-montserrat text-sm outline-none ring-sand/40 focus:ring-2"
        >
      </div>
      <div>
        <label for="reg-pass" class="mb-1 block font-montserrat text-sm font-medium text-coal">Пароль</label>
        <input
          id="reg-pass"
          v-model="password"
          type="password"
          required
          minlength="6"
          autocomplete="new-password"
          class="w-full rounded-lg border border-graphite/25 bg-white px-4 py-2.5 font-montserrat text-sm outline-none ring-sand/40 focus:ring-2"
        >
        <p class="mt-1 font-montserrat text-xs text-graphite">
          Не менее 6 символов.
        </p>
      </div>
      <div class="grid gap-4 sm:grid-cols-2">
        <div>
          <label for="reg-fn" class="mb-1 block font-montserrat text-sm font-medium text-coal">Имя</label>
          <input
            id="reg-fn"
            v-model="firstName"
            type="text"
            autocomplete="given-name"
            class="w-full rounded-lg border border-graphite/25 bg-white px-4 py-2.5 font-montserrat text-sm outline-none ring-sand/40 focus:ring-2"
          >
        </div>
        <div>
          <label for="reg-ln" class="mb-1 block font-montserrat text-sm font-medium text-coal">Фамилия</label>
          <input
            id="reg-ln"
            v-model="lastName"
            type="text"
            autocomplete="family-name"
            class="w-full rounded-lg border border-graphite/25 bg-white px-4 py-2.5 font-montserrat text-sm outline-none ring-sand/40 focus:ring-2"
          >
        </div>
      </div>
      <div>
        <label for="reg-phone" class="mb-1 block font-montserrat text-sm font-medium text-coal">Телефон</label>
        <input
          id="reg-phone"
          v-model="phone"
          type="tel"
          autocomplete="tel"
          placeholder="+7 …"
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
        {{ pending ? 'Регистрация…' : 'Зарегистрироваться' }}
      </button>
    </form>

    <p class="mt-6 font-montserrat text-sm text-coal/70">
      Уже есть аккаунт?
      <NuxtLink to="/auth/login" class="font-semibold text-sand hover:text-olive">
        Войти
      </NuxtLink>
    </p>
  </div>
</template>

<script setup lang="ts">
import type { LoginResponse } from '~/types/api'

const auth = useAuthStore()
const config = useRuntimeConfig()

const email = ref('')
const password = ref('')
const firstName = ref('')
const lastName = ref('')
const phone = ref('')
const pending = ref(false)
const errorMsg = ref('')

async function onSubmit() {
  errorMsg.value = ''
  pending.value = true
  const base = (config.public.apiBase as string).replace(/\/$/, '')
  try {
    await $fetch(`${base}/register`, {
      method: 'POST',
      body: {
        email: email.value.trim(),
        password: password.value,
        first_name: firstName.value.trim() || undefined,
        last_name: lastName.value.trim() || undefined,
        phone: phone.value.trim() || undefined,
      },
    })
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
    await navigateTo('/account')
  } catch (e: unknown) {
    const err = e as { data?: { error?: string } }
    errorMsg.value =
      err.data?.error?.toLowerCase().includes('email')
        ? 'Проверьте формат email или попробуйте другой адрес.'
        : err.data?.error ?? 'Не удалось зарегистрироваться. Возможно, этот email уже используется.'
  } finally {
    pending.value = false
  }
}

useSeoMeta({ title: 'Регистрация' })
</script>
