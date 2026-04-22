const RU_MAP: Record<string, string> = {
  а: 'a',
  б: 'b',
  в: 'v',
  г: 'g',
  д: 'd',
  е: 'e',
  ё: 'e',
  ж: 'zh',
  з: 'z',
  и: 'i',
  й: 'y',
  к: 'k',
  л: 'l',
  м: 'm',
  н: 'n',
  о: 'o',
  п: 'p',
  р: 'r',
  с: 's',
  т: 't',
  у: 'u',
  ф: 'f',
  х: 'h',
  ц: 'ts',
  ч: 'ch',
  ш: 'sh',
  щ: 'sch',
  ъ: '',
  ы: 'y',
  ь: '',
  э: 'e',
  ю: 'yu',
  я: 'ya',
}

export function slugify(input: string): string {
  const lower = input.toLowerCase().trim()
  let s = ''
  for (const ch of lower) {
    if (RU_MAP[ch]) s += RU_MAP[ch]
    else if (/[a-z0-9]/.test(ch)) s += ch
    else if (/\s|_|-/.test(ch)) s += '-'
  }
  return s.replace(/-+/g, '-').replace(/^-|-$/g, '') || 'article'
}

export function articlePath(id: number, title: string): string {
  return `/blog/${id}-${slugify(title)}`
}

/** Из сегмента вида "12-zagolovok" достаёт id. */
export function parseArticleSlugParam(param: string): number | null {
  const m = /^(\d+)(?:-|$)/.exec(param)
  if (!m) return null
  return Number(m[1])
}
