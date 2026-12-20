import { defineStore } from 'pinia'
import { addFavorite, fetchFavorites, removeFavorite } from '../api'
import { ApiError } from '../api/http'
import type { FavoriteItem } from '../types'
import { useAuthStore } from './auth'

export const useFavoritesStore = defineStore('favorites', {
  state: () => ({
    items: [] as FavoriteItem[],
    loading: false,
    loaded: false,
  }),
  actions: {
    isFavorite(productId: number): boolean {
      return this.items.some((item) => item.product_id === productId)
    },
    async refresh(): Promise<void> {
      const auth = useAuthStore()
      if (!auth.token) {
        this.items = []
        this.loaded = true
        return
      }
      this.loading = true
      try {
        const data = await fetchFavorites(auth.token)
        this.items = data.list
      } catch (err) {
        if (err instanceof ApiError && err.statusCode === 401) {
          auth.logout()
          this.items = []
          return
        }
        throw err
      } finally {
        this.loading = false
        this.loaded = true
      }
    },
    async add(productId: number): Promise<void> {
      const auth = useAuthStore()
      if (!auth.token) return
      await addFavorite(auth.token, productId)
      await this.refresh()
    },
    async remove(productId: number): Promise<void> {
      const auth = useAuthStore()
      if (!auth.token) return
      await removeFavorite(auth.token, productId)
      this.items = this.items.filter((item) => item.product_id !== productId)
    },
    reset(): void {
      this.items = []
      this.loaded = false
    },
  },
})
