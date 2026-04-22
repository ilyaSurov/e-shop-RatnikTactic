<template>
  <div class="mx-auto max-w-container px-[clamp(2.5rem,6vw,5rem)] pb-20 pt-6">
    <nav class="mb-6 text-sm font-montserrat text-coal/80" aria-label="Хлебные крошки">
      <ol class="flex flex-wrap items-center gap-2">
        <li>
          <NuxtLink to="/" class="text-sand transition hover:text-olive">
            Главная
          </NuxtLink>
        </li>
        <li aria-hidden="true" class="text-graphite">
          /
        </li>
        <li class="font-medium text-coal">
          Блог
        </li>
      </ol>
    </nav>

    <header class="mb-10 max-w-2xl">
      <h1 class="font-condensed text-3xl font-bold text-olive lg:text-[40px]">
        Блог
      </h1>
      <p class="mt-3 font-montserrat text-coal/80">
        Материалы об экипировке, уходе за снаряжением и практических советах — выберите статью ниже.
      </p>
    </header>

    <div v-if="pending" class="py-20 text-center font-montserrat text-coal/70">
      Загрузка статей…
    </div>

    <div
      v-else-if="list.length"
      class="grid grid-cols-1 gap-8 md:grid-cols-2 md:gap-10"
    >
      <NuxtLink
        v-for="a in list"
        :key="a.id"
        :to="articlePath(a.id, a.title)"
        class="group flex flex-col overflow-hidden rounded-2xl bg-white/90 shadow-card ring-1 ring-graphite/20 transition hover:-translate-y-0.5 hover:ring-2 hover:ring-sand focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-sand"
      >
        <div class="relative aspect-[16/9] w-full shrink-0 overflow-hidden bg-graphite/10">
          <img
            v-if="coverUrl(a.src_img)"
            :src="coverUrl(a.src_img)!"
            :alt="a.title"
            class="h-full w-full object-cover transition duration-500 group-hover:scale-105"
            loading="lazy"
          >
          <div
            v-else
            class="flex h-full w-full items-center justify-center bg-gradient-to-br from-olive/35 to-graphite/25"
          >
            <span class="font-condensed text-xl text-cream/90">Ратник</span>
          </div>
          <div
            class="pointer-events-none absolute inset-0 bg-gradient-to-t from-coal/85 via-coal/35 to-transparent opacity-90"
          />
          <div class="absolute inset-x-0 bottom-0 p-5 pt-14">
            <h2 class="line-clamp-2 font-condensed text-xl font-bold leading-snug text-cream sm:text-2xl">
              {{ a.title }}
            </h2>
            <p
              v-if="formatDate(a.created_at)"
              class="mt-2 font-montserrat text-xs text-cream/80"
            >
              {{ formatDate(a.created_at) }}
            </p>
          </div>
        </div>
        <div class="flex flex-1 flex-col justify-end p-5 pt-4">
          <span class="inline-flex items-center gap-1 font-montserrat text-sm font-semibold text-sand">
            Читать
            <IconsIconChevronRight class="h-4 w-4 transition group-hover:translate-x-0.5" />
          </span>
        </div>
      </NuxtLink>
    </div>

    <div
      v-else
      class="rounded-2xl border border-dashed border-graphite/25 bg-white/60 px-6 py-16 text-center"
    >
      <p class="font-montserrat text-coal/75">
        Пока нет опубликованных статей. Загляните позже или откройте
        <NuxtLink to="/catalog" class="font-semibold text-sand underline-offset-2 hover:underline">каталог</NuxtLink>.
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { articlePath } from '~/utils/slug'

useSeoMeta({
  title: 'Блог',
  description: 'Статьи магазина Ратник Тактик: экипировка, советы и обзоры.',
})

const { data: list, pending } = await usePublicArticles()

function coverUrl(src?: string) {
  return src ? useMediaUrl(src) : ''
}

function formatDate(iso: string) {
  if (!iso) return ''
  try {
    return new Intl.DateTimeFormat('ru-RU', {
      day: 'numeric',
      month: 'long',
      year: 'numeric',
    }).format(new Date(iso))
  } catch {
    return ''
  }
}
</script>
