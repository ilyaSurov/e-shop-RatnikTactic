<template>
  <div class="mx-auto max-w-container px-[clamp(2.5rem,6vw,5rem)] py-16">
    <h1 class="mb-4 font-condensed text-3xl font-bold text-olive lg:text-[32px]">
      {{ title }}
    </h1>
    <p class="max-w-2xl font-montserrat text-coal/80">
      Раздел в разработке. Здесь появится контент и бизнес-логика на следующем этапе.
    </p>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  title: string
}>()
</script>
