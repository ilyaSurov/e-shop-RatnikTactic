<template>
  <div class="mx-auto max-w-container px-[clamp(2.5rem,6vw,5rem)] pb-16 pt-6">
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
          <NuxtLink to="/catalog" class="text-sand transition hover:text-olive">
            Каталог
          </NuxtLink>
        </li>
        <template v-for="(c, i) in breadcrumbChain" :key="c.id">
          <li aria-hidden="true" class="text-graphite">
            /
          </li>
          <li>
            <NuxtLink
              v-if="i < breadcrumbChain.length - 1"
              :to="{ path: '/catalog', query: { category: c.slug } }"
              class="text-sand transition hover:text-olive"
            >
              {{ c.title }}
            </NuxtLink>
            <span v-else class="font-medium text-coal">{{ c.title }}</span>
          </li>
        </template>
      </ol>
    </nav>

    <header class="mb-8">
      <h1 class="font-condensed text-3xl font-bold text-olive lg:text-[32px]">
        Каталог
        <template v-if="activeCategory">
          <span class="font-normal text-graphite"> — {{ activeCategory.title }}</span>
        </template>
      </h1>
      <p v-if="searchQ" class="mt-2 font-montserrat text-sm text-coal/70">
        Поиск: «{{ searchQ }}»
      </p>
    </header>

    <section v-if="navCategories.length" class="mb-12" aria-labelledby="catalog-nav-cats">
      <h2 id="catalog-nav-cats" class="mb-4 font-condensed text-xl font-bold text-olive">
        Навигация по категориям
      </h2>
      <div class="grid grid-cols-2 gap-4 md:grid-cols-3 lg:grid-cols-4">
        <CatalogCategoryTile v-for="c in navCategories" :key="c.id" :category="c" />
      </div>
    </section>

    <div class="flex flex-col gap-10 lg:flex-row lg:items-start">
      <aside
        class="w-full shrink-0 rounded-lg border border-graphite/15 bg-white/70 p-4 shadow-sm lg:w-56"
        aria-label="Сортировка"
      >
        <h2 class="mb-3 font-condensed text-lg font-bold text-olive">
          Сортировка
        </h2>
        <fieldset class="space-y-2 font-montserrat text-sm text-coal">
          <label
            v-for="opt in sortOptions"
            :key="opt.value"
            class="flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 transition hover:bg-cream"
          >
            <input
              v-model="sortProxy"
              type="radio"
              name="catalog-sort"
              :value="opt.value"
              class="text-sand focus:ring-sand"
            >
            <span>{{ opt.label }}</span>
          </label>
        </fieldset>
      </aside>

      <div class="min-w-0 flex-1">
        <h2 class="mb-6 font-condensed text-xl font-bold text-olive">
          Товары
          <span v-if="pending" class="ml-2 text-sm font-normal text-graphite">загрузка…</span>
        </h2>
        <p v-if="pending" class="font-montserrat text-coal/70">
          Загружаем товары…
        </p>
        <p v-else-if="!displayProducts.length" class="font-montserrat text-coal/70">
          В этой категории пока нет товаров. Выберите другую категорию или сбросьте фильтр.
        </p>
        <div
          v-else
          class="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-2 xl:grid-cols-3 2xl:grid-cols-4"
        >
          <CatalogProductCard v-for="p in displayProducts" :key="p.id" :product="p" />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { Category, Product } from '~/types/api'
import { categoryAncestors, categoryBySlug, childCategories } from '~/utils/catalog'

const route = useRoute()
const router = useRouter()
const { getProducts } = usePublicApi()

const { data: categories } = await useCatalogPageCategories()

const sortOptions = [
  { value: 'new', label: 'Сначала новые' },
  { value: 'price_asc', label: 'Дешевле' },
  { value: 'price_desc', label: 'Дороже' },
  { value: 'title', label: 'По названию' },
] as const

const categorySlug = computed(() => {
  const c = route.query.category
  if (typeof c === 'string') return c
  if (Array.isArray(c) && c[0]) return c[0]
  return ''
})

const searchQ = computed(() => {
  const q = route.query.q
  if (typeof q === 'string') return q.trim()
  if (Array.isArray(q) && q[0]) return String(q[0]).trim()
  return ''
})

const sortFromRoute = computed(() => {
  const s = route.query.sort
  const v = typeof s === 'string' ? s : Array.isArray(s) ? s[0] : ''
  if (v && ['new', 'price_asc', 'price_desc', 'title'].includes(v)) return v
  return 'new'
})

const sortProxy = computed({
  get: () => sortFromRoute.value,
  set: (v: string) => {
    router.replace({
      path: route.path,
      query: { ...route.query, sort: v === 'new' ? undefined : v },
    })
  },
})

const allCategories = computed(() => categories.value ?? [])

const activeCategory = computed(() => {
  const slug = categorySlug.value
  if (!slug) return undefined
  return categoryBySlug(allCategories.value, slug)
})

const breadcrumbChain = computed(() => {
  const cat = activeCategory.value
  if (!cat) return []
  return categoryAncestors(allCategories.value, cat)
})

/** Карточки навигации: корни или подкатегории текущей. */
const navCategories = computed(() => {
  const all = allCategories.value
  const cat = activeCategory.value
  if (!cat) {
    return childCategories(all, null)
  }
  const kids = childCategories(all, cat.id)
  if (kids.length) return kids
  return []
})

// Динамический ключ + watch: при смене query экземпляр страницы переиспользуется.
// useAsyncData кладёт результат в payload — при гидрации не сбрасывается в пустой ref (как с голым ref()).
const { data: products, pending } = await useAsyncData(
  () => `catalog-products:${route.fullPath}`,
  async () => {
    try {
      return await getProducts({
        limit: 120,
        offset: 0,
        category: categorySlug.value || undefined,
        q: searchQ.value || undefined,
        sort: sortFromRoute.value,
      })
    } catch {
      return [] as Product[]
    }
  },
  { watch: [() => route.fullPath] },
)

const displayProducts = computed(() => products.value ?? [])

const pageTitle = computed(() => {
  const cat = activeCategory.value
  const q = searchQ.value
  if (cat && q) return `Каталог — ${cat.title} — поиск`
  if (cat) return `Каталог — ${cat.title}`
  if (q) return 'Каталог — поиск'
  return 'Каталог'
})

useSeoMeta({
  title: pageTitle,
  description: 'Каталог тактического снаряжения: категории, фильтры, корзина.',
})
</script>
