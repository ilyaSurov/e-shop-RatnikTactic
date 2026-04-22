import axios from 'axios'

/** Текст ошибки из ответа API или общее сообщение. */
export function getApiError(e: unknown, fallback = 'Произошла ошибка'): string {
  if (axios.isAxiosError(e)) {
    const data = e.response?.data as { error?: string } | undefined
    if (data?.error && typeof data.error === 'string') return data.error
    if (e.message) return e.message
  }
  if (e instanceof Error) return e.message
  return fallback
}
