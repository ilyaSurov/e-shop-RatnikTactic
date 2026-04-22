<template>
  <section
    class="border-t border-graphite/40 bg-cream py-16"
    aria-labelledby="home-blog-title"
  >
    <div class="mx-auto max-w-container px-[clamp(2.5rem,6vw,5rem)]">
      <h2 id="home-blog-title" class="mb-10 font-condensed text-3xl font-bold text-olive lg:text-[32px]">
        Блог
      </h2>

      <div
        v-if="items.length"
        class="grid grid-cols-1 gap-8 md:grid-cols-3 md:gap-10"
      >
        <NuxtLink
          v-for="a in items"
          :key="a.id"
          :to="articlePath(a.id, a.title)"
          class="group block overflow-hidden rounded-lg bg-cream shadow-card ring-1 ring-graphite/25 transition hover:ring-2 hover:ring-sand focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-sand"
        >
          <div class="relative aspect-[16/9] w-full overflow-hidden bg-graphite/15 md:aspect-[2/1]">
            <img
              v-if="coverUrl(a.src_img)"
              :src="coverUrl(a.src_img)!"
              :alt="a.title"
              class="h-full w-full object-cover transition duration-500 group-hover:scale-105"
              loading="lazy"
            >
            <div
              v-else
              class="flex h-full w-full items-center justify-center bg-gradient-to-br from-olive/40 to-graphite/30"
            >
              <span class="font-montserrat text-sm text-cream/90">Статья</span>
            </div>
            <div
              class="pointer-events-none absolute inset-0 bg-gradient-to-t from-coal/90 via-coal/40 to-transparent"
            />
            <div class="absolute inset-x-0 bottom-0 p-4 pt-12 sm:p-5 sm:pt-14">
              <p
                class="line-clamp-2 font-condensed text-lg font-bold leading-snug text-cream drop-shadow-sm sm:text-xl md:text-2xl"
              >
                {{ a.title }}
              </p>
            </div>
          </div>
        </NuxtLink>
      </div>

      <p
        v-else
        class="mb-8 font-montserrat text-coal/70"
      >
        Пока нет опубликованных статей — загляните позже или откройте раздел блога.
      </p>

      <div class="mt-10 flex justify-center">
        <NuxtLink
          to="/blog"
          class="inline-flex rounded-md bg-sand px-10 py-4 font-montserrat text-lg font-bold text-white shadow-card transition hover:brightness-95"
        >
          Все статьи
        </NuxtLink>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import type { ArticleSummary } from '~/types/api'
import { articlePath } from '~/utils/slug'

defineProps<{
  items: ArticleSummary[]
}>()

function coverUrl(src?: string) {
  return src ? useMediaUrl(src) : ''
}
</script>
