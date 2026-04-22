import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { api } from '../api'

function parseJwtRole(token: string): string | null {
  try {
    const payload = token.split('.')[1]
    if (!payload) return null
    const decoded = JSON.parse(atob(payload))
    return decoded.role ?? null
  } catch {
    return null
  }
}

export const useAuthStore = defineStore('auth', () => {
  const accessToken = ref(localStorage.getItem('admin_access_token') ?? '')
  const refreshToken = ref(localStorage.getItem('admin_refresh_token') ?? '')
  const role = ref(accessToken.value ? parseJwtRole(accessToken.value) : null)
  const isLoading = ref(false)
  const error = ref('')

  const isAuthenticated = computed(() => Boolean(accessToken.value))
  const isAdmin = computed(() => role.value === 'admin')

  function setTokens(nextAccessToken: string, nextRefreshToken: string) {
    accessToken.value = nextAccessToken
    refreshToken.value = nextRefreshToken
    role.value = parseJwtRole(nextAccessToken)
    localStorage.setItem('admin_access_token', nextAccessToken)
    localStorage.setItem('admin_refresh_token', nextRefreshToken)
  }

  function logout() {
    accessToken.value = ''
    refreshToken.value = ''
    role.value = null
    localStorage.removeItem('admin_access_token')
    localStorage.removeItem('admin_refresh_token')
  }

  async function login(email: string, password: string) {
    isLoading.value = true
    error.value = ''
    try {
      const { data } = await api.login({ email, password })
      setTokens(data.access_token, data.refresh_token)
      if (role.value && role.value !== 'admin') {
        logout()
        throw new Error('Доступ только для администратора')
      }
    } catch (err) {
      logout()
      error.value = err instanceof Error ? err.message : 'Ошибка авторизации'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  return {
    accessToken,
    refreshToken,
    isAuthenticated,
    isAdmin,
    isLoading,
    error,
    setTokens,
    login,
    logout,
  }
})
