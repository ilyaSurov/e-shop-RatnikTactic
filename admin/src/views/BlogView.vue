<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import AdminLayout from '../components/AdminLayout.vue'
import { api } from '../api'
import { API_BASE_URL } from '../lib/apiBaseUrl'
import type { Article } from '../types/api'

const articles = ref<Article[]>([])
const error = ref('')
const formError = ref('')

const isModalOpen = ref(false)
const isEditMode = ref(false)
const editingId = ref<number | null>(null)

const form = reactive({
  title: '',
  body_html: '',
  published: false,
})

const imageFile = ref<File | null>(null)
const imagePreviewUrl = ref('')
const existingImageUrl = ref('')

function articleThumbUrl(item: Article): string | null {
  return item.src_img ? `${API_BASE_URL}/${item.src_img}` : null
}

function revokeBlobUrl(url: string) {
  if (url && url.startsWith('blob:')) URL.revokeObjectURL(url)
}

function resetForm() {
  form.title = ''
  form.body_html = ''
  form.published = false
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
  editingId.value = null
  isModalOpen.value = true
}

function openEditModal(item: Article) {
  resetForm()
  isEditMode.value = true
  editingId.value = item.id
  form.title = item.title
  form.body_html = item.body_html
  form.published = item.published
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

function formatDate(iso: string) {
  try {
    return new Date(iso).toLocaleString('ru-RU')
  } catch {
    return iso
  }
}

async function loadArticles() {
  error.value = ''
  try {
    const { data } = await api.getAdminArticles()
    articles.value = data
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Ошибка загрузки статей'
  }
}

async function submitArticle() {
  formError.value = ''
  const title = form.title.trim()
  if (!title) {
    formError.value = 'Укажите заголовок'
    return
  }
  try {
    let articleId: number
    if (isEditMode.value && editingId.value != null) {
      articleId = editingId.value
      await api.updateArticle(articleId, {
        title,
        body_html: form.body_html,
        published: form.published,
      })
    } else {
      const { data: created } = await api.createArticle({
        title,
        body_html: form.body_html,
        published: form.published,
      })
      articleId = created.id
    }
    if (imageFile.value) {
      await api.uploadArticleImage(articleId, imageFile.value)
    }
    closeModal()
    await loadArticles()
  } catch (e) {
    formError.value = e instanceof Error ? e.message : 'Не удалось сохранить'
  }
}

async function togglePublished(item: Article) {
  try {
    await api.setArticlePublished(item.id, !item.published)
    await loadArticles()
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Ошибка смены статуса'
  }
}

async function removeArticle(id: number) {
  if (!confirm('Удалить статью?')) return
  try {
    await api.deleteArticle(id)
    await loadArticles()
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Ошибка удаления'
  }
}

onMounted(loadArticles)
</script>

<template>
  <AdminLayout>
    <section class="rounded-lg bg-white p-4 shadow">
      <div class="mb-4 flex items-center justify-between">
        <h3 class="text-lg font-semibold">Блог — статьи</h3>
        <button type="button" class="rounded bg-indigo-600 px-4 py-2 text-white" @click="openCreateModal">Новая статья</button>
      </div>

      <p v-if="error" class="mb-3 text-sm text-red-600">{{ error }}</p>

      <div class="overflow-x-auto">
        <table class="min-w-full text-sm">
          <thead>
            <tr class="border-b text-left">
              <th class="w-14 p-2" aria-label="Обложка" />
              <th class="p-2">ID</th>
              <th class="p-2">Заголовок</th>
              <th class="p-2">Статус</th>
              <th class="p-2">Создана</th>
              <th class="p-2">Обновлена</th>
              <th class="p-2">Действия</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in articles" :key="item.id" class="border-b">
              <td class="p-2 align-middle">
                <div class="flex h-12 w-12 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-slate-200 bg-slate-50">
                  <img v-if="articleThumbUrl(item)" :src="articleThumbUrl(item)!" alt="" class="h-full w-full object-cover" />
                  <svg v-else class="h-6 w-6 text-slate-300" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                    <path stroke-linecap="round" stroke-linejoin="round" d="m2.25 15.75 5.159-5.159a2.25 2.25 0 0 1 3.182 0l5.159 5.159m-1.5-1.5 1.409-1.409a2.25 2.25 0 0 1 3.182 0l2.909 2.909m-18 3.75h16.5a1.5 1.5 0 0 0 1.5-1.5V6a1.5 1.5 0 0 0-1.5-1.5H3A1.5 1.5 0 0 0 1.5 6v12a1.5 1.5 0 0 0 1.5 1.5Zm10.5-11.25h.008v.008h-.008V8.25Zm.375 0a.375.375 0 1 1-.75 0 .375.375 0 0 1 .75 0Z" />
                  </svg>
                </div>
              </td>
              <td class="p-2 align-middle">{{ item.id }}</td>
              <td class="p-2 align-middle font-medium">{{ item.title }}</td>
              <td class="p-2 align-middle">
                <span
                  class="inline-block rounded-full px-2 py-0.5 text-xs font-medium"
                  :class="item.published ? 'bg-emerald-100 text-emerald-800' : 'bg-slate-200 text-slate-700'"
                >
                  {{ item.published ? 'Опубликована' : 'Черновик' }}
                </span>
              </td>
              <td class="p-2 align-middle text-slate-600">{{ formatDate(item.created_at) }}</td>
              <td class="p-2 align-middle text-slate-600">{{ formatDate(item.updated_at) }}</td>
              <td class="p-2 align-middle">
                <div class="flex flex-wrap gap-2">
                  <button type="button" class="rounded bg-slate-700 px-3 py-1 text-white" @click="togglePublished(item)">
                    {{ item.published ? 'Снять с публикации' : 'Опубликовать' }}
                  </button>
                  <button type="button" class="rounded bg-emerald-600 px-3 py-1 text-white" @click="openEditModal(item)">Редактировать</button>
                  <button type="button" class="rounded bg-red-600 px-3 py-1 text-white" @click="removeArticle(item.id)">Удалить</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
        <p v-if="!articles.length && !error" class="py-8 text-center text-sm text-slate-500">Статей пока нет</p>
      </div>
    </section>

    <div v-if="isModalOpen" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
      <div class="max-h-[92vh] w-full max-w-3xl overflow-y-auto rounded-xl bg-white p-4 shadow-xl">
        <div class="mb-4 flex items-center justify-between">
          <h4 class="text-lg font-semibold">{{ isEditMode ? 'Редактирование статьи' : 'Новая статья' }}</h4>
          <button type="button" class="rounded bg-gray-200 px-3 py-1" @click="closeModal">Закрыть</button>
        </div>

        <div class="space-y-4">
          <label class="block text-sm">
            <span class="mb-1 block font-medium">Заголовок</span>
            <input v-model="form.title" class="w-full rounded border px-3 py-2" />
          </label>
          <label class="block text-sm">
            <span class="mb-1 block font-medium">Текст (HTML)</span>
            <textarea v-model="form.body_html" rows="14" class="w-full rounded border px-3 py-2 font-mono text-xs" placeholder="<p>...</p>" />
          </label>
          <div class="text-sm">
            <span class="mb-1 block font-medium">Обложка статьи</span>
            <div v-if="isEditMode && existingImageUrl && !imagePreviewUrl" class="mb-3">
              <p class="mb-1 text-xs text-gray-500">Текущее изображение</p>
              <img :src="existingImageUrl" alt="" class="h-36 max-w-full rounded-lg border object-cover" />
            </div>
            <div v-if="imagePreviewUrl" class="mb-3">
              <p class="mb-1 text-xs text-gray-500">Новое изображение (загрузится при сохранении)</p>
              <img :src="imagePreviewUrl" alt="" class="h-36 max-w-full rounded-lg border object-cover" />
            </div>
            <label class="flex cursor-pointer items-center justify-between rounded border border-dashed border-slate-300 px-3 py-2">
              <span class="text-xs text-gray-600">{{ imageFile ? imageFile.name : 'Выберите файл изображения' }}</span>
              <span class="rounded bg-gray-200 px-3 py-1 text-xs">Загрузить</span>
              <input type="file" accept="image/*" class="hidden" @change="onImageSelected" />
            </label>
          </div>
          <label class="flex cursor-pointer items-center gap-2 text-sm">
            <input v-model="form.published" type="checkbox" class="rounded border-gray-300" />
            <span>Опубликована</span>
          </label>
        </div>

        <p v-if="formError" class="mt-4 text-sm text-red-600">{{ formError }}</p>
        <div class="mt-6 flex justify-end gap-2">
          <button type="button" class="rounded bg-gray-200 px-4 py-2" @click="closeModal">Отмена</button>
          <button type="button" class="rounded bg-indigo-600 px-4 py-2 text-white" @click="submitArticle">
            {{ isEditMode ? 'Сохранить' : 'Создать' }}
          </button>
        </div>
      </div>
    </div>
  </AdminLayout>
</template>
