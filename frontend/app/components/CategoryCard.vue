<template>
  <article
    class="group flex h-full flex-col overflow-hidden rounded-lg border border-graphite/30 bg-cream shadow-card"
  >
    <NuxtLink
      :to="{ path: '/catalog', query: { category: category.slug } }"
      class="block aspect-square overflow-hidden bg-graphite/10"
    >
      <img
        v-if="img"
        :src="img"
        :alt="category.title"
        class="h-full w-full object-cover transition duration-500 group-hover:scale-105"
        loading="lazy"
        @error="onImgErr"
      >
      <div
        v-else
        class="flex h-full w-full items-center justify-center bg-gradient-to-br from-cream to-graphite/20 font-montserrat text-sm text-coal/60"
      >
        Категория
      </div>
    </NuxtLink>
    <div class="p-4">
      <NuxtLink
        :to="{ path: '/catalog', query: { category: category.slug } }"
        class="font-condensed text-xl text-coal transition hover:text-olive"
      >
        {{ category.title }}
      </NuxtLink>
    </div>
  </article>
</template>

<script setup lang="ts">
import type { Category } from '~/types/api'

const props = defineProps<{
  category: Category
}>()

const img = ref('')

watch(
  () => props.category.src_img,
  (v) => {
    img.value = v ? useMediaUrl(v) : ''
  },
  { immediate: true },
)

function onImgErr() {
  img.value = ''
}
</script>
