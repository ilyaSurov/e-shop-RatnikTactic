<template>
  <section
    class="mx-auto max-w-container px-[clamp(2.5rem,6vw,5rem)] py-16"
    aria-labelledby="home-hits-title"
  >
    <h2 id="home-hits-title" class="mb-10 font-condensed text-3xl font-bold text-olive lg:text-[32px]">
      Хиты продаж
    </h2>
    <div v-if="items.length" class="flex items-center gap-3 sm:gap-4">
      <button
        type="button"
        class="slider-nav-btn"
        aria-label="Прокрутить назад"
        @click="scrollBy(-1)"
      >
        <IconsIconChevronLeft class="h-7 w-7" />
      </button>
      <div
        ref="scroller"
        class="min-w-0 flex-1 snap-x snap-mandatory overflow-x-auto pb-2 scrollbar-thin"
        style="scroll-behavior: smooth"
      >
        <div class="flex gap-6">
          <div
            v-for="p in items"
            :key="p.id"
            class="min-w-[280px] max-w-[360px] flex-[0_0_85%] snap-start sm:flex-[0_0_48%] lg:flex-[0_0_32%] xl:flex-[0_0_24%]"
          >
            <CatalogProductCard :product="p" class="h-full" />
          </div>
        </div>
      </div>
      <button
        type="button"
        class="slider-nav-btn"
        aria-label="Прокрутить вперёд"
        @click="scrollBy(1)"
      >
        <IconsIconChevronRight class="h-7 w-7" />
      </button>
    </div>
    <div class="mt-10 flex justify-center">
      <NuxtLink
        to="/catalog"
        class="inline-flex rounded-md bg-sand px-10 py-4 font-montserrat text-lg font-bold text-white shadow-card transition hover:brightness-95"
      >
        В каталог
      </NuxtLink>
    </div>
  </section>
</template>

<script setup lang="ts">
import type { Product } from '~/types/api'

defineProps<{
  items: Product[]
}>()

const scroller = ref<HTMLElement | null>(null)
let autoTimer: ReturnType<typeof setInterval> | null = null

function scrollBy(dir: number) {
  const el = scroller.value
  if (!el) return
  const track = el.querySelector<HTMLElement>(':scope > div')
  const card = track?.querySelector<HTMLElement>(':scope > div')
  const w = card?.offsetWidth ?? 300
  const gap = 24
  el.scrollBy({ left: dir * (w + gap), behavior: 'smooth' })
}

onMounted(() => {
  autoTimer = setInterval(() => scrollBy(1), 5000)
})

onUnmounted(() => {
  if (autoTimer) clearInterval(autoTimer)
})
</script>

<style scoped>
.scrollbar-thin {
  scrollbar-color: #c9a87c #f7f6f3;
  scrollbar-width: thin;
}

.slider-nav-btn {
  @apply flex h-11 w-11 shrink-0 items-center justify-center rounded-full border-2 border-olive bg-olive text-cream shadow-lg transition sm:h-12 sm:w-12;
}
.slider-nav-btn:hover {
  @apply border-sand bg-sand text-white shadow-xl;
}
.slider-nav-btn:focus-visible {
  @apply outline outline-2 outline-offset-2 outline-sand;
}
</style>
