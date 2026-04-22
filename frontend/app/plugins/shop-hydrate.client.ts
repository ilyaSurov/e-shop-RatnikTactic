export default defineNuxtPlugin(async () => {
  const cart = useCartStore()
  const fav = useFavoritesStore()
  cart.hydrateFromStorage()
  fav.hydrateFromStorage()
  const auth = useAuthStore()
  if (!auth.isLoggedIn) return
  try {
    await cart.pullFromServer()
    await fav.pullFromServer()
  } catch {
    /* axios may be unavailable during SSR boundary; client-only plugin */
  }
})
