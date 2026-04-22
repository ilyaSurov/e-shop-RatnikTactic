<template>
  <section
    class="border-t border-graphite/40 py-16"
    aria-labelledby="home-reviews-title"
  >
    <div class="mx-auto max-w-container px-[clamp(2.5rem,6vw,5rem)]">
      <div class="mb-10 flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <h2 id="home-reviews-title" class="font-condensed text-3xl font-bold text-olive lg:text-[32px]">
          Отзывы клиентов
        </h2>
        <button
          type="button"
          class="inline-flex w-fit shrink-0 items-center justify-center rounded-md border-2 border-sand bg-sand px-6 py-2.5 font-montserrat text-sm font-bold text-white shadow-sm transition hover:bg-olive hover:text-cream hover:brightness-100"
          @click="onLeaveReviewClick"
        >
          Оставить отзыв
        </button>
      </div>

      <div v-if="items.length" class="flex items-center gap-3 sm:gap-4">
        <button
          type="button"
          class="slider-nav-btn"
          aria-label="Предыдущие отзывы"
          @click="scrollBy(-1)"
        >
          <IconsIconChevronLeft class="h-7 w-7" />
        </button>
        <div
          ref="scroller"
          class="min-w-0 flex-1 snap-x snap-mandatory overflow-x-auto pb-2 scrollbar-thin"
          style="scroll-behavior: smooth"
        >
          <div class="flex gap-6">
            <div
              v-for="r in items"
              :key="r.id"
              role="button"
              tabindex="0"
              class="review-card flex min-h-[200px] cursor-pointer flex-col rounded-lg border border-graphite/30 bg-cream p-5 shadow-card ring-0 transition hover:ring-2 hover:ring-sand focus-visible:outline focus-visible:outline-2 focus-visible:outline-sand min-w-[min(100%,320px)] flex-[0_0_100%] snap-start sm:min-w-0 sm:flex-[0_0_calc(50%-12px)] lg:flex-[0_0_calc(33.333%-16px)] xl:flex-[0_0_calc(25%-18px)]"
              @click="openRead(r)"
              @keydown.enter.prevent="openRead(r)"
              @keydown.space.prevent="openRead(r)"
            >
              <p class="font-condensed text-lg font-bold text-olive">
                {{ displayName(r) }}
              </p>
              <p class="mt-3 line-clamp-5 flex-1 font-montserrat text-base leading-relaxed text-coal">
                {{ r.description }}
              </p>
              <p class="mt-3 font-montserrat text-xs text-graphite">
                {{ formatDateRu(r.created_at) }}
              </p>
            </div>
          </div>
        </div>
        <button
          type="button"
          class="slider-nav-btn"
          aria-label="Следующие отзывы"
          @click="scrollBy(1)"
        >
          <IconsIconChevronRight class="h-7 w-7" />
        </button>
      </div>

      <p v-else class="font-montserrat text-coal/70">
        Пока нет опубликованных отзывов. Станьте первым — поделитесь впечатлениями.
      </p>
    </div>

    <Teleport to="body">
      <Transition name="fade">
        <div
          v-if="readModal"
          class="fixed inset-0 z-[2000] flex items-center justify-center bg-coal/60 p-4"
          role="dialog"
          aria-modal="true"
          aria-labelledby="review-read-title"
          @click.self="readModal = null"
        >
          <div
            class="max-h-[90vh] w-full max-w-lg overflow-y-auto rounded-lg border border-graphite/30 bg-cream p-6 shadow-header"
            @click.stop
          >
            <div class="mb-4 flex items-start justify-between gap-4">
              <div>
                <h3 id="review-read-title" class="font-condensed text-xl font-bold text-olive">
                  {{ readModal ? displayName(readModal) : '' }}
                </h3>
                <p class="mt-1 font-montserrat text-sm text-graphite">
                  {{ readModal ? formatDateRu(readModal.created_at) : '' }}
                </p>
              </div>
              <button
                type="button"
                class="rounded p-1 font-montserrat text-coal hover:bg-graphite/20"
                aria-label="Закрыть"
                @click="readModal = null"
              >
                ✕
              </button>
            </div>
            <p class="whitespace-pre-wrap font-montserrat text-coal">
              {{ readModal?.description }}
            </p>
          </div>
        </div>
      </Transition>
    </Teleport>

    <Teleport to="body">
      <Transition name="fade">
        <div
          v-if="formOpen"
          class="fixed inset-0 z-[2000] flex items-center justify-center bg-coal/60 p-4"
          role="dialog"
          aria-modal="true"
          aria-labelledby="review-form-title"
          @click.self="closeForm"
        >
          <div
            class="w-full max-w-lg rounded-lg border border-graphite/30 bg-cream p-6 shadow-header"
            @click.stop
          >
            <div class="mb-4 flex items-center justify-between gap-4">
              <h3 id="review-form-title" class="font-condensed text-xl font-bold text-olive">
                Оставить отзыв
              </h3>
              <button
                type="button"
                class="rounded p-1 text-coal hover:bg-graphite/20"
                aria-label="Закрыть"
                @click="closeForm"
              >
                ✕
              </button>
            </div>
            <form class="space-y-4" @submit.prevent="submitReview">
              <div>
                <label for="review-text" class="mb-1 block font-montserrat text-sm text-coal">
                  Ваш отзыв
                </label>
                <textarea
                  id="review-text"
                  v-model="formText"
                  rows="6"
                  required
                  minlength="3"
                  class="w-full rounded-md border border-graphite/40 bg-white px-3 py-2 font-montserrat text-coal outline-none ring-sand focus:ring-2"
                  placeholder="Расскажите о покупке или сервисе…"
                />
              </div>
              <p v-if="formError" class="font-montserrat text-sm text-red-700">
                {{ formError }}
              </p>
              <div class="flex flex-wrap gap-3">
                <button
                  type="submit"
                  class="rounded-md bg-sand px-6 py-2.5 font-montserrat text-sm font-bold text-white disabled:opacity-50"
                  :disabled="submitting"
                >
                  {{ submitting ? 'Отправка…' : 'Отправить' }}
                </button>
                <button
                  type="button"
                  class="rounded-md border border-graphite/40 px-6 py-2.5 font-montserrat text-sm text-coal"
                  @click="closeForm"
                >
                  Отмена
                </button>
              </div>
              <p class="font-montserrat text-xs text-graphite">
                Отзыв появится на сайте после модерации.
              </p>
            </form>
          </div>
        </div>
      </Transition>
    </Teleport>
  </section>
</template>

<script setup lang="ts">
import type { Review } from '~/types/api'
import { formatDateRu } from '~/utils/format'

defineProps<{
  items: Review[]
}>()

const auth = useAuthStore()
const scroller = ref<HTMLElement | null>(null)
const readModal = ref<Review | null>(null)
const formOpen = ref(false)
const formText = ref('')
const formError = ref('')
const submitting = ref(false)

function displayName(r: Review) {
  const n = r.full_name?.trim()
  if (n) return n
  return 'Клиент'
}

function scrollBy(dir: number) {
  const el = scroller.value
  if (!el) return
  const track = el.querySelector<HTMLElement>(':scope > div')
  const card = track?.querySelector<HTMLElement>(':scope > div')
  const w = card?.offsetWidth ?? 300
  const gap = 24
  el.scrollBy({ left: dir * (w + gap), behavior: 'smooth' })
}

function openRead(r: Review) {
  readModal.value = r
}

function onLeaveReviewClick() {
  if (!auth.isLoggedIn) {
    navigateTo('/auth/login')
    return
  }
  readModal.value = null
  formError.value = ''
  formText.value = ''
  formOpen.value = true
}

function closeForm() {
  formOpen.value = false
  formError.value = ''
}

async function submitReview() {
  formError.value = ''
  const nuxtApp = useNuxtApp()
  const axios = nuxtApp.$axios
  if (!axios) {
    formError.value = 'Ошибка клиента. Обновите страницу.'
    return
  }
  submitting.value = true
  try {
    await axios.post('/reviews', { description: formText.value.trim() })
    closeForm()
    await refreshNuxtData('home-reviews')
  } catch (e: unknown) {
    const err = e as { response?: { data?: { error?: string } } }
    formError.value = err.response?.data?.error ?? 'Не удалось отправить отзыв. Попробуйте позже.'
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.scrollbar-thin {
  scrollbar-color: #c9a87c #f7f6f3;
  scrollbar-width: thin;
}

.slider-nav-btn {
  @apply flex h-11 w-11 shrink-0 items-center justify-center rounded-full border-2 border-olive bg-olive text-cream shadow-lg transition sm:h-12 sm:w-12;
}
.slider-nav-btn:hover {
  @apply border-sand bg-sand text-white shadow-xl;
}
.slider-nav-btn:focus-visible {
  @apply outline outline-2 outline-offset-2 outline-sand;
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
