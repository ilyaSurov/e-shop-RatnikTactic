import { defineStore } from 'pinia'
import type { FavoriteRow } from '~/types/api'

const LS_KEY = 'ratnik_shop_favorites_v1'

export const useFavoritesStore = defineStore('favorites', {
  state: () => ({
    ids: {} as Record<number, boolean>,
  }),
  getters: {
    has: (s) => (productId: number) => Boolean(s.ids[productId]),
    /** Отсортированные id для запросов / ключа кэша */
    productIds: (s) =>
      Object.keys(s.ids)
        .map(Number)
        .filter((id) => s.ids[id])
        .sort((a, b) => a - b),
  },
  actions: {
    hydrateFromStorage() {
      if (!import.meta.client) return
      try {
        const raw = localStorage.getItem(LS_KEY)
        if (!raw) return
        const arr = JSON.parse(raw) as number[]
        const next: Record<number, boolean> = {}
        for (const id of arr) {
          if (Number.isFinite(id)) next[id] = true
        }
        this.ids = next
      } catch {
        /* ignore */
      }
    },
    persist() {
      if (!import.meta.client) return
      const arr = Object.keys(this.ids)
        .map(Number)
        .filter((id) => this.ids[id])
      localStorage.setItem(LS_KEY, JSON.stringify(arr))
    },
    async pullFromServer() {
      const auth = useAuthStore()
      if (!auth.isLoggedIn || !import.meta.client) return
      const axios = useNuxtApp().$axios
      if (!axios) return
      try {
        const { data } = await axios.get<FavoriteRow[]>('/favorites')
        const next: Record<number, boolean> = {}
        for (const row of data) {
          next[row.product_id] = true
        }
        this.ids = next
        this.persist()
      } catch {
        /* ignore */
      }
    },
    /** После входа: товары из гостевого LS отправляем в БД, затем подтягиваем объединённый список. */
    async mergeGuestWithServer() {
      const auth = useAuthStore()
      const axios = useNuxtApp().$axios
      if (!auth.isLoggedIn || !axios || !import.meta.client) return
      const guestIds = this.productIds
      if (guestIds.length === 0) {
        await this.pullFromServer()
        return
      }
      try {
        const { data: serverRows } = await axios.get<FavoriteRow[]>('/favorites')
        const onServer = new Set(serverRows.map((r) => r.product_id))
        for (const id of guestIds) {
          if (onServer.has(id)) continue
          try {
            await axios.post('/favorites', { product_id: id })
          } catch {
            /* товар удалён / сеть */
          }
        }
      } catch {
        /* pull failed — всё равно пробуем финальный sync */
      }
      await this.pullFromServer()
    },
    async toggle(productId: number) {
      const auth = useAuthStore()
      const axios = useNuxtApp().$axios
      const on = this.has(productId)
      if (auth.isLoggedIn && axios) {
        if (on) {
          await axios.delete(`/favorites/${productId}`)
        } else {
          await axios.post('/favorites', { product_id: productId })
        }
        await this.pullFromServer()
        return
      }
      if (on) {
        const next = { ...this.ids }
        delete next[productId]
        this.ids = next
      } else {
        this.ids = { ...this.ids, [productId]: true }
      }
      this.persist()
    },
  },
})
