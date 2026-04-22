<template>
  <figure class="my-0">
    <div
      v-if="!showImg"
      class="flex min-h-[200px] w-full flex-col items-center justify-center gap-2 rounded-2xl border-2 border-dashed border-graphite/25 bg-white/60 px-4 py-10 text-center sm:min-h-[240px]"
    >
      <span class="font-montserrat text-xs uppercase tracking-wide text-graphite">Место для фото</span>
      <p class="max-w-md font-montserrat text-sm text-coal/75">
        Положите файл сюда (имя и путь как ниже):
      </p>
      <code class="break-all rounded-md bg-graphite/10 px-2 py-1 font-mono text-xs text-coal">public{{ src }}</code>
    </div>
    <img
      v-else
      :src="src"
      :alt="alt"
      class="h-auto w-full rounded-2xl border border-graphite/10 object-cover shadow-card"
      loading="lazy"
      @error="onError"
    >
    <figcaption
      v-if="caption && showImg"
      class="mt-3 font-montserrat text-sm text-graphite"
    >
      {{ caption }}
    </figcaption>
  </figure>
</template>

<script setup lang="ts">
defineProps<{
  /** Путь от корня сайта, напр. `/images/about/hero.jpg` */
  src: string
  alt: string
  caption?: string
}>()

const showImg = ref(true)

function onError() {
  showImg.value = false
}
</script>
