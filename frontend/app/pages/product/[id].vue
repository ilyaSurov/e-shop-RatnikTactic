<template>
  <div class="mx-auto max-w-container px-[clamp(2.5rem,6vw,5rem)] pb-20 pt-6">
    <nav class="mb-8 text-sm font-montserrat text-coal/80" aria-label="Хлебные крошки">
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
          <NuxtLink
            :to="catalogLink"
            class="text-sand transition hover:text-olive"
          >
            Каталог
          </NuxtLink>
        </li>
        <template v-if="category">
          <li aria-hidden="true" class="text-graphite">
            /
          </li>
          <li>
            <NuxtLink
              :to="{ path: '/catalog', query: { category: category.slug } }"
              class="text-sand transition hover:text-olive"
            >
              {{ category.title }}
            </NuxtLink>
          </li>
        </template>
        <li aria-hidden="true" class="text-graphite">
          /
        </li>
        <li class="font-medium text-coal">
          {{ product?.title ?? 'Товар' }}
        </li>
      </ol>
    </nav>

    <div v-if="pending" class="py-24 text-center font-montserrat text-coal/70">
      Загрузка…
    </div>

    <template v-else-if="product">
      <!-- Верх: галерея | инфо -->
      <div class="grid gap-10 lg:grid-cols-2 lg:gap-12 lg:items-start">
        <ProductGallery :slides="gallerySlides" :alt="product.title" :autoplay-ms="5500" />

        <div class="flex flex-col gap-6">
          <div>
            <p class="font-montserrat text-xs uppercase tracking-wide text-graphite">
              Артикул · {{ product.article }}
              <span v-if="product.sku" class="text-coal/60"> · SKU {{ product.sku }}</span>
            </p>
            <h1 class="mt-2 font-condensed text-3xl font-bold text-olive lg:text-[32px]">
              {{ product.title }}
            </h1>
          </div>

          <div class="flex flex-wrap items-center gap-3 font-montserrat text-sm">
            <span class="text-graphite">Категория:</span>
            <NuxtLink
              v-if="category"
              :to="{ path: '/catalog', query: { category: category.slug } }"
              class="font-semibold text-sand underline-offset-2 transition hover:text-olive hover:underline"
            >
              {{ category.title }}
            </NuxtLink>
            <span v-else class="text-coal/60">—</span>
          </div>

          <div class="flex flex-wrap items-center gap-4">
            <span class="font-montserrat text-sm text-graphite">Бренд:</span>
            <div class="flex items-center gap-3">
              <img
                v-if="brandImg"
                :src="brandImg"
                :alt="brand?.title ?? ''"
                class="h-10 w-auto max-w-[140px] object-contain"
                loading="lazy"
              >
              <span class="font-condensed text-lg font-semibold text-coal">
                {{ brand?.title ?? '—' }}
              </span>
            </div>
          </div>

          <div class="flex flex-wrap items-baseline gap-6 border-y border-graphite/15 py-4">
            <div>
              <p class="font-montserrat text-xs uppercase tracking-wide text-graphite">
                Цена
              </p>
              <p class="mt-1 font-condensed text-3xl font-bold text-sand">
                {{ formatPriceRub(product.price) }}
              </p>
            </div>
            <div>
              <p class="font-montserrat text-xs uppercase tracking-wide text-graphite">
                На складе
              </p>
              <p
                class="mt-1 font-montserrat text-lg font-semibold"
                :class="product.stock > 0 ? 'text-olive' : 'text-graphite'"
              >
                {{ product.stock > 0 ? `${product.stock} шт.` : 'Нет в наличии' }}
              </p>
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-3">
            <button
              type="button"
              class="inline-flex items-center justify-center gap-2 rounded-full border-2 border-graphite/20 bg-cream px-4 py-3 font-montserrat text-sm font-semibold text-olive shadow-sm transition hover:border-sand hover:bg-white"
              :class="fav.has(product.id) ? 'border-red-200 bg-red-50 text-red-700' : ''"
              :aria-pressed="fav.has(product.id)"
              @click="onToggleFav"
            >
              <IconsIconHeart class="h-6 w-6 shrink-0" />
              {{ fav.has(product.id) ? 'В избранном' : 'В избранное' }}
            </button>

            <template v-if="product.stock <= 0">
              <span class="font-montserrat text-sm text-graphite">Нет в наличии</span>
            </template>
            <template v-else-if="cart.qty(product.id) <= 0">
              <button
                type="button"
                class="inline-flex min-h-[48px] min-w-[200px] items-center justify-center rounded-md bg-sand px-6 font-montserrat text-sm font-bold text-white shadow-sm transition hover:brightness-95"
                @click="onAddCart"
              >
                В корзину
              </button>
            </template>
            <div v-else class="flex flex-wrap items-center gap-2">
              <div class="flex items-center gap-1 rounded-md border border-graphite/30 bg-white px-2 py-1">
                <button
                  type="button"
                  class="flex h-10 w-10 items-center justify-center rounded font-montserrat text-xl text-olive transition hover:bg-graphite/10"
                  aria-label="Уменьшить"
                  @click="onDecCart"
                >
                  −
                </button>
                <span class="min-w-[2.5rem] text-center font-montserrat text-sm font-semibold text-coal">
                  {{ cart.qty(product.id) }}
                </span>
                <button
                  type="button"
                  class="flex h-10 w-10 items-center justify-center rounded font-montserrat text-xl text-olive transition hover:bg-graphite/10"
                  aria-label="Увеличить"
                  :disabled="cart.qty(product.id) >= product.stock"
                  @click="onIncCart"
                >
                  +
                </button>
              </div>
              <button
                type="button"
                class="rounded-md border border-red-200 bg-red-50 px-4 py-2 font-montserrat text-xs font-semibold text-red-700 transition hover:bg-red-100"
                @click="onRemoveCart"
              >
                Убрать из корзины
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Низ: описание | характеристики -->
      <div class="mt-14 grid gap-10 lg:grid-cols-2 lg:gap-12">
        <section aria-labelledby="product-desc">
          <h2 id="product-desc" class="mb-4 font-condensed text-xl font-bold text-olive">
            Описание
          </h2>
          <div
            class="rounded-xl border border-graphite/10 bg-white/80 p-6 font-montserrat text-sm leading-relaxed text-coal/90 shadow-sm"
          >
            <p v-if="product.description?.trim()" class="whitespace-pre-wrap">
              {{ product.description.trim() }}
            </p>
            <p v-else class="text-coal/50">
              Описание появится позже.
            </p>
          </div>
        </section>

        <section aria-labelledby="product-specs">
          <h2 id="product-specs" class="mb-4 font-condensed text-xl font-bold text-olive">
            Характеристики
          </h2>
          <div
            v-if="specRows.length"
            class="overflow-hidden rounded-xl border border-graphite/10 bg-white/80 shadow-sm"
          >
            <table class="w-full border-collapse font-montserrat text-sm">
              <tbody>
                <tr
                  v-for="(row, idx) in specRows"
                  :key="row.id"
                  class="border-b border-graphite/10 last:border-0"
                  :class="idx % 2 === 0 ? 'bg-cream/40' : 'bg-white'"
                >
                  <th scope="row" class="w-[42%] px-4 py-3 text-left font-semibold text-coal">
                    {{ row.title }}
                  </th>
                  <td class="px-4 py-3 text-coal/85">
                    {{ row.value }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <p v-else class="rounded-xl border border-dashed border-graphite/20 bg-cream/50 p-6 font-montserrat text-sm text-coal/55">
            Характеристики не указаны.
          </p>
        </section>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import type { Category, Product, ProductCharacteristicRow, ProductImageRow } from '~/types/api'
import { formatPriceRub } from '~/utils/format'

const route = useRoute()
const cart = useCartStore()
const fav = useFavoritesStore()

const { getProduct, getProductImages, getCategories, getBrands } = usePublicApi()

function galleryPaths(main?: string | null, extra: ProductImageRow[] = []): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  const push = (path?: string | null) => {
    const u = path ? useMediaUrl(path) : ''
    if (!u || seen.has(u)) return
    seen.add(u)
    out.push(u)
  }
  push(main)
  for (const im of extra) push(im.src)
  return out
}

const { data, pending } = await useAsyncData(
  () => `product-detail:${route.params.id}`,
  async () => {
    const raw = route.params.id
    const id = typeof raw === 'string' ? Number(raw) : Number(Array.isArray(raw) ? raw[0] : raw)
    if (!Number.isFinite(id) || id < 1) {
      throw createError({ statusCode: 404, statusMessage: 'Товар не найден' })
    }
    try {
      const [product, extraImages, categories, brands] = await Promise.all([
        getProduct(id),
        getProductImages(id).catch(() => [] as ProductImageRow[]),
        getCategories(),
        getBrands(),
      ])
      return { product, extraImages, categories, brands }
    } catch (e: unknown) {
      const err = e as { statusCode?: number; status?: number; response?: { status?: number } }
      const status = err.statusCode ?? err.status ?? err.response?.status
      if (status === 404) {
        throw createError({ statusCode: 404, statusMessage: 'Товар не найден' })
      }
      throw e
    }
  },
  { watch: [() => route.params.id] },
)

const product = computed(() => data.value?.product)
const categories = computed(() => data.value?.categories ?? [])
const brands = computed(() => data.value?.brands ?? [])

const category = computed((): Category | undefined => {
  const p = product.value
  if (!p) return undefined
  return categories.value.find((c) => c.id === p.category_id)
})

const brand = computed(() => {
  const p = product.value
  if (!p) return undefined
  return brands.value.find((b) => b.id === p.brand_id)
})

const brandImg = computed(() => {
  const src = brand.value?.src_img
  return src ? useMediaUrl(src) : ''
})

const catalogLink = computed(() => {
  const cat = category.value
  if (!cat) return '/catalog'
  return { path: '/catalog', query: { category: cat.slug } }
})

const gallerySlides = computed(() => {
  const p = product.value
  if (!p) return []
  const extra = data.value?.extraImages ?? []
  return galleryPaths(p.src_main_img, extra)
})

const specRows = computed((): ProductCharacteristicRow[] => {
  const list = product.value?.characteristics ?? []
  return [...list].sort((a, b) => a.title.localeCompare(b.title, 'ru'))
})

async function onAddCart() {
  const p = product.value
  if (p) await cart.addOne(p.id)
}

async function onIncCart() {
  const p = product.value
  if (p) await cart.increment(p.id, p.stock)
}

async function onDecCart() {
  const p = product.value
  if (p) await cart.decrement(p.id)
}

async function onRemoveCart() {
  const p = product.value
  if (p) await cart.setQuantity(p.id, 0)
}

async function onToggleFav() {
  const p = product.value
  if (p) await fav.toggle(p.id)
}

const pageTitle = computed(() => (product.value ? product.value.title : 'Товар'))

useSeoMeta({
  title: pageTitle,
  description: computed(() => product.value?.description?.slice(0, 160) ?? 'Карточка товара'),
})
</script>
