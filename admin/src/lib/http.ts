import axios from 'axios'
import { API_BASE_URL, getApiBaseUrl } from './apiBaseUrl'

export const http = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
})

http.interceptors.request.use((config) => {
  const token = localStorage.getItem('admin_access_token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

let refreshPromise: Promise<string | null> | null = null

http.interceptors.response.use(
  (response) => response,
  async (error) => {
    const originalRequest = error.config as (typeof error.config & { _retry?: boolean })
    if (error.response?.status !== 401 || originalRequest?._retry) {
      return Promise.reject(error)
    }

    const refreshToken = localStorage.getItem('admin_refresh_token')
    if (!refreshToken) {
      localStorage.removeItem('admin_access_token')
      return Promise.reject(error)
    }

    originalRequest._retry = true

    if (!refreshPromise) {
      refreshPromise = axios
        .post(`${getApiBaseUrl()}/refresh`, { refresh_token: refreshToken })
        .then((response) => {
          const nextAccess = response.data?.access_token as string | undefined
          const nextRefresh = response.data?.refresh_token as string | undefined
          if (!nextAccess || !nextRefresh) return null
          localStorage.setItem('admin_access_token', nextAccess)
          localStorage.setItem('admin_refresh_token', nextRefresh)
          return nextAccess
        })
        .catch(() => {
          localStorage.removeItem('admin_access_token')
          localStorage.removeItem('admin_refresh_token')
          return null
        })
        .finally(() => {
          refreshPromise = null
        })
    }

    const token = await refreshPromise
    if (!token) {
      return Promise.reject(error)
    }

    originalRequest.headers = originalRequest.headers ?? {}
    originalRequest.headers.Authorization = `Bearer ${token}`
    return http(originalRequest)
  },
)
