<template>
  <div
    class="flex flex-col gap-4"
    @mouseenter="pauseAutoplay = true"
    @mouseleave="pauseAutoplay = false"
  >
    <div
      class="relative aspect-square w-full overflow-hidden rounded-xl border border-graphite/15 bg-graphite/[0.06]"
    >
      <Transition name="fade" mode="out-in">
        <img
          v-if="currentSrc"
          :key="currentSrc"
          :src="currentSrc"
          :alt="alt"
          class="h-full w-full object-contain"
          @error="onMainErr"
        >
      </Transition>
      <div
        v-if="!currentSrc"
        class="flex h-full min-h-[240px] items-center justify-center font-montserrat text-sm text-coal/45"
      >
        Нет фото
      </div>

      <template v-if="usableSlides.length > 1">
        <button
          type="button"
          class="absolute left-2 top-1/2 z-10 flex h-10 w-10 -translate-y-1/2 items-center justify-center rounded-full bg-cream/95 text-olive shadow-md ring-1 ring-graphite/15 transition hover:bg-white"
          aria-label="Предыдущее фото"
          @click="step(-1)"
        >
          <IconsIconChevronLeft class="h-6 w-6" />
        </button>
        <button
          type="button"
          class="absolute right-2 top-1/2 z-10 flex h-10 w-10 -translate-y-1/2 items-center justify-center rounded-full bg-cream/95 text-olive shadow-md ring-1 ring-graphite/15 transition hover:bg-white"
          aria-label="Следующее фото"
          @click="step(1)"
        >
          <IconsIconChevronRight class="h-6 w-6" />
        </button>
      </template>
    </div>

    <div
      v-if="usableSlides.length > 1"
      class="flex gap-2 overflow-x-auto pb-1 [-ms-overflow-style:none] [scrollbar-width:thin]"
    >
      <button
        v-for="(src, i) in usableSlides"
        :key="`${i}-${src}`"
        type="button"
        class="relative h-[72px] w-[72px] shrink-0 overflow-hidden rounded-lg border-2 transition focus:outline-none focus-visible:ring-2 focus-visible:ring-sand"
        :class="
          i === activeIndex
            ? 'border-sand shadow-md ring-2 ring-sand/25'
            : 'border-transparent opacity-75 hover:opacity-100'
        "
        :aria-current="i === activeIndex ? 'true' : undefined"
        :aria-label="`Миниатюра ${i + 1}`"
        @click="activeIndex = i"
      >
        <img :src="src" :alt="`${alt}, миниатюра ${i + 1}`" class="h-full w-full object-cover">
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    slides: string[]
    alt: string
    /** Интервал автоперелистывания, мс. 0 — выключено. */
    autoplayMs?: number
  }>(),
  { autoplayMs: 5500 },
)

const activeIndex = ref(0)
const pauseAutoplay = ref(false)

const usableSlides = computed(() => props.slides.filter(Boolean))

const currentSrc = computed(() => {
  const list = usableSlides.value
  if (!list.length) return ''
  const i = Math.min(activeIndex.value, list.length - 1)
  return list[i] ?? ''
})

watch(
  () => usableSlides.value,
  (list) => {
    if (activeIndex.value >= list.length) activeIndex.value = Math.max(0, list.length - 1)
  },
  { deep: true },
)

watch(
  () => props.slides,
  () => {
    activeIndex.value = 0
  },
  { deep: true },
)

function step(delta: number) {
  const n = usableSlides.value.length
  if (n <= 1) return
  activeIndex.value = (activeIndex.value + delta + n) % n
}

function onMainErr() {
  if (usableSlides.value.length <= 1) return
  step(1)
}

let timer: ReturnType<typeof setInterval> | null = null

function setupAutoplay() {
  if (timer) {
    clearInterval(timer)
    timer = null
  }
  const ms = props.autoplayMs
  if (!ms || usableSlides.value.length <= 1) return
  timer = setInterval(() => {
    if (pauseAutoplay.value) return
    step(1)
  }, ms)
}

onMounted(() => setupAutoplay())
onUnmounted(() => {
  if (timer) clearInterval(timer)
})

watch(
  () => [props.autoplayMs, usableSlides.value.length] as const,
  () => setupAutoplay(),
)
</script>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
