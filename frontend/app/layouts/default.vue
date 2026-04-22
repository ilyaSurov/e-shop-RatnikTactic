<template>
  <div class="min-h-screen flex flex-col bg-cream">
    <AppHeader />
    <main class="flex-1 pt-[140px]">
      <slot />
    </main>
    <AppFooter />
    <FeedbackFab />
  </div>
</template>

<script setup lang="ts">
</script>
