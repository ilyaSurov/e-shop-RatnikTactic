<template>
  <div class="mx-auto max-w-3xl px-[clamp(2.5rem,6vw,5rem)] pb-24 pt-6">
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
        <li>
          <NuxtLink to="/blog" class="text-sand transition hover:text-olive">
            Блог
          </NuxtLink>
        </li>
        <li aria-hidden="true" class="text-graphite">
          /
        </li>
        <li class="max-w-[min(100%,12rem)] truncate font-medium text-coal sm:max-w-none">
          {{ article?.title ?? 'Статья' }}
        </li>
      </ol>
    </nav>

    <div v-if="pending" class="py-24 text-center font-montserrat text-coal/70">
      Загрузка…
    </div>

    <article v-else-if="article">
      <header class="mb-8">
        <p
          v-if="formatDate(article.created_at)"
          class="mb-2 font-montserrat text-xs uppercase tracking-wide text-graphite"
        >
          {{ formatDate(article.created_at) }}
        </p>
        <h1 class="font-condensed text-3xl font-bold text-olive lg:text-[40px]">
          {{ article.title }}
        </h1>
      </header>

      <div
        class="relative mb-10 overflow-hidden rounded-2xl border border-graphite/15 bg-graphite/5 shadow-card ring-1 ring-black/5"
      >
        <div class="aspect-[21/9] min-h-[200px] w-full sm:aspect-[2/1] sm:min-h-[260px]">
          <img
            v-if="heroSrc"
            :src="heroSrc"
            :alt="article.title"
            class="h-full w-full object-cover"
            fetchpriority="high"
          >
          <div
            v-else
            class="flex h-full w-full items-center justify-center bg-gradient-to-br from-olive/30 via-graphite/20 to-cream"
          >
            <span class="font-condensed text-2xl text-white/90 drop-shadow-sm">Ратник Тактик</span>
          </div>
        </div>
        <div
          class="pointer-events-none absolute inset-0 rounded-2xl ring-1 ring-inset ring-white/10"
          aria-hidden="true"
        />
      </div>

      <div
        class="article-body font-montserrat text-base leading-relaxed text-coal/90"
        v-html="article.body_html"
      />
    </article>
  </div>
</template>

<script setup lang="ts">
import type { Article } from '~/types/api'
import { parseArticleSlugParam } from '~/utils/slug'

const route = useRoute()
const { getArticle } = usePublicApi()

const { data: article, pending } = await useAsyncData(
  () => `blog-article:${route.params.slug}`,
  async () => {
    const raw = route.params.slug
    const slug = typeof raw === 'string' ? raw : Array.isArray(raw) ? raw[0] : ''
    const id = parseArticleSlugParam(slug)
    if (!id) {
      throw createError({ statusCode: 404, statusMessage: 'Статья не найдена' })
    }
    try {
      return await getArticle(id)
    } catch (e: unknown) {
      const err = e as { statusCode?: number; status?: number; response?: { status?: number } }
      const status = err.statusCode ?? err.status ?? err.response?.status
      if (status === 404) {
        throw createError({ statusCode: 404, statusMessage: 'Статья не найдена' })
      }
      throw createError({ statusCode: 500, statusMessage: 'Не удалось загрузить статью' })
    }
  },
  { watch: [() => route.params.slug] },
)

const heroSrc = computed(() => {
  const src = article.value?.src_img
  return src ? useMediaUrl(src) : ''
})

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

const pageTitle = computed(() => article.value?.title ?? 'Статья')

useSeoMeta({
  title: pageTitle,
  description: computed(() => {
    const html = article.value?.body_html ?? ''
    const text = html.replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
    return text.slice(0, 160) || 'Материал блога Ратник Тактик'
  }),
})
</script>

<style scoped>
.article-body :deep(h1),
.article-body :deep(h2) {
  @apply mt-10 mb-3 font-condensed text-2xl font-bold text-olive first:mt-0;
}

.article-body :deep(h3) {
  @apply mt-8 mb-2 font-condensed text-xl font-bold text-coal;
}

.article-body :deep(p) {
  @apply mb-4;
}

.article-body :deep(ul),
.article-body :deep(ol) {
  @apply mb-4 space-y-2 pl-6;
}

.article-body :deep(ul) {
  @apply list-disc;
}

.article-body :deep(ol) {
  @apply list-decimal;
}

.article-body :deep(a) {
  @apply font-semibold text-sand underline-offset-2 hover:underline;
}

.article-body :deep(blockquote) {
  @apply my-6 border-l-4 border-sand pl-4 italic text-coal/80;
}

.article-body :deep(img) {
  @apply my-6 h-auto max-w-full rounded-lg border border-graphite/10;
}

.article-body :deep(table) {
  @apply my-6 w-full border-collapse overflow-hidden rounded-lg text-sm;
}

.article-body :deep(th),
.article-body :deep(td) {
  @apply border border-graphite/15 px-3 py-2 text-left;
}

.article-body :deep(th) {
  @apply bg-cream font-semibold text-coal;
}
</style>
