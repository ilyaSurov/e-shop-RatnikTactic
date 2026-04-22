<template>
  <div>
    <HomeHeroSlider />
    <HomeCategoryGrid v-if="rootCategories.length" :items="rootCategories" />
    <HomeProductShowcase v-if="catalogPreview.length" :items="catalogPreview" />
    <HomeBenefits />
    <HomeHitsSlider v-if="hits.length" :items="hits" />
    <HomeBlogPreview :items="blogPreview" />
    <HomeReviewsSection :items="reviewsList" />
  </div>
</template>

<script setup lang="ts">
import type { Product, Review } from '~/types/api'

useSeoMeta({
  title: 'Главная',
  description: 'Тактическое снаряжение Ратник: каталог, доставка по России, самовывоз в Пензе.',
})

const { getProducts, getReviews } = usePublicApi()

async function safeProducts() {
  try {
    return await getProducts(20, 0)
  } catch {
    return [] as Product[]
  }
}

async function safeReviews() {
  try {
    return await getReviews()
  } catch {
    return [] as Review[]
  }
}

const { data: categories } = await usePublicCategories()

const { data: products } = await useAsyncData('home-products', safeProducts, {
  default: () => [] as Product[],
})

const { data: articles } = await usePublicArticles()

const { data: reviews } = await useAsyncData('home-reviews', safeReviews, {
  default: () => [] as Review[],
})

const rootCategories = computed(() => {
  const list = categories.value ?? []
  return list.filter((c) => c.main_category_id == null)
})

const catalogPreview = computed(() => (products.value ?? []).slice(0, 8))

const hits = computed(() => (products.value ?? []).slice(0, 10))

const blogPreview = computed(() => (articles.value ?? []).slice(0, 3))

const reviewsList = computed(() => reviews.value ?? [])
</script>
