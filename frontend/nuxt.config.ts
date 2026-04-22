// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',
  devtools: { enabled: true },
  // Доступ с других устройств в LAN (аналог vite `server.host: true`)
  devServer: {
    host: process.env.NUXT_DEV_SERVER_HOST ?? '0.0.0.0',
    port: Number(process.env.NUXT_PORT ?? process.env.PORT) || 3000,
  },
  modules: ['@pinia/nuxt', '@nuxtjs/tailwindcss'],
  css: ['~/assets/css/main.css'],
  // public-ключи переопределяются из .env через NUXT_PUBLIC_* (не используйте process.env здесь —
  // при первом разборе nuxt.config переменные из .env могут быть ещё недоступны).
  runtimeConfig: {
    /** Целевой бэкенд для Nitro-прокси (переопределение: NUXT_BACKEND_URL в .env). */
    backendUrl: 'http://127.0.0.1:8080',
    public: {
      /** По умолчанию тот же origin + прокси — без CORS при клиентской навигации. Переопределите NUXT_PUBLIC_API_BASE только если нужен прямой URL к API. */
      apiBase: '/api/backend',
    },
  },
  nitro: {
    // Dev: иначе запись payload в `.nuxt/cache/nuxt/payload/*` на Windows даёт ENOENT/ENOTDIR
    // (см. ISR/prerender + experimental payload extraction в Nuxt 4.4).
    devStorage: {
      cache: { driver: 'memory' },
    },
  },
  routeRules: {
    // Главная тянет данные с API — не пререндерим без бэкенда; отдаём по SSR / ISR при необходимости
    '/': { isr: 300 },
    '/about': { prerender: true },
    '/contacts': { prerender: true },
    '/delivery': { redirect: { to: '/buyers', statusCode: 301 } },
    '/buyers': { prerender: true },
    '/faq': { prerender: true },
    '/privacy': { prerender: true },
    '/offer': { prerender: true },
    '/blog/**': { ssr: true },
    '/catalog/**': { ssr: true },
    '/product/**': { ssr: true },
    '/auth/**': { ssr: false },
    '/account/**': { ssr: false },
    '/cart': { ssr: false },
    '/checkout': { ssr: false },
    '/favorites': { ssr: false },
    '/feedback': { ssr: false },
  },
  app: {
    head: {
      htmlAttrs: { lang: 'ru' },
      titleTemplate: '%s — Ратник',
      meta: [{ name: 'viewport', content: 'width=device-width, initial-scale=1' }],
      link: [
        { rel: 'preconnect', href: 'https://fonts.googleapis.com' },
        { rel: 'preconnect', href: 'https://fonts.gstatic.com', crossorigin: '' },
        {
          rel: 'stylesheet',
          href: 'https://fonts.googleapis.com/css2?family=Montserrat:wght@400;600;700&family=Roboto+Condensed:wght@400;700&display=swap',
        },
      ],
    },
  },
})
