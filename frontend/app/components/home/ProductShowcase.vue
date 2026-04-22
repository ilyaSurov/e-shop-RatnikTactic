<template>
  <section
    class="mx-auto max-w-container px-[clamp(2.5rem,6vw,5rem)] py-16"
    aria-labelledby="home-catalog-title"
  >
    <h2 id="home-catalog-title" class="mb-10 font-condensed text-3xl font-bold text-olive lg:text-[32px]">
      Каталог товаров
    </h2>
    <div
      class="grid grid-cols-1 gap-10 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4"
    >
      <div
        v-for="p in items"
        :key="p.id"
        class="mx-auto w-full max-w-[360px] sm:max-w-none"
      >
        <CatalogProductCard :product="p" class="h-full" />
      </div>
    </div>
    <div class="mt-12 flex justify-center">
      <NuxtLink
        to="/catalog"
        class="inline-flex rounded-md bg-sand px-10 py-4 font-montserrat text-lg font-bold text-white shadow-card transition hover:brightness-95"
      >
        Весь каталог
      </NuxtLink>
    </div>
  </section>
</template>

<script setup lang="ts">
import type { Product } from '~/types/api'

defineProps<{
  items: Product[]
}>()
</script>
