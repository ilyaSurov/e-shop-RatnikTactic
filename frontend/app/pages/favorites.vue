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
        <li class="font-medium text-coal">Избранное</li>
      </ol>
    </nav>

    <header class="mb-10">
      <h1 class="font-condensed text-3xl font-bold text-olive lg:text-[32px]">
        Избранное
      </h1>
      <p class="mt-2 font-montserrat text-sm text-coal/70">
        Товары, которые вы отметили сердечком.
      </p>
    </header>

    <p v-if="pending" class="font-montserrat text-coal/70">
      Загружаем товары…
    </p>
    <p v-else-if="!fav.productIds.length" class="rounded-xl border border-dashed border-graphite/25 bg-cream/60 p-10 text-center font-montserrat text-coal/70">
      Пока пусто. Загляните в
      <NuxtLink to="/catalog" class="font-semibold text-sand underline-offset-2 hover:text-olive hover:underline">
        каталог
      </NuxtLink>
      и добавьте понравившиеся позиции.
    </p>
    <div
      v-else
      class="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4"
    >
      <CatalogProductCard
        v-for="p in (products ?? [])"
        :key="p.id"
        :product="p"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import type { Product } from '~/types/api'

const fav = useFavoritesStore()

const idsKey = computed(() => fav.productIds.join(','))

const { data: products, pending } = await useAsyncData(
  () => `favorites-grid:${idsKey.value}`,
  async () => {
    const ids = fav.productIds
    if (!ids.length) return [] as Product[]
    const { getProduct } = usePublicApi()
    const list = await Promise.all(ids.map((id) => getProduct(id).catch(() => null)))
    return list.filter((p): p is Product => p != null)
  },
  { watch: [idsKey] },
)

useSeoMeta({
  title: 'Избранное',
  description: 'Список избранных товаров.',
})
</script>
