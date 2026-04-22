import type { Category } from '~/types/api'

/** Общая загрузка категорий с API. */
export async function fetchPublicCategories(): Promise<Category[]> {
  const { getCategories } = usePublicApi()
  try {
    return await getCategories()
  } catch {
    return [] as Category[]
  }
}

/**
 * Один ключ useAsyncData на все экраны (шапка, главная, каталог).
 * При переходе с главной по SPA данные уже в payload — не делаем второй клиентский запрос,
 * который раньше мог падать/кэшироваться пустым и давать «пустой» каталог до F5.
 */
export function usePublicCategories() {
  return useAsyncData('public-categories', fetchPublicCategories, {
    default: () => [] as Category[],
  })
}

export function useNavCategories() {
  return usePublicCategories()
}

export function useCatalogPageCategories() {
  return usePublicCategories()
}
