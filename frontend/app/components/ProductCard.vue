<template>
  <article
    class="group flex h-full flex-col overflow-hidden rounded-lg border border-graphite/30 bg-cream shadow-card"
  >
    <NuxtLink :to="`/product/${product.id}`" class="block aspect-square overflow-hidden bg-graphite/10">
      <img
        v-if="img"
        :src="img"
        :alt="product.title"
        class="h-full w-full object-cover transition duration-500 group-hover:scale-105"
        loading="lazy"
        @error="onImgErr"
      >
      <div
        v-else
        class="flex h-full w-full items-center justify-center bg-gradient-to-br from-olive/30 to-graphite/20 font-montserrat text-sm text-coal/60"
      >
        Нет фото
      </div>
    </NuxtLink>
    <div class="flex flex-1 flex-col gap-3 p-4">
      <NuxtLink
        :to="`/product/${product.id}`"
        class="line-clamp-2 min-h-[3rem] font-condensed text-xl text-coal transition hover:text-olive"
      >
        {{ product.title }}
      </NuxtLink>
      <p class="font-condensed text-xl font-bold text-sand">
        {{ formatPriceRub(product.price) }}
      </p>
      <button
        v-if="showCart"
        type="button"
        class="mt-auto rounded-md bg-sand px-4 py-2 font-montserrat text-sm font-bold text-white transition hover:brightness-95"
        @click="emit('add-to-cart', product.id)"
      >
        В корзину
      </button>
    </div>
  </article>
</template>

<script setup lang="ts">
import type { Product } from '~/types/api'
import { formatPriceRub } from '~/utils/format'

const props = defineProps<{
  product: Product
  showCart?: boolean
}>()

const emit = defineEmits<{
  'add-to-cart': [id: number]
}>()

const showCart = computed(() => props.showCart !== false)

const img = ref('')

watch(
  () => props.product.src_main_img,
  (v) => {
    img.value = v ? useMediaUrl(v) : ''
  },
  { immediate: true },
)

function onImgErr() {
  img.value = ''
}
</script>
