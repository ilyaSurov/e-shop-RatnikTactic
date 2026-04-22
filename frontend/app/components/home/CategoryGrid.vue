<template>
  <section
    class="mx-auto max-w-container px-[clamp(2.5rem,6vw,5rem)] py-16"
    aria-labelledby="home-categories-title"
  >
    <h2 id="home-categories-title" class="mb-10 font-condensed text-3xl font-bold text-olive lg:text-[32px]">
      Категории
    </h2>
    <div
      class="grid grid-cols-1 gap-10 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4"
    >
      <div
        v-for="cat in items"
        :key="cat.id"
        class="mx-auto w-full max-w-[320px] sm:max-w-none"
        style="min-height: 400px"
      >
        <CategoryCard :category="cat" class="h-full min-h-[400px]" />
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
import type { Category } from '~/types/api'

defineProps<{
  items: Category[]
}>()
</script>
