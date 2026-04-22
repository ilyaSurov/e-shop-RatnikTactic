<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import AdminLayout from '../components/AdminLayout.vue'
import { api } from '../api'
import { API_BASE_URL } from '../lib/apiBaseUrl'
import { getApiError } from '../lib/apiError'
import type { Category } from '../types/api'

const categories = ref<Category[]>([])
const error = ref('')
const formError = ref('')

const isModalOpen = ref(false)
const isEditMode = ref(false)
const editingCategoryId = ref<number | null>(null)

const form = reactive({
  title: '',
  main_category_id: 0 as number,
})

const parentSearch = ref('')
const showParentDropdown = ref(false)

const imageFile = ref<File | null>(null)
const imagePreviewUrl = ref('')
const existingImageUrl = ref('')

const filteredParents = computed(() => {
  const q = parentSearch.value.toLowerCase().trim()
  return categories.value.filter((c) => {
    if (isEditMode.value && c.id === editingCategoryId.value) return false
    if (!q) return true
    return c.title.toLowerCase().includes(q)
  })
})

function categoryImageUrl(c: Category): string | null {
  return c.src_img ? `${API_BASE_URL}/${c.src_img}` : null
}

function parentTitle(id?: number): string {
  if (!id) return '—'
  return categories.value.find((c) => c.id === id)?.title ?? `ID ${id}`
}

function revokeBlobUrl(url: string) {
  if (url && url.startsWith('blob:')) URL.revokeObjectURL(url)
}

function resetForm() {
  form.title = ''
  form.main_category_id = 0
  parentSearch.value = ''
  showParentDropdown.value = false
  revokeBlobUrl(imagePreviewUrl.value)
  imageFile.value = null
  imagePreviewUrl.value = ''
  existingImageUrl.value = ''
  formError.value = ''
}

function closeModal() {
  resetForm()
  isModalOpen.value = false
}

function openCreateModal() {
  resetForm()
  isEditMode.value = false
  editingCategoryId.value = null
  isModalOpen.value = true
}

function openEditModal(item: Category) {
  resetForm()
  isEditMode.value = true
  editingCategoryId.value = item.id
  form.title = item.title
  form.main_category_id = item.main_category_id ?? 0
  const mid = item.main_category_id
  parentSearch.value = mid ? categories.value.find((c) => c.id === mid)?.title ?? '' : ''
  if (item.src_img) {
    existingImageUrl.value = `${API_BASE_URL}/${item.src_img}`
  }
  isModalOpen.value = true
}

function pickParent(category: Category) {
  form.main_category_id = category.id
  parentSearch.value = category.title
  showParentDropdown.value = false
}

function clearParent() {
  form.main_category_id = 0
  parentSearch.value = ''
  showParentDropdown.value = false
}

function onImageSelected(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0] ?? null
  revokeBlobUrl(imagePreviewUrl.value)
  imageFile.value = file
  imagePreviewUrl.value = file ? URL.createObjectURL(file) : ''
  input.value = ''
}

async function loadCategories() {
  error.value = ''
  try {
    const { data } = await api.getCategories()
    categories.value = data
  } catch (e) {
    error.value = getApiError(e, 'Ошибка загрузки категорий')
  }
}

async function submitCategory() {
  formError.value = ''
  const title = form.title.trim()
  if (!title) {
    formError.value = 'Укажите название'
    return
  }

  try {
    if (isEditMode.value && editingCategoryId.value != null) {
      const id = editingCategoryId.value
      await api.updateCategory(id, {
        title,
        main_category_id: form.main_category_id || undefined,
      })
      if (imageFile.value) {
        await api.uploadCategoryImage(id, imageFile.value)
      }
    } else {
      const { data: created } = await api.createCategory({
        title,
        main_category_id: form.main_category_id || undefined,
      })
      if (imageFile.value && created?.id) {
        await api.uploadCategoryImage(created.id, imageFile.value)
      }
    }
    closeModal()
    await loadCategories()
  } catch (e) {
    formError.value = getApiError(e, 'Не удалось сохранить категорию')
  }
}

async function removeCategory(id: number) {
  if (!confirm('Удалить категорию?')) return
  try {
    await api.deleteCategory(id)
    await loadCategories()
  } catch (e) {
    error.value = getApiError(e, 'Ошибка удаления')
  }
}

onMounted(loadCategories)
</script>

<template>
  <AdminLayout>
    <section class="rounded-lg bg-white p-4 shadow">
      <div class="mb-4 flex items-center justify-between">
        <h3 class="text-lg font-semibold">Категории</h3>
        <button type="button" class="rounded bg-indigo-600 px-4 py-2 text-white" @click="openCreateModal">Добавить категорию</button>
      </div>

      <p v-if="error" class="mb-3 text-sm text-red-600">{{ error }}</p>

      <div class="overflow-x-auto">
        <table class="min-w-full text-sm">
          <thead>
            <tr class="border-b text-left">
              <th class="w-14 p-2" aria-label="Изображение" />
              <th class="p-2">ID</th>
              <th class="p-2">Название</th>
              <th class="p-2">Slug</th>
              <th class="p-2">Родитель</th>
              <th class="p-2">Действия</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in categories" :key="item.id" class="border-b">
              <td class="p-2 align-middle">
                <div class="flex h-12 w-12 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-slate-200 bg-slate-50">
                  <img
                    v-if="categoryImageUrl(item)"
                    :src="categoryImageUrl(item)!"
                    alt=""
                    class="h-full w-full object-cover"
                  />
                  <svg v-else class="h-6 w-6 text-slate-300" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                    <path stroke-linecap="round" stroke-linejoin="round" d="m2.25 15.75 5.159-5.159a2.25 2.25 0 0 1 3.182 0l5.159 5.159m-1.5-1.5 1.409-1.409a2.25 2.25 0 0 1 3.182 0l2.909 2.909m-18 3.75h16.5a1.5 1.5 0 0 0 1.5-1.5V6a1.5 1.5 0 0 0-1.5-1.5H3A1.5 1.5 0 0 0 1.5 6v12a1.5 1.5 0 0 0 1.5 1.5Zm10.5-11.25h.008v.008h-.008V8.25Zm.375 0a.375.375 0 1 1-.75 0 .375.375 0 0 1 .75 0Z" />
                  </svg>
                </div>
              </td>
              <td class="p-2 align-middle">{{ item.id }}</td>
              <td class="p-2 align-middle font-medium">{{ item.title }}</td>
              <td class="p-2 align-middle text-slate-600">{{ item.slug }}</td>
              <td class="p-2 align-middle text-slate-600">{{ parentTitle(item.main_category_id) }}</td>
              <td class="p-2 align-middle">
                <div class="flex flex-wrap gap-2">
                  <button type="button" class="rounded bg-emerald-600 px-3 py-1 text-white" @click="openEditModal(item)">Редактировать</button>
                  <button type="button" class="rounded bg-red-600 px-3 py-1 text-white" @click="removeCategory(item.id)">Удалить</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <div v-if="isModalOpen" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
      <div class="max-h-[90vh] w-full max-w-lg overflow-y-auto rounded-xl bg-white p-4 shadow-xl">
        <div class="mb-4 flex items-center justify-between">
          <h4 class="text-lg font-semibold">{{ isEditMode ? 'Редактирование категории' : 'Новая категория' }}</h4>
          <button type="button" class="rounded bg-gray-200 px-3 py-1" @click="closeModal">Закрыть</button>
        </div>

        <div class="space-y-4">
          <label class="block text-sm">
            <span class="mb-1 block font-medium">Название</span>
            <input v-model="form.title" class="w-full rounded border px-3 py-2" placeholder="Например, Рюкзаки" />
          </label>

          <div class="relative text-sm">
            <span class="mb-1 block font-medium">Родительская категория</span>
            <div class="flex gap-2">
              <input
                v-model="parentSearch"
                class="min-w-0 flex-1 rounded border px-3 py-2"
                placeholder="Начните вводить название или оставьте пустым"
                @focus="showParentDropdown = true"
              />
              <button type="button" class="shrink-0 rounded border border-slate-200 bg-slate-50 px-3 py-2 text-xs text-slate-700" @click="clearParent">
                Без родителя
              </button>
            </div>
            <div v-if="showParentDropdown" class="absolute z-10 mt-1 max-h-44 w-full overflow-y-auto rounded border bg-white shadow">
              <button
                v-for="c in filteredParents"
                :key="c.id"
                type="button"
                class="block w-full px-3 py-2 text-left hover:bg-gray-100"
                @click="pickParent(c)"
              >
                {{ c.title }}
              </button>
              <p v-if="!filteredParents.length" class="px-3 py-2 text-xs text-gray-500">Нет подходящих категорий</p>
            </div>
          </div>

          <div class="text-sm">
            <span class="mb-1 block font-medium">Изображение категории</span>
            <div v-if="isEditMode && existingImageUrl && !imagePreviewUrl" class="mb-3">
              <p class="mb-1 text-xs text-gray-500">Текущее изображение</p>
              <img :src="existingImageUrl" alt="" class="h-28 max-w-full rounded-lg border object-cover" />
            </div>
            <div v-if="imagePreviewUrl" class="mb-3">
              <p class="mb-1 text-xs text-gray-500">Предпросмотр</p>
              <img :src="imagePreviewUrl" alt="" class="h-28 max-w-full rounded-lg border object-cover" />
            </div>
            <label class="flex cursor-pointer items-center justify-between rounded border border-dashed border-slate-300 px-3 py-2">
              <span class="text-xs text-gray-600">{{ imageFile ? imageFile.name : 'Выберите файл изображения' }}</span>
              <span class="rounded bg-gray-200 px-3 py-1 text-xs">Загрузить</span>
              <input type="file" accept="image/*" class="hidden" @change="onImageSelected" />
            </label>
          </div>
        </div>

        <div
          v-if="formError"
          class="mt-4 rounded-md border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-800"
          role="alert"
        >
          {{ formError }}
        </div>
        <div class="mt-6 flex justify-end gap-2">
          <button type="button" class="rounded bg-gray-200 px-4 py-2" @click="closeModal">Отмена</button>
          <button type="button" class="rounded bg-indigo-600 px-4 py-2 text-white" @click="submitCategory">
            {{ isEditMode ? 'Сохранить изменения' : 'Создать категорию' }}
          </button>
        </div>
      </div>
    </div>
  </AdminLayout>
</template>
