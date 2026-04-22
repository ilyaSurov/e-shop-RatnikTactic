import type { ArticleSummary } from '~/types/api'

export async function fetchPublicArticles(): Promise<ArticleSummary[]> {
  const { getArticles } = usePublicApi()
  try {
    return await getArticles()
  } catch {
    return [] as ArticleSummary[]
  }
}

/** Один кэш списка статей для главной и /blog (SPA без лишнего «пустого» запроса). */
export function usePublicArticles() {
  return useAsyncData('public-articles', fetchPublicArticles, {
    default: () => [] as ArticleSummary[],
  })
}
