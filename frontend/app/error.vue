<template>
  <NuxtLayout name="default">
    <div
      class="mx-auto max-w-lg px-[clamp(2.5rem,6vw,5rem)] pb-24 pt-10 text-center"
    >
      <p class="mb-2 font-montserrat text-sm uppercase tracking-wide text-graphite">
        {{ error.statusCode }}
      </p>
      <h1 class="mb-4 font-condensed text-3xl font-bold text-olive lg:text-[40px]">
        {{ titleText }}
      </h1>
      <p class="mb-10 font-montserrat text-coal/80">
        {{ descriptionText }}
      </p>
      <div class="flex flex-col items-center justify-center gap-3 sm:flex-row">
        <button
          type="button"
          class="inline-flex w-full min-w-[200px] items-center justify-center rounded-lg bg-olive px-6 py-3 font-condensed text-base font-semibold text-white shadow transition hover:bg-olive/90 sm:w-auto"
          @click="goHome"
        >
          На главную
        </button>
        <button
          type="button"
          class="inline-flex w-full min-w-[200px] items-center justify-center rounded-lg border border-graphite/20 bg-white px-6 py-3 font-condensed text-base font-semibold text-coal transition hover:border-sand/50 hover:bg-cream/50 sm:w-auto"
          @click="goBack"
        >
          Назад
        </button>
      </div>
    </div>
  </NuxtLayout>
</template>

<script setup lang="ts">
import type { NuxtError } from '#app'

const props = defineProps<{
  error: NuxtError
}>()

const is404 = computed(() => props.error.statusCode === 404)

const titleText = computed(() =>
  is404.value ? 'Страница не найдена' : 'Что-то пошло не так',
)

const descriptionText = computed(() =>
  is404.value
    ? 'Такой страницы нет или ссылка устарела. Перейдите на главную или воспользуйтесь меню.'
    : (props.error.statusMessage || props.error.message || 'Попробуйте обновить страницу или зайти позже.'),
)

const router = useRouter()

useHead({
  title: computed(() => (is404.value ? 'Страница не найдена' : 'Ошибка')),
})

useSeoMeta({
  robots: 'noindex, nofollow',
})

function goHome() {
  clearError({ redirect: '/' })
}

function goBack() {
  clearError()
  nextTick(() => {
    if (import.meta.client && typeof window !== 'undefined' && window.history.length > 1) {
      router.back()
    } else {
      navigateTo('/')
    }
  })
}
</script>
