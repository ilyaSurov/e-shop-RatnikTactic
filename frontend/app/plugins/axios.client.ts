import axios, { type AxiosInstance } from 'axios'

declare module '#app' {
  interface NuxtApp {
    $axios: AxiosInstance
  }
}

export default defineNuxtPlugin((nuxtApp) => {
  const config = useRuntimeConfig()
  const auth = useAuthStore()

  const instance = axios.create({
    baseURL: (config.public.apiBase as string).replace(/\/$/, ''),
    timeout: 30_000,
  })

  instance.interceptors.request.use((req) => {
    if (auth.accessToken) {
      req.headers.Authorization = `Bearer ${auth.accessToken}`
    }
    return req
  })

  instance.interceptors.response.use(
    (res) => res,
    async (err) => {
      const original = err.config
      const status = err.response?.status

      const cfg = original as typeof original & { _ratnikRetry?: boolean }
      if (status === 401 && original && !cfg._ratnikRetry && auth.refreshToken) {
        cfg._ratnikRetry = true
        try {
          await auth.refreshTokens()
          original.headers.Authorization = `Bearer ${auth.accessToken}`
          return instance.request(original)
        } catch {
          auth.logout()
          if (import.meta.client && nuxtApp.$router.currentRoute.value.path !== '/auth/login') {
            await nuxtApp.runWithContext(() => navigateTo('/auth/login'))
          }
        }
      }

      return Promise.reject(err)
    },
  )

  return {
    provide: {
      axios: instance,
    },
  }
})
