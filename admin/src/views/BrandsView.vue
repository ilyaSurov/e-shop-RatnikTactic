<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import AdminLayout from '../components/AdminLayout.vue'
import { api } from '../api'
import { API_BASE_URL } from '../lib/apiBaseUrl'
import type { Brand } from '../types/api'

const brands = ref<Brand[]>([])
const error = ref('')
const formError = ref('')

const isModalOpen = ref(false)
const isEditMode = ref(false)
const editingBrandId = ref<number | null>(null)

const form = reactive({
  title: '',
})

const imageFile = ref<File | null>(null)
const imagePreviewUrl = ref('')
const existingImageUrl = ref('')

function brandImageUrl(b: Brand): string | null {
  return b.src_img ? `${API_BASE_URL}/${b.src_img}` : null
}

function revokeBlobUrl(url: string) {
  if (url && url.startsWith('blob:')) URL.revokeObjectURL(url)
}

function resetForm() {
  form.title = ''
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
  editingBrandId.value = null
  isModalOpen.value = true
}

function openEditModal(item: Brand) {
  resetForm()
  isEditMode.value = true
  editingBrandId.value = item.id
  form.title = item.title
  if (item.src_img) {
    existingImageUrl.value = `${API_BASE_URL}/${item.src_img}`
  }
  isModalOpen.value = true
}

function onImageSelected(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0] ?? null
  revokeBlobUrl(imagePreviewUrl.value)
  imageFile.value = file
  imagePreviewUrl.value = file ? URL.createObjectURL(file) : ''
  input.value = ''
}

const sortedBrands = computed(() => [...brands.value].sort((a, b) => a.id - b.id))

async function loadBrands() {
  error.value = ''
  try {
    const { data } = await api.getBrands()
    brands.value = data
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Ошибка загрузки брендов'
  }
}

async function submitBrand() {
  formError.value = ''
  const title = form.title.trim()
  if (!title) {
    formError.value = 'Укажите название'
    return
  }

  try {
    if (isEditMode.value && editingBrandId.value != null) {
      const id = editingBrandId.value
      await api.updateBrand(id, { title })
      if (imageFile.value) {
        await api.uploadBrandImage(id, imageFile.value)
      }
    } else {
      const { data: created } = await api.createBrand({ title })
      if (imageFile.value && created?.id) {
        await api.uploadBrandImage(created.id, imageFile.value)
      }
    }
    closeModal()
    await loadBrands()
  } catch (e) {
    formError.value = e instanceof Error ? e.message : 'Не удалось сохранить'
  }
}

async function removeBrand(id: number) {
  if (!confirm('Удалить бренд? Товары с этим брендом сначала нужно перепривязать.')) return
  try {
    await api.deleteBrand(id)
    await loadBrands()
  } catch (e: unknown) {
    const msg =
      typeof e === 'object' && e !== null && 'response' in e
        ? (e as { response?: { data?: { error?: string } } }).response?.data?.error
        : undefined
    error.value = msg ?? (e instanceof Error ? e.message : 'Ошибка удаления (возможно, бренд используется в товарах)')
  }
}

onMounted(loadBrands)
</script>

<template>
  <AdminLayout>
    <section class="rounded-lg bg-white p-4 shadow">
      <div class="mb-4 flex items-center justify-between">
        <h3 class="text-lg font-semibold">Бренды</h3>
        <button type="button" class="rounded bg-indigo-600 px-4 py-2 text-white" @click="openCreateModal">Добавить бренд</button>
      </div>

      <p v-if="error" class="mb-3 text-sm text-red-600">{{ error }}</p>

      <div class="overflow-x-auto">
        <table class="min-w-full text-sm">
          <thead>
            <tr class="border-b text-left">
              <th class="w-14 p-2" aria-label="Изображение" />
              <th class="p-2">ID</th>
              <th class="p-2">Название</th>
              <th class="p-2">Действия</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in sortedBrands" :key="item.id" class="border-b">
              <td class="p-2 align-middle">
                <div class="flex h-12 w-12 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-slate-200 bg-slate-50">
                  <img v-if="brandImageUrl(item)" :src="brandImageUrl(item)!" alt="" class="h-full w-full object-cover" />
                  <svg v-else class="h-6 w-6 text-slate-300" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                    <path stroke-linecap="round" stroke-linejoin="round" d="m2.25 15.75 5.159-5.159a2.25 2.25 0 0 1 3.182 0l5.159 5.159m-1.5-1.5 1.409-1.409a2.25 2.25 0 0 1 3.182 0l2.909 2.909m-18 3.75h16.5a1.5 1.5 0 0 0 1.5-1.5V6a1.5 1.5 0 0 0-1.5-1.5H3A1.5 1.5 0 0 0 1.5 6v12a1.5 1.5 0 0 0 1.5 1.5Zm10.5-11.25h.008v.008h-.008V8.25Zm.375 0a.375.375 0 1 1-.75 0 .375.375 0 0 1 .75 0Z" />
                  </svg>
                </div>
              </td>
              <td class="p-2 align-middle">{{ item.id }}</td>
              <td class="p-2 align-middle font-medium">{{ item.title }}</td>
              <td class="p-2 align-middle">
                <div class="flex flex-wrap gap-2">
                  <button type="button" class="rounded bg-emerald-600 px-3 py-1 text-white" @click="openEditModal(item)">Редактировать</button>
                  <button type="button" class="rounded bg-red-600 px-3 py-1 text-white" @click="removeBrand(item.id)">Удалить</button>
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
          <h4 class="text-lg font-semibold">{{ isEditMode ? 'Редактирование бренда' : 'Новый бренд' }}</h4>
          <button type="button" class="rounded bg-gray-200 px-3 py-1" @click="closeModal">Закрыть</button>
        </div>

        <div class="space-y-4">
          <label class="block text-sm">
            <span class="mb-1 block font-medium">Название</span>
            <input v-model="form.title" class="w-full rounded border px-3 py-2" placeholder="Например, Condor" />
          </label>

          <div class="text-sm">
            <span class="mb-1 block font-medium">Логотип / изображение бренда</span>
            <div v-if="isEditMode && existingImageUrl && !imagePreviewUrl" class="mb-3">
              <p class="mb-1 text-xs text-gray-500">Текущее изображение</p>
              <img :src="existingImageUrl" alt="" class="h-28 max-w-full rounded-lg border object-contain bg-slate-50" />
            </div>
            <div v-if="imagePreviewUrl" class="mb-3">
              <p class="mb-1 text-xs text-gray-500">Предпросмотр</p>
              <img :src="imagePreviewUrl" alt="" class="h-28 max-w-full rounded-lg border object-contain bg-slate-50" />
            </div>
            <label class="flex cursor-pointer items-center justify-between rounded border border-dashed border-slate-300 px-3 py-2">
              <span class="text-xs text-gray-600">{{ imageFile ? imageFile.name : 'Выберите файл изображения' }}</span>
              <span class="rounded bg-gray-200 px-3 py-1 text-xs">Загрузить</span>
              <input type="file" accept="image/*" class="hidden" @change="onImageSelected" />
            </label>
          </div>
        </div>

        <p v-if="formError" class="mt-4 text-sm text-red-600">{{ formError }}</p>
        <div class="mt-6 flex justify-end gap-2">
          <button type="button" class="rounded bg-gray-200 px-4 py-2" @click="closeModal">Отмена</button>
          <button type="button" class="rounded bg-indigo-600 px-4 py-2 text-white" @click="submitBrand">
            {{ isEditMode ? 'Сохранить изменения' : 'Создать бренд' }}
          </button>
        </div>
      </div>
    </div>
  </AdminLayout>
</template>
