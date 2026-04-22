<template>
  <article
    class="flex h-full flex-col overflow-hidden rounded-lg border border-graphite/25 bg-cream shadow-card"
  >
    <div class="relative">
      <NuxtLink :to="`/product/${product.id}`" class="block aspect-square overflow-hidden bg-graphite/10">
        <img
          v-if="img"
          :src="img"
          :alt="product.title"
          class="h-full w-full object-cover transition duration-500 hover:scale-105"
          loading="lazy"
          @error="onImgErr"
        >
        <div
          v-else
          class="flex h-full w-full items-center justify-center bg-gradient-to-br from-olive/25 to-graphite/15 font-montserrat text-sm text-coal/50"
        >
          Нет фото
        </div>
      </NuxtLink>
      <button
        type="button"
        class="absolute left-2 top-2 flex h-10 w-10 items-center justify-center rounded-full bg-cream/95 text-olive shadow-md ring-1 ring-graphite/15 transition hover:bg-white hover:text-red-600"
        :class="fav.has(product.id) ? 'text-red-600' : ''"
        :aria-pressed="fav.has(product.id)"
        aria-label="Избранное"
        @click.prevent="onToggleFav"
      >
        <IconsIconHeart class="h-6 w-6" />
      </button>
    </div>

    <div class="flex flex-1 flex-col gap-2 p-4">
      <NuxtLink
        :to="`/product/${product.id}`"
        class="line-clamp-2 min-h-[2.75rem] font-condensed text-lg font-semibold text-coal transition hover:text-olive"
      >
        {{ product.title }}
      </NuxtLink>
      <p class="line-clamp-3 flex-1 font-montserrat text-sm leading-relaxed text-coal/75">
        {{ excerpt(product.description, 140) || 'Описание появится позже.' }}
      </p>
      <p class="font-condensed text-xl font-bold text-sand">
        {{ formatPriceRub(product.price) }}
      </p>

      <div v-if="product.stock <= 0" class="font-montserrat text-sm font-medium text-graphite">
        Нет в наличии
      </div>
      <div v-else-if="cart.qty(product.id) <= 0" class="mt-auto">
        <button
          type="button"
          class="w-full rounded-md bg-sand py-2.5 font-montserrat text-sm font-bold text-white shadow-sm transition hover:brightness-95"
          @click="onAdd"
        >
          В корзину
        </button>
      </div>
      <div v-else class="mt-auto flex items-center gap-2">
        <div class="flex flex-1 items-center justify-center gap-1 rounded-md border border-graphite/30 bg-white py-1">
          <button
            type="button"
            class="flex h-9 w-9 items-center justify-center rounded font-montserrat text-lg text-olive transition hover:bg-graphite/10"
            aria-label="Уменьшить"
            @click="onDec"
          >
            −
          </button>
          <span class="min-w-[2rem] text-center font-montserrat text-sm font-semibold text-coal">
            {{ cart.qty(product.id) }}
          </span>
          <button
            type="button"
            class="flex h-9 w-9 items-center justify-center rounded font-montserrat text-lg text-olive transition hover:bg-graphite/10"
            aria-label="Увеличить"
            :disabled="cart.qty(product.id) >= product.stock"
            @click="onInc"
          >
            +
          </button>
        </div>
        <button
          type="button"
          class="rounded-md border border-red-200 bg-red-50 px-3 py-2 font-montserrat text-xs font-semibold text-red-700 transition hover:bg-red-100"
          @click="onRemove"
        >
          Убрать
        </button>
      </div>
    </div>
  </article>
</template>

<script setup lang="ts">
import type { Product } from '~/types/api'
import { excerpt, formatPriceRub } from '~/utils/format'

const props = defineProps<{
  product: Product
}>()

const cart = useCartStore()
const fav = useFavoritesStore()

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

async function onAdd() {
  await cart.addOne(props.product.id)
}

async function onInc() {
  await cart.increment(props.product.id, props.product.stock)
}

async function onDec() {
  await cart.decrement(props.product.id)
}

async function onRemove() {
  await cart.setQuantity(props.product.id, 0)
}

async function onToggleFav() {
  await fav.toggle(props.product.id)
}
</script>
