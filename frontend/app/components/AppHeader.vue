<template>
  <header
    class="fixed inset-x-0 top-0 z-[1000] bg-cream shadow-header"
    role="banner"
  >
    <div
      class="mx-auto flex h-20 max-w-container items-center gap-3 px-[clamp(2.5rem,6vw,5rem)] sm:gap-4"
    >
      <form
        class="relative min-w-0 flex-1 max-w-xl"
        @submit.prevent="onSearch"
      >
        <input
          v-model="q"
          type="search"
          name="q"
          placeholder="Поиск по каталогу"
          class="h-11 w-full rounded-lg border-2 border-transparent bg-white px-4 font-montserrat text-sm text-coal shadow-inner outline-none transition focus:border-sand"
          style="box-shadow: inset 0 0 0 1px transparent; background-image: linear-gradient(white, white), linear-gradient(135deg, #c9a87c, #e8d4b8); background-origin: border-box; background-clip: padding-box, border-box"
        >
      </form>

      <NuxtLink
        to="/"
        class="shrink-0 text-olive transition hover:opacity-90"
        aria-label="На главную"
      >
        <LogoRatnik wrapper-class="block h-11 w-auto sm:h-12 md:h-14" />
      </NuxtLink>

      <div class="hidden shrink-0 items-center gap-4 lg:gap-6 md:flex">
        <a
          href="tel:+79000000000"
          class="flex items-center gap-2 font-montserrat text-sm text-coal"
        >
          <IconsIconPhone class="h-4 w-4 text-sand" />
          +7 (900) 000-00-00
        </a>
        <a
          href="mailto:info@ratnik-tactic.ru"
          class="flex items-center gap-2 font-montserrat text-sm text-coal"
        >
          <IconsIconMail class="h-4 w-4 text-sand" />
          info@ratnik-tactic.ru
        </a>
      </div>
      <div class="flex shrink-0 items-center gap-2 sm:gap-3">
        <NuxtLink
          to="/account"
          class="text-sand transition hover:text-olive"
          aria-label="Личный кабинет"
        >
          <IconsIconUser class="h-7 w-7" />
        </NuxtLink>
        <NuxtLink
          to="/favorites"
          class="text-sand transition hover:text-olive"
          aria-label="Избранное"
        >
          <IconsIconHeart class="h-7 w-7" />
        </NuxtLink>
        <NuxtLink
          to="/cart"
          class="text-sand transition hover:text-olive"
          aria-label="Корзина"
        >
          <IconsIconCart class="h-7 w-7" />
        </NuxtLink>
      </div>
    </div>

    <div class="bg-olive">
      <nav
        class="mx-auto flex h-[60px] max-w-container items-center justify-center px-[clamp(2.5rem,6vw,5rem)]"
        aria-label="Основное меню"
      >
        <ul class="flex flex-wrap items-center justify-center gap-x-6 gap-y-1 lg:gap-x-10">
          <li>
            <NuxtLink
              to="/"
              class="nav-link font-condensed text-base text-white"
              active-class="!text-sand"
            >
              Главная
            </NuxtLink>
          </li>
          <li
            ref="catalogNavRef"
            class="relative"
            @mouseenter="openCatalogMenu"
            @mouseleave="scheduleCloseCatalogMenu"
          >
            <button
              id="catalog-menu-trigger"
              type="button"
              class="nav-link inline-flex items-center gap-1 font-condensed text-base text-white"
              aria-haspopup="true"
              :aria-expanded="catalogMenuOpen"
              aria-controls="catalog-menu-dropdown"
              @click="onCatalogButtonClick"
            >
              Каталог
              <IconsIconChevronDown class="h-4 w-4" />
            </button>
            <div
              v-show="catalogMenuOpen"
              id="catalog-menu-dropdown"
              class="absolute left-1/2 top-full z-[1100] w-max min-w-[260px] max-w-[min(100vw-2rem,360px)] -translate-x-1/2 pt-2"
              role="menu"
              aria-labelledby="catalog-menu-trigger"
            >
              <div
                class="max-h-[min(70vh,420px)] overflow-y-auto rounded-md border border-graphite/20 bg-cream py-2 shadow-card"
              >
                <template v-if="catalogBlocks.length">
                  <template v-for="block in catalogBlocks" :key="block.root.id">
                    <NuxtLink
                      role="menuitem"
                      :to="categoryTo(block.root)"
                      class="block px-4 py-2 font-condensed font-semibold text-olive hover:bg-white hover:text-sand"
                      @click="closeCatalogMenu"
                    >
                      {{ block.root.title }}
                    </NuxtLink>
                    <NuxtLink
                      v-for="{ cat: ch, depth } in block.nested"
                      :key="ch.id"
                      role="menuitem"
                      :to="categoryTo(ch)"
                      :class="[
                        'block border-l-2 border-sand/40 py-1.5 pr-4 font-montserrat text-sm text-coal hover:bg-white hover:text-olive',
                        depth === 1 ? 'pl-6' : depth === 2 ? 'pl-9' : 'pl-12',
                      ]"
                      @click="closeCatalogMenu"
                    >
                      {{ ch.title }}
                    </NuxtLink>
                  </template>
                </template>
                <template v-if="detachedCategories.length">
                  <p
                    v-if="catalogBlocks.length"
                    class="mt-1 border-t border-graphite/15 px-4 pt-2 font-montserrat text-xs uppercase tracking-wide text-graphite"
                  >
                    Другие категории
                  </p>
                  <NuxtLink
                    v-for="c in detachedCategories"
                    :key="c.id"
                    role="menuitem"
                    :to="categoryTo(c)"
                    class="block px-4 py-2 font-condensed text-coal hover:bg-white hover:text-olive"
                    @click="closeCatalogMenu"
                  >
                    {{ c.title }}
                  </NuxtLink>
                </template>
                <p
                  v-if="!catalogBlocks.length && !detachedCategories.length"
                  class="px-4 py-2 font-montserrat text-sm text-coal/70"
                >
                  Категории загружаются или пока не добавлены.
                </p>
                <NuxtLink
                  to="/catalog"
                  role="menuitem"
                  class="mt-1 block border-t border-graphite/15 px-4 py-2.5 font-condensed text-sm font-semibold text-sand hover:bg-white hover:text-olive"
                  @click="closeCatalogMenu"
                >
                  Весь каталог
                </NuxtLink>
              </div>
            </div>
          </li>
          <li>
            <NuxtLink
              to="/blog"
              class="nav-link font-condensed text-base text-white"
              active-class="!text-sand"
            >
              Блог
            </NuxtLink>
          </li>
          <li>
            <NuxtLink
              to="/about"
              class="nav-link font-condensed text-base text-white"
              active-class="!text-sand"
            >
              О компании
            </NuxtLink>
          </li>
          <li>
            <NuxtLink
              to="/contacts"
              class="nav-link font-condensed text-base text-white"
              active-class="!text-sand"
            >
              Контакты
            </NuxtLink>
          </li>
          <li>
            <NuxtLink
              to="/buyers"
              class="nav-link font-condensed text-base text-white"
              active-class="!text-sand"
            >
              Покупателям
            </NuxtLink>
          </li>
        </ul>
      </nav>
    </div>
  </header>
</template>

<script setup lang="ts">
import type { Category } from '~/types/api'

const router = useRouter()
const q = ref('')

const catalogNavRef = ref<HTMLElement | null>(null)
const catalogMenuOpen = ref(false)
let catalogCloseTimer: ReturnType<typeof setTimeout> | null = null

const { data: categories } = await useNavCategories()

function cmpTitle(a: Category, b: Category) {
  return a.title.localeCompare(b.title, 'ru', { sensitivity: 'base' })
}

type CatalogBlock = {
  root: Category
  /** Подкатегории любого уровня под этим корнем (обход в глубину) */
  nested: { cat: Category; depth: number }[]
}

const catalogBlocks = computed((): CatalogBlock[] => {
  const list = categories.value ?? []
  const byParentId = new Map<number, Category[]>()
  for (const c of list) {
    const pid = c.main_category_id
    if (pid == null) continue
    if (!byParentId.has(pid)) byParentId.set(pid, [])
    byParentId.get(pid)!.push(c)
  }
  for (const arr of byParentId.values()) arr.sort(cmpTitle)

  function descendants(parentId: number, depth: number): { cat: Category; depth: number }[] {
    const out: { cat: Category; depth: number }[] = []
    for (const ch of byParentId.get(parentId) ?? []) {
      out.push({ cat: ch, depth })
      out.push(...descendants(ch.id, depth + 1))
    }
    return out
  }

  const roots = list.filter((c) => c.main_category_id == null).sort(cmpTitle)
  return roots.map((root) => ({
    root,
    nested: descendants(root.id, 1),
  }))
})

const detachedCategories = computed(() => {
  const list = categories.value ?? []
  const idSet = new Set(list.map((c) => c.id))
  return list
    .filter((c) => c.main_category_id != null && !idSet.has(c.main_category_id))
    .sort(cmpTitle)
})

function categoryTo(c: Category) {
  return { path: '/catalog', query: { category: c.slug } }
}

function openCatalogMenu() {
  if (catalogCloseTimer) {
    clearTimeout(catalogCloseTimer)
    catalogCloseTimer = null
  }
  catalogMenuOpen.value = true
}

function scheduleCloseCatalogMenu() {
  if (catalogCloseTimer) clearTimeout(catalogCloseTimer)
  catalogCloseTimer = setTimeout(() => {
    catalogMenuOpen.value = false
    catalogCloseTimer = null
  }, 200)
}

function closeCatalogMenu() {
  if (catalogCloseTimer) {
    clearTimeout(catalogCloseTimer)
    catalogCloseTimer = null
  }
  catalogMenuOpen.value = false
}

function onCatalogButtonClick(e: MouseEvent) {
  if (!import.meta.client) return
  if (window.matchMedia('(pointer: coarse)').matches) {
    e.preventDefault()
    catalogMenuOpen.value = !catalogMenuOpen.value
  }
}

function onSearch() {
  const query = q.value.trim()
  if (!query) {
    router.push('/catalog')
    return
  }
  router.push({ path: '/catalog', query: { q: query } })
}

function onDocumentPointerDown(ev: Event) {
  if (!catalogMenuOpen.value || !catalogNavRef.value) return
  const t = ev.target
  if (t instanceof Node && !catalogNavRef.value.contains(t)) {
    closeCatalogMenu()
  }
}

onMounted(() => {
  if (import.meta.client) {
    document.addEventListener('pointerdown', onDocumentPointerDown, true)
  }
})

onUnmounted(() => {
  if (catalogCloseTimer) clearTimeout(catalogCloseTimer)
  if (import.meta.client) {
    document.removeEventListener('pointerdown', onDocumentPointerDown, true)
  }
})
</script>

<style scoped>
.nav-link.router-link-active {
  color: #c9a87c;
}
</style>
