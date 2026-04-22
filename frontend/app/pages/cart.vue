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
        <li class="font-medium text-coal">Корзина</li>
      </ol>
    </nav>

    <header class="mb-10">
      <h1 class="font-condensed text-3xl font-bold text-olive lg:text-[32px]">
        Корзина
      </h1>
    </header>

    <p v-if="pending" class="font-montserrat text-coal/70">
      Загружаем товары…
    </p>

    <template v-else-if="!cart.productIds.length">
      <p class="rounded-xl border border-dashed border-graphite/25 bg-cream/60 p-10 text-center font-montserrat text-coal/70">
        В корзине пока ничего нет.
        <NuxtLink to="/catalog" class="font-semibold text-sand underline-offset-2 hover:text-olive hover:underline">
          Перейти в каталог
        </NuxtLink>
      </p>
    </template>

    <template v-else>
      <div class="grid gap-10 lg:grid-cols-[1fr_340px] lg:items-start">
        <div class="grid grid-cols-1 gap-6 sm:grid-cols-2 xl:grid-cols-3">
          <CatalogProductCard
            v-for="p in lineProducts"
            :key="p.id"
            :product="p"
          />
        </div>

        <aside
          class="rounded-xl border border-graphite/15 bg-white/85 p-6 shadow-sm lg:sticky lg:top-24"
          aria-label="Итого по корзине"
        >
          <h2 class="mb-4 font-condensed text-xl font-bold text-olive">
            Ваш заказ
          </h2>
          <dl class="space-y-3 font-montserrat text-sm text-coal">
            <div class="flex justify-between gap-4">
              <dt class="text-graphite">Позиций</dt>
              <dd class="font-semibold">{{ cart.totalPositions }}</dd>
            </div>
            <div class="flex justify-between gap-4">
              <dt class="text-graphite">Товаров (шт.)</dt>
              <dd class="font-semibold">{{ cart.totalItems }}</dd>
            </div>
            <div class="flex justify-between gap-4 border-t border-graphite/10 pt-3">
              <dt class="font-condensed text-lg text-coal">Сумма</dt>
              <dd class="font-condensed text-xl font-bold text-sand">
                {{ formatPriceRub(totalRub) }}
              </dd>
            </div>
          </dl>
          <button
            type="button"
            class="mt-6 w-full rounded-md bg-sand py-3 font-montserrat text-sm font-bold text-white shadow-sm transition hover:brightness-95 disabled:cursor-not-allowed disabled:opacity-50"
            :disabled="!cart.totalPositions"
            @click="goCheckout"
          >
            Оформить заказ
          </button>
          <p v-if="!auth.isLoggedIn" class="mt-3 font-montserrat text-xs text-coal/60">
            Для оформления нужно войти в аккаунт — откроется страница входа.
          </p>
        </aside>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import type { Product } from '~/types/api'
import { formatPriceRub } from '~/utils/format'

const cart = useCartStore()
const auth = useAuthStore()

const idsKey = computed(() => cart.productIds.join(','))

const { data: products, pending } = await useAsyncData(
  () => `cart-grid:${idsKey.value}`,
  async () => {
    const ids = cart.productIds
    if (!ids.length) return [] as Product[]
    const { getProduct } = usePublicApi()
    const list = await Promise.all(ids.map((id) => getProduct(id).catch(() => null)))
    return list.filter((p): p is Product => p != null)
  },
  { watch: [idsKey] },
)

const lineProducts = computed(() => products.value ?? [])

const totalRub = computed(() => {
  let s = 0
  for (const p of lineProducts.value) {
    s += p.price * cart.qty(p.id)
  }
  return s
})

function goCheckout() {
  if (!cart.totalPositions) return
  if (!auth.isLoggedIn) {
    navigateTo({ path: '/auth/login', query: { redirect: '/checkout' } })
    return
  }
  navigateTo('/checkout')
}

useSeoMeta({
  title: 'Корзина',
  description: 'Оформление заказа в корзине.',
})
</script>
