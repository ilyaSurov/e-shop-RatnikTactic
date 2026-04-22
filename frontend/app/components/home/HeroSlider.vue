<template>
  <section
    class="relative min-h-[calc(100vh-140px)] w-full overflow-hidden"
    aria-label="Главный слайдер"
  >
    <div
      v-for="(slide, i) in slides"
      :key="i"
      class="absolute inset-0 transition-opacity duration-700 ease-out"
      :class="i === index ? 'z-[1] opacity-100' : 'z-0 opacity-0 pointer-events-none'"
    >
      <div
        class="absolute inset-0 bg-cover bg-center"
        :style="slideBgStyle(slide)"
      />
      <div
        class="absolute inset-0 bg-gradient-to-r from-olive/90 via-olive/55 to-transparent"
      />
      <div
        class="relative z-[2] mx-auto flex min-h-[calc(100vh-140px)] max-w-container flex-col justify-center px-[clamp(2.5rem,6vw,5rem)] py-16"
      >
        <h1
          class="max-w-3xl font-condensed text-4xl font-bold leading-tight text-cream sm:text-5xl lg:text-[72px] lg:leading-[1.05]"
        >
          {{ slide.title }}
        </h1>
        <p
          class="mt-6 max-w-xl font-condensed text-xl text-cream sm:text-2xl"
        >
          {{ slide.subtitle }}
        </p>
        <NuxtLink
          to="/catalog"
          class="mt-10 inline-flex w-fit items-center rounded-md bg-sand px-8 py-3 font-montserrat text-lg font-bold text-white shadow-card transition hover:brightness-95"
        >
          В каталог
        </NuxtLink>
      </div>
    </div>

    <button
      type="button"
      class="absolute left-4 top-1/2 z-[3] hidden -translate-y-1/2 rounded-full bg-white/90 p-3 text-sand shadow md:flex"
      aria-label="Предыдущий слайд"
      @click="prev"
    >
      <IconsIconChevronLeft class="h-6 w-6" />
    </button>
    <button
      type="button"
      class="absolute right-4 top-1/2 z-[3] hidden -translate-y-1/2 rounded-full bg-white/90 p-3 text-sand shadow md:flex"
      aria-label="Следующий слайд"
      @click="next"
    >
      <IconsIconChevronRight class="h-6 w-6" />
    </button>

    <div
      class="absolute bottom-8 left-1/2 z-[3] flex -translate-x-1/2 gap-2"
      role="tablist"
    >
      <button
        v-for="(_, i) in slides"
        :key="'d-' + i"
        type="button"
        class="h-3 w-3 rounded-full border border-white/80 transition"
        :class="i === index ? 'bg-sand scale-110' : 'bg-white/40 hover:bg-sand/80'"
        :aria-selected="i === index"
        :aria-label="`Слайд ${i + 1}`"
        @click="go(i)"
      />
    </div>
  </section>
</template>

<script setup lang="ts">
type Slide = { title: string; subtitle: string; image?: string }

const slides: Slide[] = [
  {
    title: 'Тактическое снаряжение для профессионалов',
    subtitle: 'Современная экипировка, проверенная практикой и поставки по всей России.',
    image: '/hero/slide-1.png',
  },
  {
    title: 'Надёжность в каждой детали',
    subtitle: 'Подбор под задачи подразделений и гражданских специалистов.',
    image: '/hero/slide-2.jpg',
  },
  {
    title: 'Опт и розница',
    subtitle: 'Выгодные условия для структур и быстрый самовывоз в Пензе.',
    image: '/hero/slide-3.jpg',
  },
  {
    title: 'Каталог обновляется ежедневно',
    subtitle: 'Следите за новинками в блоге и подбирайте комплекты под ваши цели.',
    image: '/hero/slide-4.jpg',
  },
]

const index = ref(0)
let timer: ReturnType<typeof setInterval> | null = null

function next() {
  index.value = (index.value + 1) % slides.length
}

function prev() {
  index.value = (index.value - 1 + slides.length) % slides.length
}

function go(i: number) {
  index.value = i
}

function slideBgStyle(slide: Slide) {
  if (slide.image) {
    return {
      backgroundImage: `url(${slide.image})`,
    }
  }
  return {
    backgroundImage: 'linear-gradient(135deg, #3b4a3f 0%, #6c7075 100%)',
  }
}

onMounted(() => {
  timer = setInterval(next, 5000)
})

onUnmounted(() => {
  if (timer) clearInterval(timer)
})
</script>
