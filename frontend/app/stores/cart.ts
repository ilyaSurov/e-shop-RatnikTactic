import { defineStore } from 'pinia'
import type { CartItem } from '~/types/api'

const LS_KEY = 'ratnik_shop_cart_v1'

export const useCartStore = defineStore('cart', {
  state: () => ({
    /** product_id -> quantity */
    counts: {} as Record<number, number>,
  }),
  getters: {
    qty: (s) => (productId: number) => s.counts[productId] ?? 0,
    totalPositions: (s) => Object.keys(s.counts).length,
    totalItems: (s) => Object.values(s.counts).reduce((a, b) => a + b, 0),
    productIds: (s) =>
      Object.keys(s.counts)
        .map(Number)
        .filter((id) => (s.counts[id] ?? 0) > 0)
        .sort((a, b) => a - b),
  },
  actions: {
    hydrateFromStorage() {
      if (!import.meta.client) return
      try {
        const raw = localStorage.getItem(LS_KEY)
        if (!raw) return
        const parsed = JSON.parse(raw) as Record<string, number>
        const next: Record<number, number> = {}
        for (const [k, v] of Object.entries(parsed)) {
          const id = Number(k)
          if (Number.isFinite(id) && v > 0) next[id] = v
        }
        this.counts = next
      } catch {
        /* ignore */
      }
    },
    persist() {
      if (!import.meta.client) return
      localStorage.setItem(LS_KEY, JSON.stringify(this.counts))
    },
    setLocalQuantity(productId: number, quantity: number) {
      if (quantity <= 0) {
        const next = { ...this.counts }
        delete next[productId]
        this.counts = next
      } else {
        this.counts = { ...this.counts, [productId]: quantity }
      }
      this.persist()
    },
    async pullFromServer() {
      const auth = useAuthStore()
      if (!auth.isLoggedIn || !import.meta.client) return
      const axios = useNuxtApp().$axios
      if (!axios) return
      try {
        const { data } = await axios.get<CartItem[]>('/cart')
        const next: Record<number, number> = {}
        for (const row of data) {
          next[row.product_id] = row.quantity
        }
        this.counts = next
        this.persist()
      } catch {
        /* offline / error */
      }
    },
    /** После входа: количества из гостевой корзины добавляем к серверной (AddToCart суммирует). */
    async mergeGuestWithServer() {
      const auth = useAuthStore()
      const axios = useNuxtApp().$axios
      if (!auth.isLoggedIn || !axios || !import.meta.client) return
      const guest = { ...this.counts }
      const entries = Object.entries(guest).filter(([, q]) => q > 0)
      if (entries.length === 0) {
        await this.pullFromServer()
        return
      }
      for (const [pid, q] of entries) {
        const productId = Number(pid)
        if (!Number.isFinite(productId) || q <= 0) continue
        try {
          await axios.post('/cart', { product_id: productId, quantity: q })
        } catch {
          /* ignore */
        }
      }
      await this.pullFromServer()
    },
    async addOne(productId: number) {
      const auth = useAuthStore()
      const axios = useNuxtApp().$axios
      const q = this.qty(productId) + 1
      if (auth.isLoggedIn && axios) {
        await axios.post('/cart', { product_id: productId, quantity: 1 })
        await this.pullFromServer()
      } else {
        this.setLocalQuantity(productId, q)
      }
    },
    async setQuantity(productId: number, quantity: number) {
      const auth = useAuthStore()
      const axios = useNuxtApp().$axios
      if (quantity <= 0) {
        if (auth.isLoggedIn && axios) {
          await axios.delete(`/cart/${productId}`)
          await this.pullFromServer()
        } else {
          this.setLocalQuantity(productId, 0)
        }
        return
      }
      if (auth.isLoggedIn && axios) {
        await axios.patch(`/cart/${productId}`, { quantity })
        await this.pullFromServer()
      } else {
        this.setLocalQuantity(productId, quantity)
      }
    },
    async increment(productId: number, maxStock: number) {
      const next = Math.min(this.qty(productId) + 1, Math.max(1, maxStock))
      await this.setQuantity(productId, next)
    },
    async decrement(productId: number) {
      const next = this.qty(productId) - 1
      await this.setQuantity(productId, next)
    },
  },
})
