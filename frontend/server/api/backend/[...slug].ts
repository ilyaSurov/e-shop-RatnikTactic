import { proxyRequest } from 'h3'

/** Прокси всего API на Go-бэкенд — браузер ходит на тот же origin, что и Nuxt (нет CORS при SPA). */
export default defineEventHandler((event) => {
  const config = useRuntimeConfig(event)
  const backend = String(config.backendUrl || 'http://127.0.0.1:8080').replace(/\/$/, '')
  const url = getRequestURL(event)
  const tail = url.pathname.replace(/^\/api\/backend(?:\/|$)/, '') || ''
  const target = `${backend}/${tail}${url.search}`
  return proxyRequest(event, target)
})
