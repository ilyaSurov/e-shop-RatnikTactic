/**
 * Базовый URL бэкенда.
 * - Если задан VITE_API_URL — используется он (продакшен, отдельный домен).
 * - Иначе в браузере: тот же hostname, что у открытой страницы, порт VITE_API_PORT или 8080
 *   (удобно для доступа с другого ПК в LAN / VPN: открыли http://26.84.166.84:5173 → API → http://26.84.166.84:8080).
 */
export function getApiBaseUrl(): string {
  const fromEnv = import.meta.env.VITE_API_URL as string | undefined
  if (fromEnv != null && String(fromEnv).trim() !== '') {
    return String(fromEnv).replace(/\/$/, '')
  }
  if (typeof window !== 'undefined' && window.location?.hostname) {
    const port = (import.meta.env.VITE_API_PORT as string | undefined)?.trim() || '8080'
    return `${window.location.protocol}//${window.location.hostname}:${port}`
  }
  return 'http://localhost:8080'
}

export const API_BASE_URL = getApiBaseUrl()
