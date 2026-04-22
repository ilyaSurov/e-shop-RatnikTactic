import { defineStore } from 'pinia'
import type { LoginResponse } from '~/types/api'

const ACCESS = 'ratnik_access_token'
const REFRESH = 'ratnik_refresh_token'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    accessToken: '' as string,
    refreshToken: '' as string,
  }),
  getters: {
    isLoggedIn: (s) => Boolean(s.accessToken),
  },
  actions: {
    hydrateFromStorage() {
      if (!import.meta.client) return
      this.accessToken = localStorage.getItem(ACCESS) ?? ''
      this.refreshToken = localStorage.getItem(REFRESH) ?? ''
    },
    setTokens(payload: LoginResponse) {
      this.accessToken = payload.access_token
      this.refreshToken = payload.refresh_token
      if (import.meta.client) {
        localStorage.setItem(ACCESS, payload.access_token)
        localStorage.setItem(REFRESH, payload.refresh_token)
      }
    },
    logout() {
      this.accessToken = ''
      this.refreshToken = ''
      if (import.meta.client) {
        localStorage.removeItem(ACCESS)
        localStorage.removeItem(REFRESH)
      }
    },
    async refreshTokens(): Promise<void> {
      const config = useRuntimeConfig()
      const base = (config.public.apiBase as string).replace(/\/$/, '')
      if (!this.refreshToken) throw new Error('no refresh token')
      const res = await $fetch<LoginResponse>(`${base}/refresh`, {
        method: 'POST',
        body: { refresh_token: this.refreshToken },
      })
      this.setTokens(res)
    },
  },
})
