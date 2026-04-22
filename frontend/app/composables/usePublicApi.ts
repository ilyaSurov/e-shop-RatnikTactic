import type { Article, ArticleSummary, Brand, Category, Product, ProductImageRow, Review } from '~/types/api'

/** Небольшой retry для GET по нестабильной LAN / при первом клиентском запросе после SPA-перехода. */
const fetchOpts = {
  retry: 2,
  retryDelay: 400,
} as const

export function usePublicApi() {
  const config = useRuntimeConfig()
  const base = () => (config.public.apiBase as string).replace(/\/$/, '')

  async function getCategories(): Promise<Category[]> {
    return await $fetch<Category[]>(`${base()}/categories`, fetchOpts)
  }

  async function getProduct(id: number): Promise<Product> {
    return await $fetch<Product>(`${base()}/products/${id}`, fetchOpts)
  }

  async function getProductImages(productId: number): Promise<ProductImageRow[]> {
    return await $fetch<ProductImageRow[]>(`${base()}/products/${productId}/images`, fetchOpts)
  }

  async function getBrands(): Promise<Brand[]> {
    return await $fetch<Brand[]>(`${base()}/brands`, fetchOpts)
  }

  async function getProducts(
    limitOrOpts: number | { limit?: number; offset?: number; category?: string; q?: string; sort?: string } = 20,
    offsetArg = 0,
  ): Promise<Product[]> {
    if (typeof limitOrOpts === 'object' && limitOrOpts !== null) {
      const o = limitOrOpts
      const query: Record<string, string | number> = {
        limit: o.limit ?? 120,
        offset: o.offset ?? 0,
      }
      if (o.category) query.category = o.category
      if (o.q?.trim()) query.q = o.q.trim()
      if (o.sort) query.sort = o.sort
      return await $fetch<Product[]>(`${base()}/products`, { ...fetchOpts, query })
    }
    const limit = typeof limitOrOpts === 'number' ? limitOrOpts : 20
    return await $fetch<Product[]>(`${base()}/products`, {
      ...fetchOpts,
      query: { limit, offset: offsetArg },
    })
  }

  async function getArticles(): Promise<ArticleSummary[]> {
    return await $fetch<ArticleSummary[]>(`${base()}/articles`, fetchOpts)
  }

  async function getArticle(id: number): Promise<Article> {
    return await $fetch<Article>(`${base()}/articles/${id}`, fetchOpts)
  }

  async function getReviews(): Promise<Review[]> {
    return await $fetch<Review[]>(`${base()}/reviews`, fetchOpts)
  }

  async function submitFeedback(body: {
    full_name: string
    email: string
    phone?: string
    message: string
  }): Promise<void> {
    await $fetch<{ message: string }>(`${base()}/feedback`, { method: 'POST', body })
  }

  return {
    getCategories,
    getProduct,
    getProductImages,
    getBrands,
    getProducts,
    getArticles,
    getArticle,
    getReviews,
    submitFeedback,
    baseUrl: base,
  }
}
