<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import AdminLayout from '../components/AdminLayout.vue'
import { api } from '../api'
import { API_BASE_URL } from '../lib/apiBaseUrl'
import type { Brand, Category, Characteristic, Image, Product } from '../types/api'

const products = ref<Product[]>([])
const categories = ref<Category[]>([])
const brands = ref<Brand[]>([])
const characteristics = ref<Characteristic[]>([])
const error = ref('')
const formError = ref('')
const activeTab = ref<'main' | 'gallery' | 'characteristics'>('main')
const isModalOpen = ref(false)
const isEditMode = ref(false)
const editingProductId = ref<number | null>(null)
const categorySearch = ref('')
const showCategoryDropdown = ref(false)
const brandSearch = ref('')
const showBrandDropdown = ref(false)

interface ProductCharacteristicInput {
  characteristic_id: number | null
  title: string
  value: string
  isNew: boolean
  suggestion?: string
}

const form = reactive({
  title: '',
  description: '',
  article: '',
  sku: '',
  price: 0,
  category_id: 0,
  brand_id: 0,
  stock: 0,
})

const mainPhotoFile = ref<File | null>(null)
const mainPhotoPreviewUrl = ref('')
const existingMainImageUrl = ref('')

interface PendingGalleryItem {
  file: File
  previewUrl: string
}

const pendingGalleryItems = ref<PendingGalleryItem[]>([])
const existingGalleryImages = ref<Image[]>([])
const characteristicRows = ref<ProductCharacteristicInput[]>([{ characteristic_id: null, title: '', value: '', isNew: false }])
const multilineInput = ref('')

const filteredCategories = computed(() =>
  categories.value.filter((item) => item.title.toLowerCase().includes(categorySearch.value.toLowerCase())),
)

const filteredBrands = computed(() =>
  brands.value.filter((item) => item.title.toLowerCase().includes(brandSearch.value.toLowerCase())),
)

function levenshtein(a: string, b: string): number {
  const m = Array.from({ length: a.length + 1 }, () => new Array<number>(b.length + 1).fill(0))
  for (let i = 0; i <= a.length; i++) m[i][0] = i
  for (let j = 0; j <= b.length; j++) m[0][j] = j
  for (let i = 1; i <= a.length; i++) {
    for (let j = 1; j <= b.length; j++) {
      const cost = a[i - 1] === b[j - 1] ? 0 : 1
      m[i][j] = Math.min(m[i - 1][j] + 1, m[i][j - 1] + 1, m[i - 1][j - 1] + cost)
    }
  }
  return m[a.length][b.length]
}

function findCharacteristicMatch(inputTitle: string): Characteristic | null {
  const normalized = inputTitle.trim().toLowerCase()
  if (!normalized) return null
  const direct = characteristics.value.find((c) => c.title.toLowerCase() === normalized)
  if (direct) return direct

  let best: Characteristic | null = null
  let score = Number.MAX_SAFE_INTEGER
  for (const item of characteristics.value) {
    const dist = levenshtein(normalized, item.title.toLowerCase())
    if (dist < score) {
      score = dist
      best = item
    }
  }
  return score <= 2 ? best : null
}

function syncRow(row: ProductCharacteristicInput) {
  const match = findCharacteristicMatch(row.title)
  row.characteristic_id = match?.id ?? null
  row.isNew = !match && row.title.trim().length > 0
  row.suggestion = match?.title
}

function addCharacteristicRow() {
  characteristicRows.value.push({ characteristic_id: null, title: '', value: '', isNew: false })
}

function applyMultiline() {
  const lines = multilineInput.value
    .split('\n')
    .map((line) => line.trim())
    .filter(Boolean)
  if (!lines.length) return

  for (const line of lines) {
    const [titlePart, ...rest] = line.split(':')
    const title = titlePart?.trim() ?? ''
    const value = rest.join(':').trim()
    if (!title || !value) continue
    const row: ProductCharacteristicInput = { characteristic_id: null, title, value, isNew: false }
    syncRow(row)
    characteristicRows.value.push(row)
  }
  multilineInput.value = ''
}

async function ensureNewCharacteristics() {
  for (const row of characteristicRows.value) {
    if (!row.isNew || !row.title.trim()) continue
    const { data: created } = await api.createCharacteristic({ title: row.title.trim() })
    if (created?.id) {
      row.characteristic_id = created.id
      row.isNew = false
      characteristics.value.push(created)
    }
  }
}

async function saveCharacteristics(productId: number) {
  await ensureNewCharacteristics()
  const payload = characteristicRows.value
    .filter((row) => row.characteristic_id && row.value.trim())
    .map((row) => ({ characteristic_id: row.characteristic_id as number, value: row.value.trim() }))
  await api.replaceProductCharacteristics(productId, payload)
}

function revokeBlobUrl(url: string) {
  if (url && url.startsWith('blob:')) URL.revokeObjectURL(url)
}

function resetForm() {
  form.title = ''
  form.description = ''
  form.article = ''
  form.sku = ''
  form.price = 0
  form.category_id = 0
  form.brand_id = 0
  form.stock = 0
  revokeBlobUrl(mainPhotoPreviewUrl.value)
  mainPhotoFile.value = null
  mainPhotoPreviewUrl.value = ''
  existingMainImageUrl.value = ''
  for (const item of pendingGalleryItems.value) {
    revokeBlobUrl(item.previewUrl)
  }
  pendingGalleryItems.value = []
  existingGalleryImages.value = []
  characteristicRows.value = [{ characteristic_id: null, title: '', value: '', isNew: false }]
  multilineInput.value = ''
  categorySearch.value = ''
  brandSearch.value = ''
  showBrandDropdown.value = false
  formError.value = ''
}

function closeModal() {
  resetForm()
  isModalOpen.value = false
}

async function openCreateModal() {
  resetForm()
  isEditMode.value = false
  editingProductId.value = null
  activeTab.value = 'main'
  isModalOpen.value = true
}

async function openEditModal(product: Product) {
  resetForm()
  isEditMode.value = true
  editingProductId.value = product.id
  activeTab.value = 'main'

  let detail: Product = product
  try {
    const { data } = await api.getProduct(product.id)
    detail = data
  } catch {
    /* строка из списка */
  }

  form.title = detail.title
  form.description = detail.description
  form.article = detail.article
  form.sku = detail.sku
  form.price = detail.price
  form.category_id = detail.category_id
  form.brand_id = detail.brand_id
  form.stock = detail.stock
  categorySearch.value = categories.value.find((c) => c.id === detail.category_id)?.title ?? ''
  brandSearch.value = brands.value.find((b) => b.id === detail.brand_id)?.title ?? ''

  if (detail.src_main_img) {
    existingMainImageUrl.value = `${API_BASE_URL}/${detail.src_main_img}`
  }

  try {
    const images = await api.getProductImages(product.id)
    existingGalleryImages.value = images.data
  } catch {
    existingGalleryImages.value = []
  }

  const fromList = detail.characteristics && detail.characteristics.length > 0 ? detail.characteristics : null
  if (fromList) {
    characteristicRows.value = fromList.map((item) => ({
      characteristic_id: item.characteristic_id,
      title: item.title,
      value: item.value,
      isNew: false,
    }))
  } else {
    try {
      const assigned = await api.getProductCharacteristics(product.id)
      const list = Array.isArray(assigned.data) ? assigned.data : []
      characteristicRows.value = list.map((item) => {
        const title =
          characteristics.value.find((c) => c.id === item.characteristic_id)?.title ?? `ID ${item.characteristic_id}`
        return { characteristic_id: item.characteristic_id, title, value: item.value, isNew: false }
      })
    } catch {
      characteristicRows.value = []
    }
  }
  if (!characteristicRows.value.length) addCharacteristicRow()
  else if (characteristicRows.value.some((r) => r.value?.trim() || r.title?.trim())) {
    activeTab.value = 'characteristics'
  }
  isModalOpen.value = true
}

function pickCategory(category: Category) {
  form.category_id = category.id
  categorySearch.value = category.title
  showCategoryDropdown.value = false
}

function pickBrand(brand: Brand) {
  form.brand_id = brand.id
  brandSearch.value = brand.title
  showBrandDropdown.value = false
}

function onMainPhotoSelected(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0] ?? null
  revokeBlobUrl(mainPhotoPreviewUrl.value)
  mainPhotoFile.value = file
  mainPhotoPreviewUrl.value = file ? URL.createObjectURL(file) : ''
}

function onGallerySelected(event: Event) {
  const input = event.target as HTMLInputElement
  const files = Array.from(input.files ?? [])
  for (const file of files) {
    pendingGalleryItems.value.push({ file, previewUrl: URL.createObjectURL(file) })
  }
  input.value = ''
}

function removePendingGallery(index: number) {
  const item = pendingGalleryItems.value[index]
  if (item) revokeBlobUrl(item.previewUrl)
  pendingGalleryItems.value.splice(index, 1)
}

async function removeExistingGalleryImage(img: Image) {
  await api.deleteProductImage(img.id)
  existingGalleryImages.value = existingGalleryImages.value.filter((i) => i.id !== img.id)
}

async function submitProduct() {
  formError.value = ''
  if (!form.category_id) {
    formError.value = 'Выберите категорию'
    return
  }
  if (!form.brand_id) {
    formError.value = 'Выберите бренд'
    return
  }

  if (isEditMode.value && editingProductId.value) {
    await api.updateProduct(editingProductId.value, { ...form })
    let mainSrc: string | null = null
    if (mainPhotoFile.value) {
      const uploadedMain = await api.uploadProductImage(editingProductId.value, mainPhotoFile.value)
      mainSrc = uploadedMain.data.src
      await api.updateProduct(editingProductId.value, { src_main_img: mainSrc })
    }
    for (const item of pendingGalleryItems.value) {
      await api.uploadProductImage(editingProductId.value, item.file)
    }
    await saveCharacteristics(editingProductId.value)
  } else {
    const created = await api.createProduct(form)
    const productId = created.data.id
    if (mainPhotoFile.value) {
      const uploadedMain = await api.uploadProductImage(productId, mainPhotoFile.value)
      await api.updateProduct(productId, { src_main_img: uploadedMain.data.src })
    }
    for (const item of pendingGalleryItems.value) {
      await api.uploadProductImage(productId, item.file)
    }
    await saveCharacteristics(productId)
  }

  closeModal()
  await loadProducts()
}

async function loadProducts() {
  try {
    const { data } = await api.getProducts()
    products.value = data
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Ошибка загрузки товаров'
  }
}

async function removeProduct(id: number) {
  await api.deleteProduct(id)
  await loadProducts()
}

function productThumbUrl(p: Product): string | null {
  return p.src_main_img ? `${API_BASE_URL}/${p.src_main_img}` : null
}

onMounted(async () => {
  const [productsRes, categoriesRes, brandsRes, characteristicsRes] = await Promise.all([
    api.getProducts(),
    api.getCategories(),
    api.getBrands(),
    api.getCharacteristics(),
  ])
  products.value = productsRes.data
  categories.value = categoriesRes.data
  brands.value = brandsRes.data
  characteristics.value = characteristicsRes.data
})
</script>

<template>
  <AdminLayout>
    <section class="rounded-lg bg-white p-4 shadow">
      <div class="mb-4 flex items-center justify-between">
        <h3 class="text-lg font-semibold">Список товаров</h3>
        <button class="rounded bg-indigo-600 px-4 py-2 text-white" @click="openCreateModal">Добавить товар</button>
      </div>

      <p v-if="error" class="mb-3 text-sm text-red-600">{{ error }}</p>
      <div class="overflow-x-auto">
        <table class="min-w-full text-sm">
          <thead>
            <tr class="border-b text-left">
              <th class="w-14 p-2" aria-label="Изображение" />
              <th class="p-2">ID</th>
              <th class="p-2">Название</th>
              <th class="p-2">Артикул</th>
              <th class="p-2">Цена</th>
              <th class="p-2">Остаток</th>
              <th class="p-2">Действия</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in products" :key="item.id" class="border-b">
              <td class="p-2 align-middle">
                <div class="flex h-12 w-12 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-slate-200 bg-slate-50">
                  <img v-if="productThumbUrl(item)" :src="productThumbUrl(item)!" alt="" class="h-full w-full object-cover" />
                  <svg v-else class="h-6 w-6 text-slate-300" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                    <path stroke-linecap="round" stroke-linejoin="round" d="m2.25 15.75 5.159-5.159a2.25 2.25 0 0 1 3.182 0l5.159 5.159m-1.5-1.5 1.409-1.409a2.25 2.25 0 0 1 3.182 0l2.909 2.909m-18 3.75h16.5a1.5 1.5 0 0 0 1.5-1.5V6a1.5 1.5 0 0 0-1.5-1.5H3A1.5 1.5 0 0 0 1.5 6v12a1.5 1.5 0 0 0 1.5 1.5Zm10.5-11.25h.008v.008h-.008V8.25Zm.375 0a.375.375 0 1 1-.75 0 .375.375 0 0 1 .75 0Z" />
                  </svg>
                </div>
              </td>
              <td class="p-2">{{ item.id }}</td>
              <td class="p-2">{{ item.title }}</td>
              <td class="p-2">{{ item.article }}</td>
              <td class="p-2">{{ item.price }}</td>
              <td class="p-2">{{ item.stock }}</td>
              <td class="p-2 space-x-2">
                <button class="rounded bg-emerald-600 px-3 py-1 text-white" @click="openEditModal(item)">Редактировать</button>
                <button class="rounded bg-red-600 px-3 py-1 text-white" @click="removeProduct(item.id)">Удалить</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <div v-if="isModalOpen" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
      <div class="w-full max-w-5xl rounded-xl bg-white p-4 shadow-xl">
        <div class="mb-4 flex items-center justify-between">
          <h4 class="text-lg font-semibold">{{ isEditMode ? 'Редактирование товара' : 'Создание товара' }}</h4>
          <button class="rounded bg-gray-200 px-3 py-1" @click="closeModal">Закрыть</button>
        </div>

        <div class="mb-4 flex gap-2">
          <button class="rounded px-3 py-2" :class="activeTab === 'main' ? 'bg-indigo-600 text-white' : 'bg-gray-100'" @click="activeTab = 'main'">
            Основная информация
          </button>
          <button
            class="rounded px-3 py-2"
            :class="activeTab === 'gallery' ? 'bg-indigo-600 text-white' : 'bg-gray-100'"
            @click="activeTab = 'gallery'"
          >
            Галерея
          </button>
          <button
            class="rounded px-3 py-2"
            :class="activeTab === 'characteristics' ? 'bg-indigo-600 text-white' : 'bg-gray-100'"
            @click="activeTab = 'characteristics'"
          >
            Характеристики
          </button>
        </div>

        <div v-if="activeTab === 'main'" class="grid gap-3 md:grid-cols-2">
          <label class="text-sm">
            <span class="mb-1 block font-medium">Название</span>
            <input v-model="form.title" class="w-full rounded border px-3 py-2" />
          </label>
          <label class="text-sm">
            <span class="mb-1 block font-medium">Артикул</span>
            <input v-model="form.article" class="w-full rounded border px-3 py-2" />
          </label>
          <label class="text-sm">
            <span class="mb-1 block font-medium">SKU</span>
            <input v-model="form.sku" class="w-full rounded border px-3 py-2" />
          </label>
          <label class="text-sm">
            <span class="mb-1 block font-medium">Цена</span>
            <input v-model.number="form.price" type="number" class="w-full rounded border px-3 py-2" />
          </label>
          <label class="text-sm">
            <span class="mb-1 block font-medium">Остаток</span>
            <input v-model.number="form.stock" type="number" class="w-full rounded border px-3 py-2" />
          </label>
          <div class="relative text-sm">
            <span class="mb-1 block font-medium">Бренд</span>
            <input
              v-model="brandSearch"
              class="w-full rounded border px-3 py-2"
              placeholder="Начните вводить название бренда"
              @focus="showBrandDropdown = true"
            />
            <div v-if="showBrandDropdown" class="absolute z-10 mt-1 max-h-44 w-full overflow-y-auto rounded border bg-white shadow">
              <button
                v-for="brand in filteredBrands"
                :key="brand.id"
                type="button"
                class="block w-full px-3 py-2 text-left hover:bg-gray-100"
                @click="pickBrand(brand)"
              >
                {{ brand.title }}
              </button>
              <p v-if="!filteredBrands.length" class="px-3 py-2 text-xs text-gray-500">Ничего не найдено — создайте бренд в разделе «Бренды»</p>
            </div>
          </div>
          <div class="relative text-sm">
            <span class="mb-1 block font-medium">Выберите категорию</span>
            <input
              v-model="categorySearch"
              class="w-full rounded border px-3 py-2"
              placeholder="Начните вводить название категории"
              @focus="showCategoryDropdown = true"
            />
            <div v-if="showCategoryDropdown" class="absolute z-10 mt-1 max-h-44 w-full overflow-y-auto rounded border bg-white shadow">
              <button
                v-for="category in filteredCategories"
                :key="category.id"
                type="button"
                class="block w-full px-3 py-2 text-left hover:bg-gray-100"
                @click="pickCategory(category)"
              >
                {{ category.title }}
              </button>
              <p v-if="!filteredCategories.length" class="px-3 py-2 text-xs text-gray-500">Ничего не найдено</p>
            </div>
          </div>
          <label class="text-sm md:col-span-2">
            <span class="mb-1 block font-medium">Описание</span>
            <textarea v-model="form.description" rows="3" class="w-full rounded border px-3 py-2" />
          </label>
          <div class="text-sm md:col-span-2">
            <span class="mb-1 block font-medium">Главное фото</span>
            <div v-if="isEditMode && existingMainImageUrl && !mainPhotoPreviewUrl" class="mb-3">
              <p class="mb-1 text-xs text-gray-500">Текущее главное фото</p>
              <img :src="existingMainImageUrl" alt="" class="h-24 max-w-xs rounded border object-cover" />
            </div>
            <div v-if="mainPhotoPreviewUrl" class="mb-3">
              <p class="mb-1 text-xs text-gray-500">Предпросмотр</p>
              <img :src="mainPhotoPreviewUrl" alt="" class="h-24 max-w-xs rounded border object-cover" />
            </div>
            <label class="flex cursor-pointer items-center justify-between rounded border border-dashed px-3 py-2">
              <span class="text-xs text-gray-600">{{ mainPhotoFile ? mainPhotoFile.name : 'Выберите файл (одно изображение)' }}</span>
              <span class="rounded bg-gray-200 px-3 py-1 text-xs">Загрузить</span>
              <input type="file" accept="image/*" class="hidden" @change="onMainPhotoSelected" />
            </label>
          </div>
        </div>

        <div v-else-if="activeTab === 'gallery'" class="space-y-3">
          <label class="flex cursor-pointer items-center justify-between rounded border border-dashed px-3 py-2 text-sm">
            <span>Добавить фото в очередь галереи</span>
            <span class="rounded bg-gray-200 px-3 py-1 text-xs">Выбрать</span>
            <input type="file" multiple accept="image/*" class="hidden" @change="onGallerySelected" />
          </label>
          <div v-if="pendingGalleryItems.length" class="rounded bg-gray-50 p-3">
            <p class="mb-2 text-sm font-medium">Очередь загрузки (загрузятся после сохранения товара)</p>
            <div class="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4">
              <div v-for="(item, idx) in pendingGalleryItems" :key="`${item.file.name}-${idx}`" class="relative rounded border bg-white p-1">
                <img :src="item.previewUrl" alt="" class="h-24 w-full rounded object-cover" />
                <p class="truncate px-1 text-[10px] text-gray-600">{{ item.file.name }}</p>
                <button
                  type="button"
                  class="absolute right-1 top-1 rounded bg-red-600 px-1.5 py-0.5 text-xs text-white"
                  @click="removePendingGallery(idx)"
                >
                  ×
                </button>
              </div>
            </div>
          </div>
          <div v-if="existingGalleryImages.length" class="space-y-2">
            <p class="text-sm font-medium">Текущая галерея</p>
            <div class="grid grid-cols-2 gap-3 md:grid-cols-4">
              <div v-for="img in existingGalleryImages" :key="img.id" class="relative">
                <img :src="`${API_BASE_URL}/${img.src}`" alt="" class="h-24 w-full rounded object-cover" />
                <button
                  type="button"
                  class="mt-1 w-full rounded bg-red-100 py-1 text-xs text-red-700"
                  @click="removeExistingGalleryImage(img)"
                >
                  Удалить
                </button>
              </div>
            </div>
          </div>
        </div>

        <div v-else class="space-y-3">
          <p class="text-xs text-gray-600">
            Можно добавить построчно в формате <b>название: значение</b>. Нераспознанные характеристики подсвечены желтым и будут созданы автоматически.
          </p>
          <textarea
            v-model="multilineInput"
            rows="4"
            class="w-full rounded border px-3 py-2 text-sm"
            placeholder="Вес: 2 кг&#10;Цвет: Олива"
          />
          <button class="rounded bg-slate-700 px-3 py-2 text-sm text-white" @click="applyMultiline">Добавить из текста</button>
          <div class="space-y-2">
            <div v-for="(row, index) in characteristicRows" :key="index" class="grid gap-2 md:grid-cols-[2fr_2fr_auto]">
              <input
                v-model="row.title"
                class="rounded border px-3 py-2 text-sm"
                :class="row.isNew ? 'bg-yellow-100 border-yellow-300' : ''"
                placeholder="Характеристика"
                @input="syncRow(row)"
              />
              <input v-model="row.value" class="rounded border px-3 py-2 text-sm" placeholder="Значение" />
              <button class="rounded bg-red-100 px-3 py-2 text-sm text-red-700" @click="characteristicRows.splice(index, 1)">Удалить</button>
              <p v-if="row.isNew" class="md:col-span-3 text-xs text-yellow-700">Новая характеристика. Будет создана при сохранении товара.</p>
            </div>
          </div>
          <button class="rounded bg-indigo-600 px-3 py-2 text-sm text-white" @click="addCharacteristicRow">Добавить еще характеристику</button>
        </div>

        <p v-if="formError" class="mt-4 text-sm text-red-600">{{ formError }}</p>
        <div class="mt-4 flex justify-end gap-2">
          <button class="rounded bg-gray-200 px-4 py-2" @click="closeModal">Отмена</button>
          <button class="rounded bg-indigo-600 px-4 py-2 text-white" @click="submitProduct">
            {{ isEditMode ? 'Сохранить изменения' : 'Создать товар' }}
          </button>
        </div>
      </div>
    </div>
  </AdminLayout>
</template>
