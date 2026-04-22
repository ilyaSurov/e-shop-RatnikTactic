<template>
  <NuxtLink
    :to="{ path: '/catalog', query: { category: category.slug } }"
    class="group relative block aspect-[4/3] overflow-hidden rounded-lg border border-graphite/20 bg-graphite/10 shadow-card ring-1 ring-graphite/10 transition hover:ring-2 hover:ring-sand focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-sand"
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
      class="flex h-full w-full items-center justify-center bg-gradient-to-br from-olive/35 to-graphite/25"
    >
      <span class="font-montserrat text-sm text-cream/90">{{ category.title }}</span>
    </div>
    <div
      class="pointer-events-none absolute inset-x-0 top-0 bg-gradient-to-b from-coal/85 via-coal/35 to-transparent px-3 pb-10 pt-3"
    >
      <span class="line-clamp-2 font-condensed text-base font-bold text-cream drop-shadow sm:text-lg">
        {{ category.title }}
      </span>
    </div>
  </NuxtLink>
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
