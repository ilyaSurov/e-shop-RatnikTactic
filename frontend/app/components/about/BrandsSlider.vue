<template>
  <section
    v-if="items.length"
    class="border-t border-graphite/15 pt-14"
    aria-labelledby="about-brands-title"
  >
    <h2 id="about-brands-title" class="mb-8 font-condensed text-2xl font-bold text-olive md:text-[28px]">
      Бренды на полках
    </h2>
    <div class="relative">
      <button
        type="button"
        class="slider-nav-btn absolute left-0 top-1/2 z-[1] hidden -translate-y-1/2 md:flex"
        aria-label="Прокрутить бренды назад"
        @click="scrollBy(-1)"
      >
        <IconsIconChevronLeft class="h-6 w-6" />
      </button>
      <div
        ref="scroller"
        class="scrollbar-thin flex gap-8 overflow-x-auto pb-4 pt-2 md:mx-14"
        style="scroll-behavior: smooth"
      >
        <div
          v-for="b in items"
          :key="b.id"
          class="flex min-w-[140px] max-w-[180px] shrink-0 snap-start flex-col items-center gap-3 rounded-xl border border-graphite/15 bg-white/90 p-5 shadow-sm ring-1 ring-graphite/10 transition hover:border-sand/40 hover:shadow-card"
        >
          <div class="flex h-24 w-full items-center justify-center">
            <img
              v-if="logoSrc(b.src_img)"
              :src="logoSrc(b.src_img)!"
              :alt="b.title"
              class="max-h-full max-w-full object-contain"
              loading="lazy"
            >
            <span v-else class="font-condensed text-lg text-graphite">{{ b.title }}</span>
          </div>
          <span class="text-center font-montserrat text-xs font-semibold uppercase tracking-wide text-coal">
            {{ b.title }}
          </span>
        </div>
      </div>
      <button
        type="button"
        class="slider-nav-btn absolute right-0 top-1/2 z-[1] hidden -translate-y-1/2 md:flex"
        aria-label="Прокрутить бренды вперёд"
        @click="scrollBy(1)"
      >
        <IconsIconChevronRight class="h-6 w-6" />
      </button>
    </div>
    <p class="mt-6 font-montserrat text-sm text-coal/65">
      Ассортимент обновляется — если не нашли бренд, напишите в
      <NuxtLink to="/contacts" class="font-semibold text-sand underline-offset-2 hover:underline">контакты</NuxtLink>.
    </p>
  </section>
</template>

<script setup lang="ts">
import type { Brand } from '~/types/api'

defineProps<{
  items: Brand[]
}>()

const scroller = ref<HTMLElement | null>(null)

function logoSrc(src?: string) {
  return src ? useMediaUrl(src) : ''
}

function scrollBy(dir: number) {
  const el = scroller.value
  if (!el) return
  const card = el.querySelector<HTMLElement>(':scope > div')
  const w = card?.offsetWidth ?? 160
  el.scrollBy({ left: dir * (w + 32), behavior: 'smooth' })
}
</script>

<style scoped>
.scrollbar-thin {
  scrollbar-color: #c9a87c #f7f6f3;
  scrollbar-width: thin;
}

.slider-nav-btn {
  @apply flex h-10 w-10 shrink-0 items-center justify-center rounded-full border-2 border-olive bg-olive text-cream shadow-md transition;
}
.slider-nav-btn:hover {
  @apply border-sand bg-sand text-white shadow-lg;
}
.slider-nav-btn:focus-visible {
  @apply outline outline-2 outline-offset-2 outline-sand;
}
</style>
