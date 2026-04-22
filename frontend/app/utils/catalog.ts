import type { Category } from '~/types/api'

export function categoryBySlug(categories: Category[], slug: string): Category | undefined {
  return categories.find((c) => c.slug === slug)
}

/** Цепочка от корня до категории (включая её). */
export function categoryAncestors(all: Category[], cat: Category): Category[] {
  const byId = new Map(all.map((c) => [c.id, c]))
  const chain: Category[] = []
  let cur: Category | undefined = cat
  while (cur) {
    chain.unshift(cur)
    const pid = cur.main_category_id
    cur = pid != null ? byId.get(pid) : undefined
  }
  return chain
}

/** Прямые потомки (подкатегории). parentId null — корневые. */
export function childCategories(all: Category[], parentId: number | null): Category[] {
  return all
    .filter((c) =>
      parentId == null ? c.main_category_id == null : c.main_category_id === parentId,
    )
    .sort((a, b) => a.title.localeCompare(b.title, 'ru', { sensitivity: 'base' }))
}
