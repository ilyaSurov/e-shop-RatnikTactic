<template>
  <div class="mx-auto max-w-container px-[clamp(2.5rem,6vw,5rem)] pb-20 pt-6">
    <nav class="mb-8 text-sm font-montserrat text-coal/80" aria-label="Хлебные крошки">
      <ol class="flex flex-wrap items-center gap-2">
        <li>
          <NuxtLink to="/" class="text-sand transition hover:text-olive">
            Главная
          </NuxtLink>
        </li>
        <li aria-hidden="true" class="text-graphite">/</li>
        <li>
          <NuxtLink to="/cart" class="text-sand transition hover:text-olive">
            Корзина
          </NuxtLink>
        </li>
        <li aria-hidden="true" class="text-graphite">/</li>
        <li class="font-medium text-coal">Оформление</li>
      </ol>
    </nav>

    <h1 class="mb-8 font-condensed text-3xl font-bold text-olive lg:text-[32px]">
      Оформление заказа
    </h1>

    <div v-if="!cart.totalPositions" class="rounded-xl border border-dashed border-graphite/25 bg-cream/60 p-8 font-montserrat text-coal/70">
      Корзина пуста.
      <NuxtLink to="/catalog" class="font-semibold text-sand hover:text-olive">
        В каталог
      </NuxtLink>
    </div>

    <form
      v-else
      class="max-w-xl space-y-5"
      @submit.prevent="onSubmit"
    >
      <div>
        <label for="co-email" class="mb-1 block font-montserrat text-sm font-medium text-coal">
          Email <span class="text-red-600">*</span>
        </label>
        <input
          id="co-email"
          v-model="form.email"
          type="email"
          required
          autocomplete="email"
          class="w-full rounded-lg border border-graphite/25 bg-white px-4 py-2.5 font-montserrat text-sm text-coal outline-none ring-sand/40 focus:ring-2"
        >
      </div>
      <div>
        <label for="co-phone" class="mb-1 block font-montserrat text-sm font-medium text-coal">
          Телефон <span class="text-red-600">*</span>
        </label>
        <input
          id="co-phone"
          v-model="form.phone"
          type="tel"
          required
          autocomplete="tel"
          placeholder="+7 …"
          class="w-full rounded-lg border border-graphite/25 bg-white px-4 py-2.5 font-montserrat text-sm text-coal outline-none ring-sand/40 focus:ring-2"
        >
      </div>
      <div>
        <label for="co-address" class="mb-1 block font-montserrat text-sm font-medium text-coal">
          Адрес доставки <span class="text-red-600">*</span>
        </label>
        <textarea
          id="co-address"
          v-model="form.address"
          required
          rows="3"
          class="w-full rounded-lg border border-graphite/25 bg-white px-4 py-2.5 font-montserrat text-sm text-coal outline-none ring-sand/40 focus:ring-2"
          placeholder="Город, улица, дом, квартира"
        />
      </div>
      <div>
        <label for="co-comment" class="mb-1 block font-montserrat text-sm font-medium text-coal">
          Комментарий к заказу
        </label>
        <textarea
          id="co-comment"
          v-model="form.comment"
          rows="2"
          class="w-full rounded-lg border border-graphite/25 bg-white px-4 py-2.5 font-montserrat text-sm text-coal outline-none ring-sand/40 focus:ring-2"
          placeholder="Пожелания по доставке, время и т.д."
        />
      </div>

      <p v-if="submitError" class="font-montserrat text-sm text-red-600">
        {{ submitError }}
      </p>

      <button
        type="submit"
        class="rounded-md bg-sand px-8 py-3 font-montserrat text-sm font-bold text-white shadow-sm transition hover:brightness-95 disabled:opacity-60"
        :disabled="submitting"
      >
        {{ submitting ? 'Отправка…' : 'Подтвердить заказ' }}
      </button>
    </form>

    <Teleport to="body">
      <Transition name="fade">
        <div
          v-if="successOpen"
          class="fixed inset-0 z-[2000] flex items-center justify-center bg-coal/50 p-4"
          role="dialog"
          aria-modal="true"
          aria-labelledby="order-success-title"
        >
          <div class="relative max-w-md rounded-2xl border border-graphite/15 bg-cream p-8 shadow-2xl">
            <button
              type="button"
              class="absolute right-3 top-3 flex h-9 w-9 items-center justify-center rounded-full text-graphite transition hover:bg-white hover:text-coal"
              aria-label="Закрыть"
              @click="closeSuccess"
            >
              ×
            </button>
            <h2 id="order-success-title" class="pr-8 font-condensed text-2xl font-bold text-olive">
              Заказ оформлен
            </h2>
            <p class="mt-4 font-montserrat text-sm leading-relaxed text-coal/85">
              Спасибо! Мы получили ваш заказ и скоро начнём его собирать. Статус придёт на указанный email.
            </p>
            <p class="mt-3 font-montserrat text-xs text-graphite">
              Окно закроется автоматически через {{ countdown }} с и откроется главная страница.
            </p>
            <button
              type="button"
              class="mt-6 w-full rounded-md border border-graphite/20 bg-white py-2.5 font-montserrat text-sm font-semibold text-olive transition hover:bg-graphite/5"
              @click="closeSuccess"
            >
              Закрыть
            </button>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import type { UserProfile } from '~/types/api'

definePageMeta({
  middleware: 'auth',
})

const cart = useCartStore()
const axios = useNuxtApp().$axios

const form = reactive({
  email: '',
  phone: '',
  address: '',
  comment: '',
})

const submitting = ref(false)
const submitError = ref('')

const successOpen = ref(false)
const countdown = ref(15)
let countdownTimer: ReturnType<typeof setInterval> | null = null
let redirectTimer: ReturnType<typeof setTimeout> | null = null

function clearTimers() {
  if (countdownTimer) {
    clearInterval(countdownTimer)
    countdownTimer = null
  }
  if (redirectTimer) {
    clearTimeout(redirectTimer)
    redirectTimer = null
  }
}

function startSuccessFlow() {
  successOpen.value = true
  countdown.value = 15
  clearTimers()
  countdownTimer = setInterval(() => {
    countdown.value -= 1
    if (countdown.value <= 0 && countdownTimer) {
      clearInterval(countdownTimer)
      countdownTimer = null
    }
  }, 1000)
  redirectTimer = setTimeout(() => {
    closeSuccess()
  }, 15_000)
}

async function closeSuccess() {
  clearTimers()
  successOpen.value = false
  await navigateTo('/')
}

onBeforeUnmount(() => clearTimers())

onMounted(async () => {
  if (!axios) return
  try {
    const { data } = await axios.get<UserProfile>('/profile')
    if (data.email) form.email = data.email
    if (data.phone) form.phone = data.phone
  } catch {
    /* профиль недоступен */
  }
})

async function onSubmit() {
  if (!axios || submitting.value) return
  submitError.value = ''
  submitting.value = true
  try {
    await axios.post('/orders', {
      email: form.email.trim(),
      phone: form.phone.trim(),
      address: form.address.trim(),
      comment: form.comment.trim(),
    })
    await cart.pullFromServer()
    startSuccessFlow()
  } catch (e: unknown) {
    const err = e as { response?: { data?: { error?: string } } }
    submitError.value =
      err.response?.data?.error ?? 'Не удалось оформить заказ. Попробуйте позже.'
  } finally {
    submitting.value = false
  }
}

useSeoMeta({
  title: 'Оформление заказа',
  description: 'Доставка и контакты для заказа.',
})
</script>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
